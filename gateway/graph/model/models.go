// Package model — модели GraphQL. Здесь вручную описаны типы со связями
// (поля owner, tenant, property и т.п. разрешаются отдельными резолверами
// по идентификаторам); остальные модели генерирует gqlgen (models_gen.go).
package model

// Property — объект недвижимости; Owner разрешается через auth-service.
type Property struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Description   string         `json:"description"`
	Type          PropertyType   `json:"type"`
	City          string         `json:"city"`
	Address       string         `json:"address"`
	Area          float64        `json:"area"`
	Rooms         int32          `json:"rooms"`
	Floor         int32          `json:"floor"`
	PricePerMonth int64          `json:"pricePerMonth"`
	Deposit       int64          `json:"deposit"`
	Status        PropertyStatus `json:"status"`
	Photos        []*Photo       `json:"photos"`
	CreatedAt     string         `json:"createdAt"`
	OwnerID       string         `json:"-"`
}

// Application — заявка; связи разрешаются резолверами.
type Application struct {
	ID         string            `json:"id"`
	Message    string            `json:"message"`
	StartDate  string            `json:"startDate"`
	Months     int32             `json:"months"`
	Status     ApplicationStatus `json:"status"`
	CreatedAt  string            `json:"createdAt"`
	PropertyID string            `json:"-"`
	TenantID   string            `json:"-"`
	LandlordID string            `json:"-"`
}

// Lease — договор аренды.
type Lease struct {
	ID          string      `json:"id"`
	Number      string      `json:"number"`
	StartDate   string      `json:"startDate"`
	EndDate     string      `json:"endDate"`
	MonthlyRent int64       `json:"monthlyRent"`
	Deposit     int64       `json:"deposit"`
	Status      LeaseStatus `json:"status"`
	Payments    []*Payment  `json:"payments"`
	CreatedAt   string      `json:"createdAt"`
	PropertyID  string      `json:"-"`
	TenantID    string      `json:"-"`
	LandlordID  string      `json:"-"`
}
