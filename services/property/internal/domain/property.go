// Package domain — модель объекта недвижимости (агрегат Property с фотографиями).
package domain

import "time"

// Типы объектов.
const (
	TypeApartment  = "apartment"
	TypeHouse      = "house"
	TypeRoom       = "room"
	TypeCommercial = "commercial"
)

// Статусы объекта.
const (
	StatusAvailable = "available"
	StatusRented    = "rented"
	StatusArchived  = "archived"
)

// Property — объект недвижимости, сдаваемый в аренду.
type Property struct {
	ID            string
	OwnerID       string
	Title         string
	Description   string
	Type          string
	City          string
	Address       string
	Area          float64
	Rooms         int32
	Floor         int32
	PricePerMonth int64
	Deposit       int64
	Status        string
	Photos        []Photo
	CreatedAt     time.Time
}

// Photo — фотография объекта; сам файл хранится в MinIO.
type Photo struct {
	ID          string
	PropertyID  string
	ObjectKey   string
	ContentType string
}

// Filter — параметры поиска по каталогу.
type Filter struct {
	City     string
	Type     string
	MinPrice int64
	MaxPrice int64
	MinRooms int32
	Limit    int32
	Offset   int32
}

// ValidTypes — допустимые типы объектов.
var ValidTypes = map[string]bool{TypeApartment: true, TypeHouse: true, TypeRoom: true, TypeCommercial: true}
