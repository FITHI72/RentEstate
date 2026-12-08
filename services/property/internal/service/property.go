// Package service — бизнес-логика каталога недвижимости.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"path"
	"strings"

	"github.com/google/uuid"

	"github.com/FITHI72/rentestate/pkg/apperr"
	"github.com/FITHI72/rentestate/pkg/authctx"
	"github.com/FITHI72/rentestate/services/property/internal/cache"
	"github.com/FITHI72/rentestate/services/property/internal/domain"
)

// Repository — порт хранилища объектов.
type Repository interface {
	Create(ctx context.Context, p *domain.Property) error
	Update(ctx context.Context, p *domain.Property) error
	SetStatus(ctx context.Context, id, status string) error
	Get(ctx context.Context, id string) (*domain.Property, error)
	Search(ctx context.Context, f domain.Filter) ([]*domain.Property, int32, error)
	ListByOwner(ctx context.Context, ownerID string) ([]*domain.Property, error)
	AddPhoto(ctx context.Context, ph domain.Photo) error
	CountPhotos(ctx context.Context, propertyID string) (int, error)
}

// ObjectStorage — порт хранилища файлов.
type ObjectStorage interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, string, error)
}

const (
	maxPhotos     = 10
	maxPhotoBytes = 5 << 20 // 5 МБ
)

var allowedImages = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

type Properties struct {
	repo  Repository
	cache *cache.Cache
	files ObjectStorage
	log   *slog.Logger
}

func New(repo Repository, c *cache.Cache, files ObjectStorage, log *slog.Logger) *Properties {
	return &Properties{repo: repo, cache: c, files: files, log: log}
}

// Input — редактируемые поля объекта.
type Input struct {
	Title, Description, Type, City, Address string
	Area                                    float64
	Rooms, Floor                            int32
	PricePerMonth, Deposit                  int64
}

func (in Input) validate() error {
	switch {
	case strings.TrimSpace(in.Title) == "":
		return apperr.Invalid("укажите название объявления")
	case !domain.ValidTypes[in.Type]:
		return apperr.Invalid("неизвестный тип объекта")
	case strings.TrimSpace(in.City) == "" || strings.TrimSpace(in.Address) == "":
		return apperr.Invalid("укажите город и адрес")
	case in.Area <= 0:
		return apperr.Invalid("площадь должна быть больше нуля")
	case in.PricePerMonth <= 0:
		return apperr.Invalid("укажите стоимость аренды")
	case in.Deposit < 0 || in.Rooms < 0:
		return apperr.Invalid("залог и число комнат не могут быть отрицательными")
	}
	return nil
}

func (in Input) apply(p *domain.Property) {
	p.Title, p.Description, p.Type = strings.TrimSpace(in.Title), strings.TrimSpace(in.Description), in.Type
	p.City, p.Address = strings.TrimSpace(in.City), strings.TrimSpace(in.Address)
	p.Area, p.Rooms, p.Floor = in.Area, in.Rooms, in.Floor
	p.PricePerMonth, p.Deposit = in.PricePerMonth, in.Deposit
}

// Create публикует новый объект; доступно арендодателю и администратору.
func (s *Properties) Create(ctx context.Context, in Input) (*domain.Property, error) {
	u, ok := authctx.From(ctx)
	if !ok {
		return nil, apperr.Unauthenticated("требуется вход")
	}
	if u.Role != authctx.RoleLandlord && u.Role != authctx.RoleAdmin {
		return nil, apperr.Forbidden("размещать объекты может только арендодатель")
	}
	if err := in.validate(); err != nil {
		return nil, err
	}
	p := &domain.Property{ID: uuid.NewString(), OwnerID: u.ID, Status: domain.StatusAvailable}
	in.apply(p)
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	s.cache.Invalidate(ctx, p.ID)
	return p, nil
}

