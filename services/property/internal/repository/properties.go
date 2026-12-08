// Package repository — хранение объектов недвижимости в PostgreSQL.
package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FITHI72/rentestate/pkg/apperr"
	"github.com/FITHI72/rentestate/services/property/internal/domain"
)

type Properties struct {
	db *pgxpool.Pool
}

func NewProperties(db *pgxpool.Pool) *Properties { return &Properties{db: db} }

const cols = `id, owner_id, title, description, type, city, address, area::float8, rooms, floor,
	price_per_month, deposit, status, created_at`

func scan(row pgx.Row) (*domain.Property, error) {
	var p domain.Property
	err := row.Scan(&p.ID, &p.OwnerID, &p.Title, &p.Description, &p.Type, &p.City, &p.Address, &p.Area,
		&p.Rooms, &p.Floor, &p.PricePerMonth, &p.Deposit, &p.Status, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("объект не найден")
	}
	return &p, err
}

func (r *Properties) Create(ctx context.Context, p *domain.Property) error {
	return r.db.QueryRow(ctx, `INSERT INTO properties
		(id, owner_id, title, description, type, city, address, area, rooms, floor, price_per_month, deposit, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING created_at`,
		p.ID, p.OwnerID, p.Title, p.Description, p.Type, p.City, p.Address, p.Area, p.Rooms, p.Floor,
		p.PricePerMonth, p.Deposit, p.Status).Scan(&p.CreatedAt)
}

func (r *Properties) Update(ctx context.Context, p *domain.Property) error {
	tag, err := r.db.Exec(ctx, `UPDATE properties SET title=$2, description=$3, type=$4, city=$5, address=$6,
		area=$7, rooms=$8, floor=$9, price_per_month=$10, deposit=$11, status=$12, updated_at=now() WHERE id=$1`,
		p.ID, p.Title, p.Description, p.Type, p.City, p.Address, p.Area, p.Rooms, p.Floor,
		p.PricePerMonth, p.Deposit, p.Status)
	if err == nil && tag.RowsAffected() == 0 {
		return apperr.NotFound("объект не найден")
	}
	return err
}

// SetStatus меняет статус (вызывается обработчиком события lease.signed).
func (r *Properties) SetStatus(ctx context.Context, id, status string) error {
	_, err := r.db.Exec(ctx, `UPDATE properties SET status=$2, updated_at=now() WHERE id=$1`, id, status)
	return err
}

// Get возвращает объект вместе с фотографиями.
func (r *Properties) Get(ctx context.Context, id string) (*domain.Property, error) {
	p, err := scan(r.db.QueryRow(ctx, `SELECT `+cols+` FROM properties WHERE id=$1`, id))
	if err != nil {
		return nil, err
	}
	if err := r.attachPhotos(ctx, []*domain.Property{p}); err != nil {
		return nil, err
	}
	return p, nil
}

// Search — поиск по каталогу с фильтрами и пагинацией (только свободные объекты).
func (r *Properties) Search(ctx context.Context, f domain.Filter) ([]*domain.Property, int32, error) {
	where := []string{"status = 'available'"}
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.City != "" {
		add("city ILIKE $%d", f.City)
	}
	if f.Type != "" {
		add("type = $%d", f.Type)
	}
	if f.MinPrice > 0 {
		add("price_per_month >= $%d", f.MinPrice)
	}
	if f.MaxPrice > 0 {
		add("price_per_month <= $%d", f.MaxPrice)
	}
	if f.MinRooms > 0 {
		add("rooms >= $%d", f.MinRooms)
	}
	cond := strings.Join(where, " AND ")

	var total int32
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM properties WHERE `+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit, f.Offset)
	q := fmt.Sprintf(`SELECT %s FROM properties WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		cols, cond, len(args)-1, len(args))
	items, err := r.query(ctx, q, args...)
	return items, total, err
}

func (r *Properties) ListByOwner(ctx context.Context, ownerID string) ([]*domain.Property, error) {
	return r.query(ctx, `SELECT `+cols+` FROM properties WHERE owner_id=$1 ORDER BY created_at DESC`, ownerID)
}

func (r *Properties) AddPhoto(ctx context.Context, ph domain.Photo) error {
	_, err := r.db.Exec(ctx, `INSERT INTO property_photos (id, property_id, object_key, content_type) VALUES ($1,$2,$3,$4)`,
		ph.ID, ph.PropertyID, ph.ObjectKey, ph.ContentType)
	return err
}

func (r *Properties) CountPhotos(ctx context.Context, propertyID string) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM property_photos WHERE property_id=$1`, propertyID).Scan(&n)
	return n, err
}

func (r *Properties) query(ctx context.Context, q string, args ...any) ([]*domain.Property, error) {
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []*domain.Property
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, r.attachPhotos(ctx, res)
}

// attachPhotos подгружает фото одним запросом для всего списка (без N+1).
func (r *Properties) attachPhotos(ctx context.Context, items []*domain.Property) error {
	if len(items) == 0 {
		return nil
	}
	byID := make(map[string]*domain.Property, len(items))
	ids := make([]string, 0, len(items))
	for _, p := range items {
		byID[p.ID] = p
		ids = append(ids, p.ID)
	}
	rows, err := r.db.Query(ctx, `SELECT id, property_id, object_key, content_type FROM property_photos
		WHERE property_id = ANY($1::uuid[]) ORDER BY created_at`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var ph domain.Photo
		if err := rows.Scan(&ph.ID, &ph.PropertyID, &ph.ObjectKey, &ph.ContentType); err != nil {
			return err
		}
		if p := byID[ph.PropertyID]; p != nil {
			p.Photos = append(p.Photos, ph)
		}
	}
	return rows.Err()
}
