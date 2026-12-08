// Package service — бизнес-логика аутентификации.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/FITHI72/rentestate/pkg/apperr"
	"github.com/FITHI72/rentestate/pkg/authctx"
	"github.com/FITHI72/rentestate/pkg/jwtx"
	"github.com/FITHI72/rentestate/services/auth/internal/domain"
)

// UserRepository — порт хранилища пользователей.
type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetMany(ctx context.Context, ids []string) ([]*domain.User, error)
}

const (
	maxFailedLogins = 5               // попыток входа до блокировки
	lockWindow      = 5 * time.Minute // окно подсчёта неудачных попыток
)

// Auth — сценарии регистрации и входа.
type Auth struct {
	users    UserRepository
	rdb      *redis.Client
	secret   []byte
	tokenTTL time.Duration
	log      *slog.Logger
}

func New(users UserRepository, rdb *redis.Client, secret []byte, ttl time.Duration, log *slog.Logger) *Auth {
	return &Auth{users: users, rdb: rdb, secret: secret, tokenTTL: ttl, log: log}
}

// Session — результат успешной регистрации/входа.
type Session struct {
	Token     string
	ExpiresAt time.Time
	User      *domain.User
}

// RegisterInput — данные регистрации.
type RegisterInput struct {
	Email, Password, FullName, Phone, Role string
}

// Register создаёт учётную запись арендатора или арендодателя.
func (a *Auth) Register(ctx context.Context, in RegisterInput) (*Session, error) {
	email := normalizeEmail(in.Email)
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, apperr.Invalid("некорректный email")
	}
	if len(in.Password) < 6 {
		return nil, apperr.Invalid("пароль должен быть не короче 6 символов")
	}
	if strings.TrimSpace(in.FullName) == "" {
		return nil, apperr.Invalid("укажите ФИО")
	}
	if in.Role != authctx.RoleTenant && in.Role != authctx.RoleLandlord {
		return nil, apperr.Invalid("при регистрации доступны роли «арендатор» и «арендодатель»")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &domain.User{
		ID: uuid.NewString(), Email: email, PasswordHash: string(hash),
		FullName: strings.TrimSpace(in.FullName), Phone: strings.TrimSpace(in.Phone), Role: in.Role,
	}
	if err := a.users.Create(ctx, u); err != nil {
		return nil, err
	}
	return a.session(u)
}

// Login проверяет пароль. Неудачные попытки считаются в Redis: после
// пяти ошибок за 5 минут вход по этому email временно блокируется
// (защита от перебора паролей, общая для всех реплик сервиса).
func (a *Auth) Login(ctx context.Context, email, password string) (*Session, error) {
	email = normalizeEmail(email)
	failKey := "auth:failed:" + email
	if n, err := a.rdb.Get(ctx, failKey).Int(); err == nil && n >= maxFailedLogins {
		return nil, apperr.Forbidden("слишком много неудачных попыток, попробуйте через несколько минут")
	}
	u, err := a.users.GetByEmail(ctx, email)
	if err == nil {
		err = bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	}
	if err != nil {
		if apperr.KindOf(err) != apperr.KindNotFound && err != bcrypt.ErrMismatchedHashAndPassword {
			return nil, err
		}
		pipe := a.rdb.TxPipeline()
		pipe.Incr(ctx, failKey)
		pipe.Expire(ctx, failKey, lockWindow)
		if _, rerr := pipe.Exec(ctx); rerr != nil {
			a.log.Warn("redis: cannot count failed login", "err", rerr)
		}
		return nil, apperr.Unauthenticated("неверный email или пароль")
	}
	a.rdb.Del(ctx, failKey)
	return a.session(u)
}

func (a *Auth) GetUser(ctx context.Context, id string) (*domain.User, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperr.Invalid("некорректный идентификатор")
	}
	return a.users.GetByID(ctx, id)
}

func (a *Auth) GetUsers(ctx context.Context, ids []string) ([]*domain.User, error) {
	valid := ids[:0:0]
	for _, id := range ids {
		if _, err := uuid.Parse(id); err == nil {
			valid = append(valid, id)
		}
	}
	if len(valid) == 0 {
		return nil, nil
	}
	return a.users.GetMany(ctx, valid)
}

// EnsureAdmin создаёт администратора при первом запуске (из переменных окружения).
func (a *Auth) EnsureAdmin(ctx context.Context, email, password string) error {
	if email == "" || password == "" {
		return nil
	}
	email = normalizeEmail(email)
	if _, err := a.users.GetByEmail(ctx, email); err == nil {
		return nil
	} else if apperr.KindOf(err) != apperr.KindNotFound {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := &domain.User{ID: uuid.NewString(), Email: email, PasswordHash: string(hash),
		FullName: "Администратор агентства", Role: authctx.RoleAdmin}
	if err := a.users.Create(ctx, u); err != nil && apperr.KindOf(err) != apperr.KindConflict {
		return fmt.Errorf("create admin: %w", err)
	}
	a.log.Info("admin account ensured", "email", email)
	return nil
}

func (a *Auth) session(u *domain.User) (*Session, error) {
	tok, exp, err := jwtx.Issue(a.secret, u.ID, u.Role, a.tokenTTL)
	if err != nil {
		return nil, err
	}
	return &Session{Token: tok, ExpiresAt: exp, User: u}, nil
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }
