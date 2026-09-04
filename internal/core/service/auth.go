package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

var loginPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,40}$`)

type Auth struct {
	users    ports.UserRepository
	sessions ports.SessionRepository
	audit    ports.AuditRepository
	hasher   ports.PasswordHasher
	tokens   ports.SessionTokens
	mailer   ports.Mailer
	clock    ports.Clock
	ttl      time.Duration
}

type RegisterInput struct {
	Login    string
	Email    string
	Password string
}

type LoginInput struct {
	Login     string
	Password  string
	IP        string
	UserAgent string
}

type SessionResult struct {
	User      domain.User
	Token     string
	ExpiresAt time.Time
}

func NewAuth(
	users ports.UserRepository,
	sessions ports.SessionRepository,
	audit ports.AuditRepository,
	hasher ports.PasswordHasher,
	tokens ports.SessionTokens,
	mailer ports.Mailer,
	clock ports.Clock,
	ttl time.Duration,
) *Auth {
	return &Auth{
		users: users, sessions: sessions, audit: audit, hasher: hasher,
		tokens: tokens, mailer: mailer, clock: clock, ttl: ttl,
	}
}

func (a *Auth) Register(
	ctx context.Context,
	input RegisterInput,
	ip, userAgent string,
) (SessionResult, error) {
	input.Login = strings.TrimSpace(input.Login)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if validation := validateCredentials(input.Login, input.Email, input.Password); len(validation) > 0 {
		return SessionResult{}, validation
	}

	hash, err := a.hasher.Hash(input.Password)
	if err != nil {
		return SessionResult{}, fmt.Errorf("хеширование пароля: %w", err)
	}
	user, err := a.users.CreateUser(ctx, domain.User{
		Login: input.Login, Email: input.Email, PasswordHash: hash,
		Role: domain.RoleUser, Active: true,
	})
	if errors.Is(err, domain.ErrConflict) {
		return SessionResult{}, domain.ValidationErrors{
			{Field: "login", Message: "Логин или почта уже используются"},
			{Field: "email", Message: "Логин или почта уже используются"},
		}
	}
	if err != nil {
		return SessionResult{}, fmt.Errorf("регистрация: %w", err)
	}

	result, err := a.createSession(ctx, user, ip, userAgent)
	if err != nil {
		return SessionResult{}, err
	}
	_ = a.mailer.Send(ctx, ports.Message{
		To:      user.Email,
		Subject: "Регистрация на сайте ОТК",
		Text:    fmt.Sprintf("Здравствуйте, %s! Учётная запись %s успешно создана. Пароль в письме не передаётся из соображений безопасности.", user.Login, user.Login),
		HTML:    fmt.Sprintf("<p>Здравствуйте, <strong>%s</strong>!</p><p>Учётная запись <strong>%s</strong> успешно создана.</p><p>Пароль в письме не передаётся из соображений безопасности.</p>", user.Login, user.Login),
	})
	a.writeAudit(ctx, user.ID, "register", "user", user.ID, ip, nil)
	return result, nil
}

func (a *Auth) Login(ctx context.Context, input LoginInput) (SessionResult, error) {
	value := strings.TrimSpace(input.Login)
	if value == "" || input.Password == "" {
		return SessionResult{}, domain.ErrUnauthorized
	}
	user, err := a.users.UserByLoginOrEmail(ctx, value)
	if err != nil || !user.Active || user.DeletedAt != nil || a.hasher.Compare(user.PasswordHash, input.Password) != nil {
		return SessionResult{}, domain.ErrUnauthorized
	}
	result, err := a.createSession(ctx, user, input.IP, input.UserAgent)
	if err != nil {
		return SessionResult{}, err
	}
	a.writeAudit(ctx, user.ID, "login", "session", "", input.IP, nil)
	return result, nil
}

func (a *Auth) Authenticate(ctx context.Context, token string) (domain.User, error) {
	if token == "" {
		return domain.User{}, domain.ErrUnauthorized
	}
	user, err := a.sessions.UserBySession(ctx, a.tokens.Hash(token), a.clock.Now())
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.ErrUnauthorized
	}
	if err == nil && (!user.Active || user.DeletedAt != nil) {
		return domain.User{}, domain.ErrUnauthorized
	}
	return user, err
}

func (a *Auth) Logout(ctx context.Context, token, actorID, ip string) error {
	if token == "" {
		return nil
	}
	if err := a.sessions.DeleteSession(ctx, a.tokens.Hash(token)); err != nil {
		return err
	}
	a.writeAudit(ctx, actorID, "logout", "session", "", ip, nil)
	return nil
}

func (a *Auth) CreateStaff(
	ctx context.Context,
	actor domain.User,
	input RegisterInput,
	role domain.Role,
	ip string,
) (domain.User, error) {
	if !actor.Role.IsAdmin() {
		return domain.User{}, domain.ErrForbidden
	}
	if role != domain.RoleEditor && role != domain.RoleAdmin {
		return domain.User{}, domain.ValidationErrors{{
			Field: "role", Message: "Выберите роль сотрудника",
		}}
	}
	input.Login = strings.TrimSpace(input.Login)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if validation := validateCredentials(input.Login, input.Email, input.Password); len(validation) > 0 {
		return domain.User{}, validation
	}
	hash, err := a.hasher.Hash(input.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("хеширование пароля: %w", err)
	}
	user, err := a.users.CreateUser(ctx, domain.User{
		Login: input.Login, Email: input.Email, PasswordHash: hash,
		Role: role, Active: true,
	})
	if errors.Is(err, domain.ErrConflict) {
		return domain.User{}, domain.ValidationErrors{
			{Field: "login", Message: "Логин или почта уже используются"},
			{Field: "email", Message: "Логин или почта уже используются"},
		}
	}
	if err != nil {
		return domain.User{}, err
	}
	a.writeAudit(ctx, actor.ID, "create", "user", user.ID, ip, map[string]string{"role": string(role)})
	_ = a.mailer.Send(ctx, ports.Message{
		To:      user.Email,
		Subject: "Доступ к панели управления ОТК",
		Text:    fmt.Sprintf("Для вас создана учётная запись %s. Получите временный пароль у администратора по защищённому каналу.", user.Login),
		HTML:    fmt.Sprintf("<p>Для вас создана учётная запись <strong>%s</strong>.</p><p>Получите временный пароль у администратора по защищённому каналу.</p>", user.Login),
	})
	return user, nil
}

func (a *Auth) SetUserActive(
	ctx context.Context,
	actor domain.User,
	userID string,
	active bool,
	ip string,
) error {
	if !actor.Role.IsAdmin() || actor.ID == userID {
		return domain.ErrForbidden
	}
	if err := a.users.SetUserActive(ctx, userID, active); err != nil {
		return err
	}
	if !active {
		_ = a.sessions.DeleteUserSessions(ctx, userID)
	}
	a.writeAudit(ctx, actor.ID, "set_active", "user", userID, ip, map[string]string{"active": fmt.Sprint(active)})
	return nil
}

func (a *Auth) DeleteUser(
	ctx context.Context,
	actor domain.User,
	userID string,
	ip string,
) error {
	if !actor.Role.IsAdmin() {
		return domain.ErrForbidden
	}
	target, err := a.users.UserByID(ctx, userID)
	if err != nil {
		return err
	}
	if actor.ID == target.ID {
		return domain.ErrForbidden
	}
	if target.DeletedAt != nil {
		return domain.ErrNotFound
	}

	now := a.clock.Now()
	if err := a.users.SoftDeleteUser(ctx, userID, now); err != nil {
		return err
	}
	sessionErr := a.sessions.DeleteUserSessions(ctx, userID)
	auditErr := a.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actor.ID, Action: "delete", Entity: "user", EntityID: userID,
		IP: ip, CreatedAt: now, Metadata: map[string]string{
			"login": target.Login, "role": string(target.Role),
		},
	})
	if auditErr != nil {
		return fmt.Errorf("запись удаления пользователя в аудит: %w", auditErr)
	}
	if sessionErr != nil {
		return sessionErr
	}
	return nil
}

func (a *Auth) createSession(
	ctx context.Context,
	user domain.User,
	ip, userAgent string,
) (SessionResult, error) {
	token, tokenHash, err := a.tokens.New()
	if err != nil {
		return SessionResult{}, fmt.Errorf("создание токена: %w", err)
	}
	now := a.clock.Now()
	expiresAt := now.Add(a.ttl)
	if err := a.sessions.CreateSession(ctx, domain.Session{
		TokenHash: tokenHash,
		UserID:    user.ID, ExpiresAt: expiresAt, CreatedAt: now,
		IP: ip, UserAgent: truncate(userAgent, 512),
	}); err != nil {
		return SessionResult{}, err
	}
	return SessionResult{User: user, Token: token, ExpiresAt: expiresAt}, nil
}

func (a *Auth) writeAudit(
	ctx context.Context,
	actorID, action, entity, entityID, ip string,
	metadata map[string]string,
) {
	_ = a.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actorID, Action: action, Entity: entity, EntityID: entityID,
		IP: ip, Metadata: metadata, CreatedAt: a.clock.Now(),
	})
}

func validateCredentials(login, email, password string) domain.ValidationErrors {
	var validation domain.ValidationErrors
	if !loginPattern.MatchString(login) {
		validation = append(validation, domain.FieldError{
			Field: "login", Message: "3–40 латинских букв, цифр или символов . _ -",
		})
	}
	address, err := mail.ParseAddress(email)
	if err != nil || !strings.EqualFold(address.Address, email) {
		validation = append(validation, domain.FieldError{
			Field: "email", Message: "Введите корректный адрес",
		})
	}
	if err := validatePassword(password); err != nil {
		validation = append(validation, domain.FieldError{
			Field: "password", Message: err.Error(),
		})
	}
	return validation
}

func validatePassword(password string) error {
	if len([]rune(password)) < 8 {
		return errors.New("не менее 8 символов")
	}
	var lower, upper, digit bool
	for _, char := range password {
		lower = lower || unicode.IsLower(char)
		upper = upper || unicode.IsUpper(char)
		digit = digit || unicode.IsDigit(char)
	}
	if !lower || !upper || !digit {
		return errors.New("нужны строчная, заглавная буквы и цифра")
	}
	return nil
}

func truncate(value string, size int) string {
	runes := []rune(value)
	if len(runes) <= size {
		return value
	}
	return string(runes[:size])
}
