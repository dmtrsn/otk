package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment string
	HTTP        HTTP
	Database    Database
	Security    Security
	Admin       Admin
	Uploads     Uploads
	Mail        Mail
	Payment     Payment
	Transport   Transport
}

type HTTP struct {
	Addr         string
	PublicURL    string
	TrustProxy   bool
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type Database struct {
	URL         string
	AutoMigrate bool
	MaxConns    int
}

type Security struct {
	SessionTTL        time.Duration
	CookieName        string
	CookieSecure      bool
	CardEncryptionKey string
}

type Admin struct {
	Login    string
	Email    string
	Password string
}

type Uploads struct {
	Directory string
	MaxBytes  int64
}

type Mail struct {
	Mode     string
	From     string
	SMTPHost string
	SMTPPort int
	Username string
	Password string
}

type Payment struct {
	Mode     string
	BaseURL  string
	Username string
	Password string
}

type Transport struct {
	Mode     string
	Endpoint string
	Username string
	Password string
}

func Load() (Config, error) {
	environment := env("APP_ENV", "development")
	cfg := Config{
		Environment: environment,
		HTTP: HTTP{
			Addr:         env("HTTP_ADDR", ":8080"),
			PublicURL:    strings.TrimRight(env("PUBLIC_URL", "http://localhost:8080"), "/"),
			TrustProxy:   boolean("TRUST_PROXY_HEADERS", false),
			ReadTimeout:  duration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: duration("HTTP_WRITE_TIMEOUT", 20*time.Second),
			IdleTimeout:  duration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		},
		Database: Database{
			URL:         env("DATABASE_URL", "postgres://otk:otk@localhost:5432/otk?sslmode=disable"),
			AutoMigrate: boolean("DATABASE_AUTO_MIGRATE", true),
			MaxConns:    integer("DATABASE_MAX_CONNS", 10),
		},
		Security: Security{
			SessionTTL:        duration("SESSION_TTL", 24*time.Hour*30),
			CookieName:        env("SESSION_COOKIE_NAME", "otk_session"),
			CookieSecure:      boolean("COOKIE_SECURE", environment == "production"),
			CardEncryptionKey: env("CARD_ENCRYPTION_KEY", ""),
		},
		Admin: Admin{
			Login:    env("ADMIN_LOGIN", "admin"),
			Email:    env("ADMIN_EMAIL", "admin@example.ru"),
			Password: env("ADMIN_PASSWORD", ""),
		},
		Uploads: Uploads{
			Directory: env("UPLOAD_DIR", "./var/uploads"),
			MaxBytes:  int64(integer("UPLOAD_MAX_MB", 12)) << 20,
		},
		Mail: Mail{
			Mode:     env("MAIL_MODE", "log"),
			From:     env("MAIL_FROM", "ОТК <noreply@s-otk.ru>"),
			SMTPHost: env("SMTP_HOST", ""),
			SMTPPort: integer("SMTP_PORT", 587),
			Username: env("SMTP_USERNAME", ""),
			Password: env("SMTP_PASSWORD", ""),
		},
		Payment: Payment{
			Mode:     env("PAYMENT_MODE", "mock"),
			BaseURL:  strings.TrimRight(env("SBER_API_URL", "https://ecomtest.sberbank.ru/ecomm/gw/partner/api/v1"), "/"),
			Username: env("SBER_USERNAME", ""),
			Password: env("SBER_PASSWORD", ""),
		},
		Transport: Transport{
			Mode:     env("TRANSPORT_MODE", "mock"),
			Endpoint: env("TRANSPORT_SOAP_ENDPOINT", ""),
			Username: env("TRANSPORT_SOAP_USERNAME", ""),
			Password: env("TRANSPORT_SOAP_PASSWORD", ""),
		},
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	var problems []string
	if c.Database.URL == "" {
		problems = append(problems, "DATABASE_URL обязателен")
	}
	if c.HTTP.PublicURL == "" {
		problems = append(problems, "PUBLIC_URL обязателен")
	}
	if c.Environment == "production" {
		if c.Security.CardEncryptionKey == "" {
			problems = append(problems, "CARD_ENCRYPTION_KEY обязателен в production")
		}
		if c.Admin.Password == "" {
			problems = append(problems, "ADMIN_PASSWORD обязателен в production")
		}
		if !c.Security.CookieSecure {
			problems = append(problems, "COOKIE_SECURE должен быть включён в production")
		}
	}
	if c.Mail.Mode == "smtp" && c.Mail.SMTPHost == "" {
		problems = append(problems, "SMTP_HOST обязателен при MAIL_MODE=smtp")
	}
	if c.Payment.Mode == "sber" && (c.Payment.Username == "" || c.Payment.Password == "") {
		problems = append(problems, "SBER_USERNAME и SBER_PASSWORD обязательны при PAYMENT_MODE=sber")
	}
	if c.Transport.Mode == "soap" && c.Transport.Endpoint == "" {
		problems = append(problems, "TRANSPORT_SOAP_ENDPOINT обязателен при TRANSPORT_MODE=soap")
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(value)
	}
	return fallback
}

func duration(key string, fallback time.Duration) time.Duration {
	value := env(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func boolean(key string, fallback bool) bool {
	value := env(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func integer(key string, fallback int) int {
	value := env(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func (c Config) String() string {
	return fmt.Sprintf("env=%s addr=%s payment=%s transport=%s mail=%s", c.Environment, c.HTTP.Addr, c.Payment.Mode, c.Transport.Mode, c.Mail.Mode)
}
