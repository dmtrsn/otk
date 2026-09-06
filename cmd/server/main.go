package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sotk/site/internal/config"
	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/core/service"
	"github.com/sotk/site/internal/delivery/web"
	"github.com/sotk/site/internal/platform/database"
	"github.com/sotk/site/internal/platform/mailer"
	"github.com/sotk/site/internal/platform/payment"
	"github.com/sotk/site/internal/platform/security"
	"github.com/sotk/site/internal/platform/storage"
	"github.com/sotk/site/internal/platform/systemclock"
	"github.com/sotk/site/internal/platform/transport"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err)
		os.Exit(1)
	}
	logger := newLogger(cfg.Environment)
	logger.Info("starting OTK site", "config", cfg.String())

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(rootCtx, cfg.Database.URL, cfg.Database.MaxConns)
	if err != nil {
		logger.Error("database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if cfg.Database.AutoMigrate {
		if err := database.Migrate(rootCtx, pool); err != nil {
			logger.Error("migrations", "error", err)
			os.Exit(1)
		}
	}
	store := database.NewStore(pool)
	clock := systemclock.Clock{}
	hasher := security.NewBcrypt(12)
	tokens := security.Tokens{}
	cleaner := security.HTMLCleaner{}
	cardCipher, err := security.NewCipher(cfg.Security.CardEncryptionKey, cfg.Environment != "production")
	if err != nil {
		logger.Error("card encryption", "error", err)
		os.Exit(1)
	}
	fileStorage, err := storage.NewLocal(cfg.Uploads.Directory, cfg.Uploads.MaxBytes)
	if err != nil {
		logger.Error("uploads", "error", err)
		os.Exit(1)
	}

	mailAdapter, err := buildMailer(cfg, logger)
	if err != nil {
		logger.Error("mailer", "error", err)
		os.Exit(1)
	}
	paymentAdapter := buildPayment(cfg)
	transportAdapter := buildTransport(cfg, clock)

	if cfg.Admin.Password != "" {
		hash, hashErr := hasher.Hash(cfg.Admin.Password)
		if hashErr != nil {
			logger.Error("admin password", "error", hashErr)
			os.Exit(1)
		}
		if err := store.EnsureAdmin(rootCtx, domain.User{
			Login: cfg.Admin.Login, Email: cfg.Admin.Email, PasswordHash: hash,
			Role: domain.RoleAdmin, Active: true,
		}); err != nil {
			logger.Error("admin bootstrap", "error", err)
			os.Exit(1)
		}
	}

	authService := service.NewAuth(
		store, store, store, hasher, tokens, mailAdapter, clock, cfg.Security.SessionTTL,
	)
	contentService := service.NewContent(store, store, store, cleaner, clock)
	navigationService := service.NewNavigation(store, store, store, clock)
	accountService := service.NewAccount(
		store, store, cardCipher, transportAdapter, paymentAdapter, mailAdapter,
		store, clock, cfg.HTTP.PublicURL, cfg.Payment.Mode,
	)
	siteSettingsService := service.NewSiteSettings(store, store, clock)
	supportService := service.NewSupport(
		store, transportAdapter, mailAdapter, store, clock,
		service.DefaultSupportEmail, siteSettingsService,
	)
	adminService := service.NewAdmin(
		store, store, store, store, store, store, store,
		cardCipher, transportAdapter, fileStorage, clock,
	)
	catalogService := service.NewCatalog(store, store, store, cleaner, clock)
	referenceService := service.NewReferences(store, store, clock)
	holidayThemeService := service.NewHolidayThemes(store, store, clock)

	webServer, err := web.NewServer(web.ServerConfig{
		PublicURL: cfg.HTTP.PublicURL, CookieName: cfg.Security.CookieName,
		CookieSecure: cfg.Security.CookieSecure, TrustProxy: cfg.HTTP.TrustProxy,
		UploadDir:    cfg.Uploads.Directory,
		MaxBodyBytes: cfg.Uploads.MaxBytes + (1 << 20),
	}, logger, authService, contentService, navigationService, accountService, supportService,
		adminService, catalogService, referenceService, holidayThemeService, siteSettingsService, store)
	if err != nil {
		logger.Error("web server", "error", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr: cfg.HTTP.Addr, Handler: webServer.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		MaxHeaderBytes:    1 << 20,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	go pruneSessions(rootCtx, logger, store, clock)
	go func() {
		logger.Info("HTTP server ready", "address", cfg.HTTP.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server", "error", err)
			stop()
		}
	}()

	<-rootCtx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown", "error", err)
	}
	logger.Info("server stopped")
}

func newLogger(environment string) *slog.Logger {
	options := &slog.HandlerOptions{Level: slog.LevelInfo}
	if environment == "development" {
		return slog.New(slog.NewTextHandler(os.Stdout, options))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, options))
}

func buildMailer(cfg config.Config, logger *slog.Logger) (ports.Mailer, error) {
	if cfg.Mail.Mode == "smtp" {
		return mailer.NewSMTP(
			cfg.Mail.SMTPHost, cfg.Mail.SMTPPort, cfg.Mail.Username,
			cfg.Mail.Password, cfg.Mail.From,
		)
	}
	return mailer.NewLog(logger), nil
}

func buildPayment(cfg config.Config) ports.PaymentGateway {
	if cfg.Payment.Mode == "sber" {
		return payment.NewSber(cfg.Payment.BaseURL, cfg.Payment.Username, cfg.Payment.Password)
	}
	return payment.Mock{}
}

func buildTransport(cfg config.Config, clock ports.Clock) ports.TransportGateway {
	if cfg.Transport.Mode == "soap" {
		return transport.NewSOAP(
			cfg.Transport.Endpoint, cfg.Transport.Username, cfg.Transport.Password,
		)
	}
	return transport.NewMock(clock)
}

func pruneSessions(
	ctx context.Context,
	logger *slog.Logger,
	sessions ports.SessionRepository,
	clock ports.Clock,
) {
	ticker := time.NewTicker(12 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := sessions.PruneSessions(ctx, clock.Now()); err != nil {
				logger.Warn("session cleanup", "error", err)
			}
		}
	}
}
