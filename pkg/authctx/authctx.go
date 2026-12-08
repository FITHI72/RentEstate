// Package authctx передаёт сведения о пользователе от API Gateway к
// микросервисам через метаданные gRPC. JWT проверяет только шлюз,
// внутренние сервисы доверяют заголовкам x-user-id / x-user-role,
// так как доступны лишь из внутренней сети кластера.
package authctx

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	mdUserID   = "x-user-id"
	mdUserRole = "x-user-role"
)

// Роли пользователей (совпадают с claim "role" в JWT).
const (
	RoleTenant   = "tenant"
	RoleLandlord = "landlord"
	RoleAdmin    = "admin"
)

// User — аутентифицированный пользователь текущего запроса.
type User struct {
	ID   string
	Role string
}

type ctxKey struct{}

// With кладёт пользователя в контекст.
func With(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// From достаёт пользователя из контекста; ok=false для анонимного запроса.
func From(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(ctxKey{}).(User)
	return u, ok && u.ID != ""
}

// UnaryServerInterceptor переносит пользователя из входящих метаданных
// gRPC в context.Context обработчика.
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			u := User{ID: first(md.Get(mdUserID)), Role: first(md.Get(mdUserRole))}
			if u.ID != "" {
				ctx = With(ctx, u)
			}
		}
		return next(ctx, req)
	}
}

// UnaryClientInterceptor добавляет пользователя из контекста в исходящие
// метаданные — используется шлюзом и сервисами при вызове соседей.
func UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if u, ok := From(ctx); ok {
			ctx = metadata.AppendToOutgoingContext(ctx, mdUserID, u.ID, mdUserRole, u.Role)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}
