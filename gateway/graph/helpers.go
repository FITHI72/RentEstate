package graph

import (
	"context"
	"net/http"

	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/FITHI72/rentestate/gateway/graph/model"
	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
	"github.com/FITHI72/rentestate/pkg/authctx"
)

func authPayload(resp *authv1.AuthResponse) *model.AuthPayload {
	return &model.AuthPayload{Token: resp.GetAccessToken(), ExpiresAt: int(resp.GetExpiresAt()), User: userToModel(resp.GetUser())}
}

func (r *Resolver) getProperty(ctx context.Context, id string) (*model.Property, error) {
	p, err := r.PropertyClient.GetProperty(ctx, &propertyv1.GetPropertyRequest{Id: id})
	if err != nil {
		return nil, err
	}
	return propertyToModel(p), nil
}

// requireUser — запрос должен быть выполнен вошедшим пользователем.
func requireUser(ctx context.Context) (authctx.User, error) {
	u, ok := authctx.From(ctx)
	if !ok {
		return u, &gqlerror.Error{Message: "требуется вход в систему", Extensions: map[string]any{"code": "UNAUTHENTICATED"}}
	}
	return u, nil
}

// userError — ошибка валидации, показываемая пользователю как есть.
func userError(msg string) error {
	return &gqlerror.Error{Message: msg, Extensions: map[string]any{"code": "BAD_USER_INPUT"}}
}

func deref(v *int, def int) int {
	if v == nil {
		return def
	}
	return *v
}

func detectImageType(data []byte) string {
	return http.DetectContentType(data)
}
