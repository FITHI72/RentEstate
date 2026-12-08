// Package grpcapi — gRPC-транспорт integration-service.
package grpcapi

import (
	"context"
	"time"

	integrationv1 "github.com/FITHI72/rentestate/gen/go/integration/v1"
	"github.com/FITHI72/rentestate/pkg/apperr"
	"github.com/FITHI72/rentestate/pkg/authctx"
	"github.com/FITHI72/rentestate/services/integration/internal/service"
)

type Server struct {
	integrationv1.UnimplementedIntegrationServiceServer
	svc *service.Sync
}

func New(svc *service.Sync) *Server { return &Server{svc: svc} }

// ListSyncRecords — журнал обмена с 1С (только администратор).
func (s *Server) ListSyncRecords(ctx context.Context, r *integrationv1.ListSyncRecordsRequest) (*integrationv1.ListSyncRecordsResponse, error) {
	u, ok := authctx.From(ctx)
	if !ok || u.Role != authctx.RoleAdmin {
		return nil, apperr.Forbidden("журнал обмена доступен администратору")
	}
	recs, err := s.svc.Records(ctx, r.GetLimit())
	if err != nil {
		return nil, err
	}
	resp := &integrationv1.ListSyncRecordsResponse{}
	for _, rec := range recs {
		resp.Items = append(resp.Items, &integrationv1.SyncRecord{
			Id: rec.ID, EventType: rec.EventType, EntityId: rec.EntityID, OnecObject: rec.OnecObject,
			OnecRef: rec.OnecRef, Status: rec.Status, Error: rec.Error, Attempts: rec.Attempts,
			CreatedAt: rec.CreatedAt.Format(time.RFC3339),
		})
	}
	return resp, nil
}