// Update изменяет объект; status == "" — статус не меняется.
func (s *Properties) Update(ctx context.Context, id string, in Input, status string) (*domain.Property, error) {
	p, err := s.ownedProperty(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := in.validate(); err != nil {
		return nil, err
	}
	in.apply(p)
	if status != "" {
		if status == domain.StatusRented {
			return nil, apperr.Invalid("статус «сдан» устанавливается автоматически при заключении договора")
		}
		p.Status = status
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	s.cache.Invalidate(ctx, id)
	return s.repo.Get(ctx, id)
}

// Get читает карточку объекта, сначала из Redis (cache-aside).
func (s *Properties) Get(ctx context.Context, id string) (*domain.Property, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperr.NotFound("объект не найден")
	}
	if p, ok := s.cache.GetProperty(ctx, id); ok {
		return p, nil
	}
	p, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	s.cache.SetProperty(ctx, p)
	return p, nil
}

// Search ищет свободные объекты; результаты кэшируются на минуту.
func (s *Properties) Search(ctx context.Context, f domain.Filter) (*cache.SearchResult, error) {
	if f.Limit <= 0 || f.Limit > 50 {
		f.Limit = 12
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	if f.Type != "" && !domain.ValidTypes[f.Type] {
		return nil, apperr.Invalid("неизвестный тип объекта")
	}
	f.City = strings.TrimSpace(f.City)
	if res, ok := s.cache.GetSearch(ctx, f); ok {
		return res, nil
	}
	items, total, err := s.repo.Search(ctx, f)
	if err != nil {
		return nil, err
	}
	res := &cache.SearchResult{Items: items, Total: total}
	s.cache.SetSearch(ctx, f, res)
	return res, nil
}

// ListByOwner — объекты арендодателя (все статусы).
func (s *Properties) ListByOwner(ctx context.Context, ownerID string) ([]*domain.Property, error) {
	u, ok := authctx.From(ctx)
	if !ok {
		return nil, apperr.Unauthenticated("требуется вход")
	}
	if u.ID != ownerID && u.Role != authctx.RoleAdmin {
		return nil, apperr.Forbidden("нет доступа")
	}
	return s.repo.ListByOwner(ctx, ownerID)
}

// UploadPhoto сохраняет фото в MinIO и регистрирует его в БД.
func (s *Properties) UploadPhoto(ctx context.Context, propertyID, fileName, contentType string, data []byte) (*domain.Photo, error) {
	if _, err := s.ownedProperty(ctx, propertyID); err != nil {
		return nil, err
	}
	ext, ok := allowedImages[contentType]
	if !ok {
		return nil, apperr.Invalid("допустимы только изображения JPEG, PNG или WebP")
	}
	if len(data) == 0 || len(data) > maxPhotoBytes {
		return nil, apperr.Invalid("размер фото должен быть от 1 байта до 5 МБ")
	}
	n, err := s.repo.CountPhotos(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	if n >= maxPhotos {
		return nil, apperr.Conflict("у объекта уже %d фотографий — это максимум", maxPhotos)
	}
	if e := strings.ToLower(path.Ext(fileName)); e != "" && len(e) <= 5 {
		ext = e
	}
	ph := domain.Photo{ID: uuid.NewString(), PropertyID: propertyID, ContentType: contentType}
	ph.ObjectKey = fmt.Sprintf("properties/%s/%s%s", propertyID, ph.ID, ext)
	if err := s.files.Put(ctx, ph.ObjectKey, contentType, data); err != nil {
		return nil, fmt.Errorf("put to minio: %w", err)
	}
	if err := s.repo.AddPhoto(ctx, ph); err != nil {
		return nil, err
	}
	s.cache.Invalidate(ctx, propertyID)
	return &ph, nil
}

// GetPhoto отдаёт файл фото (шлюз проксирует его браузеру).
func (s *Properties) GetPhoto(ctx context.Context, key string) ([]byte, string, error) {
	if !strings.HasPrefix(key, "properties/") || strings.Contains(key, "..") {
		return nil, "", apperr.NotFound("файл не найден")
	}
	data, ct, err := s.files.Get(ctx, key)
	if err != nil {
		return nil, "", apperr.NotFound("файл не найден")
	}
	return data, ct, nil
}

// MarkRented — реакция на событие lease.signed: объект сдан.
func (s *Properties) MarkRented(ctx context.Context, propertyID string) error {
	if err := s.repo.SetStatus(ctx, propertyID, domain.StatusRented); err != nil {
		return err
	}
	s.cache.Invalidate(ctx, propertyID)
	s.log.Info("property marked as rented", "property_id", propertyID)
	return nil
}

func (s *Properties) ownedProperty(ctx context.Context, id string) (*domain.Property, error) {
	u, ok := authctx.From(ctx)
	if !ok {
		return nil, apperr.Unauthenticated("требуется вход")
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperr.NotFound("объект не найден")
	}
	p, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != u.ID && u.Role != authctx.RoleAdmin {
		return nil, apperr.Forbidden("изменять объект может только его владелец")
	}
	return p, nil
}
