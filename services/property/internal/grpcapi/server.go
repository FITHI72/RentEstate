// Package grpcapi — gRPC-транспорт property-service.
package grpcapi

import (
	"context"
	"time"

	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
	"github.com/FITHI72/rentestate/services/property/internal/domain"
	"github.com/FITHI72/rentestate/services/property/internal/service"
)

type Server struct {
	propertyv1.UnimplementedPropertyServiceServer
	svc *service.Properties
}

func New(svc *service.Properties) *Server { return &Server{svc: svc} }

func (s *Server) CreateProperty(ctx context.Context, r *propertyv1.CreatePropertyRequest) (*propertyv1.Property, error) {
	p, err := s.svc.Create(ctx, inputFromPB(r.GetInput()))
	if err != nil {
		return nil, err
	}
	return toPB(p), nil
}

func (s *Server) UpdateProperty(ctx context.Context, r *propertyv1.UpdatePropertyRequest) (*propertyv1.Property, error) {
	p, err := s.svc.Update(ctx, r.GetId(), inputFromPB(r.GetInput()), statusFromPB(r.GetStatus()))
	if err != nil {
		return nil, err
	}
	return toPB(p), nil
}

func (s *Server) GetProperty(ctx context.Context, r *propertyv1.GetPropertyRequest) (*propertyv1.Property, error) {
	p, err := s.svc.Get(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return toPB(p), nil
}

func (s *Server) SearchProperties(ctx context.Context, r *propertyv1.SearchPropertiesRequest) (*propertyv1.SearchPropertiesResponse, error) {
	res, err := s.svc.Search(ctx, domain.Filter{
		City: r.GetCity(), Type: typeFromPB(r.GetType()), MinPrice: r.GetMinPrice(), MaxPrice: r.GetMaxPrice(),
		MinRooms: r.GetMinRooms(), Limit: r.GetLimit(), Offset: r.GetOffset(),
	})
	if err != nil {
		return nil, err
	}
	return &propertyv1.SearchPropertiesResponse{Items: listToPB(res.Items), Total: res.Total}, nil
}

func (s *Server) ListOwnerProperties(ctx context.Context, r *propertyv1.ListOwnerPropertiesRequest) (*propertyv1.SearchPropertiesResponse, error) {
	items, err := s.svc.ListByOwner(ctx, r.GetOwnerId())
	if err != nil {
		return nil, err
	}
	return &propertyv1.SearchPropertiesResponse{Items: listToPB(items), Total: int32(len(items))}, nil
}

func (s *Server) UploadPhoto(ctx context.Context, r *propertyv1.UploadPhotoRequest) (*propertyv1.Photo, error) {
	ph, err := s.svc.UploadPhoto(ctx, r.GetPropertyId(), r.GetFileName(), r.GetContentType(), r.GetData())
	if err != nil {
		return nil, err
	}
	return photoToPB(*ph), nil
}

func (s *Server) GetPhoto(ctx context.Context, r *propertyv1.GetPhotoRequest) (*propertyv1.GetPhotoResponse, error) {
	data, ct, err := s.svc.GetPhoto(ctx, r.GetObjectKey())
	if err != nil {
		return nil, err
	}
	return &propertyv1.GetPhotoResponse{ContentType: ct, Data: data}, nil
}

// --- преобразования domain <-> protobuf ---

func inputFromPB(in *propertyv1.PropertyInput) service.Input {
	return service.Input{
		Title: in.GetTitle(), Description: in.GetDescription(), Type: typeFromPB(in.GetType()),
		City: in.GetCity(), Address: in.GetAddress(), Area: in.GetArea(), Rooms: in.GetRooms(),
		Floor: in.GetFloor(), PricePerMonth: in.GetPricePerMonth(), Deposit: in.GetDeposit(),
	}
}

func toPB(p *domain.Property) *propertyv1.Property {
	out := &propertyv1.Property{
		Id: p.ID, OwnerId: p.OwnerID, Title: p.Title, Description: p.Description, Type: typeToPB(p.Type),
		City: p.City, Address: p.Address, Area: p.Area, Rooms: p.Rooms, Floor: p.Floor,
		PricePerMonth: p.PricePerMonth, Deposit: p.Deposit, Status: statusToPB(p.Status),
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
	}
	for _, ph := range p.Photos {
		out.Photos = append(out.Photos, photoToPB(ph))
	}
	return out
}

func listToPB(items []*domain.Property) []*propertyv1.Property {
	out := make([]*propertyv1.Property, 0, len(items))
	for _, p := range items {
		out = append(out, toPB(p))
	}
	return out
}

func photoToPB(ph domain.Photo) *propertyv1.Photo {
	return &propertyv1.Photo{Id: ph.ID, PropertyId: ph.PropertyID, ObjectKey: ph.ObjectKey, ContentType: ph.ContentType}
}

var typeMap = map[propertyv1.PropertyType]string{
	propertyv1.PropertyType_PROPERTY_TYPE_APARTMENT:  domain.TypeApartment,
	propertyv1.PropertyType_PROPERTY_TYPE_HOUSE:      domain.TypeHouse,
	propertyv1.PropertyType_PROPERTY_TYPE_ROOM:       domain.TypeRoom,
	propertyv1.PropertyType_PROPERTY_TYPE_COMMERCIAL: domain.TypeCommercial,
}

func typeFromPB(t propertyv1.PropertyType) string { return typeMap[t] }

func typeToPB(t string) propertyv1.PropertyType {
	for k, v := range typeMap {
		if v == t {
			return k
		}
	}
	return propertyv1.PropertyType_PROPERTY_TYPE_UNSPECIFIED
}

var statusMap = map[propertyv1.PropertyStatus]string{
	propertyv1.PropertyStatus_PROPERTY_STATUS_AVAILABLE: domain.StatusAvailable,
	propertyv1.PropertyStatus_PROPERTY_STATUS_RENTED:    domain.StatusRented,
	propertyv1.PropertyStatus_PROPERTY_STATUS_ARCHIVED:  domain.StatusArchived,
}

func statusFromPB(s propertyv1.PropertyStatus) string { return statusMap[s] }

func statusToPB(s string) propertyv1.PropertyStatus {
	for k, v := range statusMap {
		if v == s {
			return k
		}
	}
	return propertyv1.PropertyStatus_PROPERTY_STATUS_UNSPECIFIED
}
