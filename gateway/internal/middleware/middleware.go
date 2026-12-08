// Package middleware — HTTP-обвязка API Gateway: проверка JWT,
// CORS, журнал запросов и преобразование ошибок gRPC в ошибки GraphQL.
package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/FITHI72/rentestate/pkg/authctx"
	"github.com/FITHI72/rentestate/pkg/jwtx"
)

// Auth проверяет Bearer-токен. Без токена запрос выполняется как гостевой
// (доступен каталог); с недействительным токеном — 401.
func Auth(secret []byte, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if h == "" {
			next.ServeHTTP(w, r)
			return
		}
		token, ok := strings.CutPrefix(h, "Bearer ")
		if !ok {
			unauthorized(w, "ожидается заголовок Authorization: Bearer <token>")
			return
		}
		claims, err := jwtx.Parse(secret, token)
		if err != nil {
			unauthorized(w, "сессия истекла, войдите заново")
			return
		}
		ctx := authctx.With(r.Context(), authctx.User{ID: claims.Subject, Role: claims.Role})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"errors": []map[string]any{{"message": msg, "extensions": map[string]string{"code": "UNAUTHENTICATED"}}},
	})
}

// CORS разрешает запросы фронтенда с указанных источников (для режима разработки).
func CORS(origins []string, next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, o := range origins {
		if o = strings.TrimSpace(o); o != "" {
			allowed[o] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" && (allowed[o] || allowed["*"]) {
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

// Logging пишет в журнал каждый HTTP-запрос.
func Logging(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(sw, r)
		if r.URL.Path == "/healthz" {
			return
		}
		log.Info("http request", "method", r.Method, "path", r.URL.Path, "status", sw.code,
			"duration_ms", time.Since(start).Milliseconds())
	})
}

// ErrorPresenter переводит коды gRPC в понятные клиенту ошибки GraphQL
// (extensions.code), скрывая детали внутренних сбоев.
func ErrorPresenter(log *slog.Logger) graphql.ErrorPresenterFunc {
	return func(ctx context.Context, err error) *gqlerror.Error {
		gqlErr := graphql.DefaultErrorPresenter(ctx, err)
		var already *gqlerror.Error
		if errors.As(err, &already) && already.Extensions != nil {
			return gqlErr
		}
		st, ok := status.FromError(errors.Unwrap(err))
		if !ok {
			st, ok = status.FromError(err)
		}
		if !ok {
			return gqlErr
		}
		code, msg := "INTERNAL", "внутренняя ошибка сервера"
		switch st.Code() {
		case codes.InvalidArgument:
			code, msg = "BAD_USER_INPUT", st.Message()
		case codes.NotFound:
			code, msg = "NOT_FOUND", st.Message()
		case codes.PermissionDenied:
			code, msg = "FORBIDDEN", st.Message()
		case codes.Unauthenticated:
			code, msg = "UNAUTHENTICATED", st.Message()
		case codes.FailedPrecondition, codes.AlreadyExists:
			code, msg = "CONFLICT", st.Message()
		case codes.Unavailable, codes.DeadlineExceeded:
			code, msg = "SERVICE_UNAVAILABLE", "сервис временно недоступен, повторите попытку"
			log.Warn("downstream unavailable", "err", st.Message())
		default:
			log.Error("downstream error", "code", st.Code().String(), "err", st.Message())
		}
		gqlErr.Message = msg
		gqlErr.Extensions = map[string]any{"code": code}
		return gqlErr
	}
}
