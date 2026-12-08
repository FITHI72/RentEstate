// Package grpcx содержит общую обвязку gRPC-серверов и клиентов:
// перехватчики (логирование, восстановление после паники, контекст
// пользователя), health-check для Kubernetes и корректную остановку.
package grpcx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/FITHI72/rentestate/pkg/apperr"
	"github.com/FITHI72/rentestate/pkg/authctx"
)

// MaxMsgSize — предельный размер gRPC-сообщения (фото объектов до 5 МБ
// передаются между шлюзом и property-service, а по умолчанию лимит 4 МБ).
const MaxMsgSize = 16 << 20

// NewServer создаёт gRPC-сервер с цепочкой перехватчиков.
func NewServer(log *slog.Logger) *grpc.Server {
	return grpc.NewServer(
		grpc.MaxRecvMsgSize(MaxMsgSize), grpc.MaxSendMsgSize(MaxMsgSize),
		grpc.ChainUnaryInterceptor(
			recoveryInterceptor(log),
			loggingInterceptor(log),
			authctx.UnaryServerInterceptor(),
			errorInterceptor(),
		))
}

// Serve регистрирует health-check, слушает addr и останавливает сервер
// по SIGINT/SIGTERM (Kubernetes присылает SIGTERM при перезапуске пода).
func Serve(ctx context.Context, log *slog.Logger, srv *grpc.Server, addr string) error {
	hs := health.NewServer()
	healthpb.RegisterHealthServer(srv, hs)
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		log.Info("shutting down gRPC server")
		hs.Shutdown()
		srv.GracefulStop()
	}()
	log.Info("gRPC server started", "addr", addr)
	if err := srv.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return err
	}
	return nil
}

// Dial открывает соединение с соседним сервисом. Внутри кластера трафик
// идёт без TLS (его обеспечивает service mesh/сеть кластера).
func Dial(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(authctx.UnaryClientInterceptor()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(MaxMsgSize), grpc.MaxCallSendMsgSize(MaxMsgSize)),
	)
}

func recoveryInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic in handler", "method", info.FullMethod, "panic", r, "stack", string(debug.Stack()))
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return next(ctx, req)
	}
}

func loggingInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := next(ctx, req)
		lvl := slog.LevelInfo
		if err != nil && status.Code(err) == codes.Internal {
			lvl = slog.LevelError
		}
		log.Log(ctx, lvl, "grpc call", "method", info.FullMethod,
			"code", status.Code(err).String(), "duration_ms", time.Since(start).Milliseconds(), "err", errString(err))
		return resp, err
	}
}

// errorInterceptor переводит доменные ошибки apperr в коды gRPC.
func errorInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		resp, err := next(ctx, req)
		if err == nil {
			return resp, nil
		}
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return nil, ToStatus(err)
		}
		if _, ok := status.FromError(err); ok {
			return nil, err // ошибка уже является gRPC-статусом (например, от соседнего сервиса)
		}
		return nil, ToStatus(err) // неизвестная ошибка → Internal без деталей
	}
}

// ToStatus сопоставляет категорию доменной ошибки коду gRPC.
func ToStatus(err error) error {
	code := codes.Internal
	switch apperr.KindOf(err) {
	case apperr.KindNotFound:
		code = codes.NotFound
	case apperr.KindInvalid:
		code = codes.InvalidArgument
	case apperr.KindForbidden:
		code = codes.PermissionDenied
	case apperr.KindUnauthenticated:
		code = codes.Unauthenticated
	case apperr.KindConflict:
		code = codes.FailedPrecondition
	}
	msg := err.Error()
	if code == codes.Internal {
		msg = "internal error"
	}
	return status.Error(code, msg)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
