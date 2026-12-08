// Package apperr — доменные ошибки, общие для всех сервисов.
// Слой бизнес-логики возвращает их, а транспортный слой (gRPC)
// превращает в коды статуса, не зная деталей предметной области.
package apperr

import (
	"errors"
	"fmt"
)

// Kind — категория ошибки.
type Kind int

const (
	KindInternal Kind = iota
	KindNotFound
	KindInvalid
	KindForbidden
	KindUnauthenticated
	KindConflict
)

// Error — доменная ошибка с категорией и текстом для пользователя.
type Error struct {
	Kind Kind
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

func newErr(k Kind, format string, args ...any) error {
	return &Error{Kind: k, Msg: fmt.Sprintf(format, args...)}
}

func NotFound(format string, args ...any) error  { return newErr(KindNotFound, format, args...) }
func Invalid(format string, args ...any) error   { return newErr(KindInvalid, format, args...) }
func Forbidden(format string, args ...any) error { return newErr(KindForbidden, format, args...) }
func Conflict(format string, args ...any) error  { return newErr(KindConflict, format, args...) }
func Unauthenticated(format string, args ...any) error {
	return newErr(KindUnauthenticated, format, args...)
}

// KindOf возвращает категорию ошибки (KindInternal для «чужих» ошибок).
func KindOf(err error) Kind {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind
	}
	return KindInternal
}
