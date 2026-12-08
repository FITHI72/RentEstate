// Package loader — DataLoader для пользователей. Резолверы полей owner,
// tenant, landlord в списках вызываются для каждого элемента; загрузчик
// собирает идентификаторы за короткое окно и делает один пакетный
// gRPC-запрос GetUsers вместо N отдельных (решение проблемы N+1).
package loader

import (
	"context"
	"net/http"
	"sync"
	"time"

	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
)

const wait = 2 * time.Millisecond

type result struct {
	user *authv1.User
	err  error
}

// Users — загрузчик, живущий в рамках одного HTTP-запроса.
type Users struct {
	client authv1.AuthServiceClient

	mu      sync.Mutex
	cache   map[string]*result
	pending map[string][]chan *result
	timer   *time.Timer
}

func NewUsers(c authv1.AuthServiceClient) *Users {
	return &Users{client: c, cache: map[string]*result{}, pending: map[string][]chan *result{}}
}

// Load возвращает пользователя по id (nil, если не найден).
func (l *Users) Load(ctx context.Context, id string) (*authv1.User, error) {
	if id == "" {
		return nil, nil
	}
	l.mu.Lock()
	if r, ok := l.cache[id]; ok {
		l.mu.Unlock()
		return r.user, r.err
	}
	ch := make(chan *result, 1)
	l.pending[id] = append(l.pending[id], ch)
	if l.timer == nil {
		l.timer = time.AfterFunc(wait, func() { l.flush(context.WithoutCancel(ctx)) })
	}
	l.mu.Unlock()

	select {
	case r := <-ch:
		return r.user, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (l *Users) flush(ctx context.Context) {
	l.mu.Lock()
	batch := l.pending
	l.pending = map[string][]chan *result{}
	l.timer = nil
	l.mu.Unlock()

	ids := make([]string, 0, len(batch))
	for id := range batch {
		ids = append(ids, id)
	}
	resp, err := l.client.GetUsers(ctx, &authv1.GetUsersRequest{Ids: ids})
	found := map[string]*authv1.User{}
	if err == nil {
		for _, u := range resp.GetUsers() {
			found[u.GetId()] = u
		}
	}
	l.mu.Lock()
	for id, chans := range batch {
		r := &result{user: found[id], err: err}
		l.cache[id] = r
		for _, ch := range chans {
			ch <- r
		}
	}
	l.mu.Unlock()
}

type ctxKey struct{}

// Middleware создаёт новый загрузчик на каждый HTTP-запрос.
func Middleware(c authv1.AuthServiceClient, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), ctxKey{}, NewUsers(c))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// For достаёт загрузчик из контекста.
func For(ctx context.Context) *Users {
	l, _ := ctx.Value(ctxKey{}).(*Users)
	return l
}
