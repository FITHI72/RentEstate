-- База property_db: объекты недвижимости и их фотографии.
CREATE TABLE properties (
    id              uuid PRIMARY KEY,
    owner_id        uuid NOT NULL,             -- пользователь из auth-service (без внешнего ключа: другая БД)
    title           text NOT NULL,
    description     text NOT NULL DEFAULT '',
    type            text NOT NULL CHECK (type IN ('apartment', 'house', 'room', 'commercial')),
    city            text NOT NULL,
    address         text NOT NULL,
    area            numeric(8, 2) NOT NULL CHECK (area > 0),
    rooms           integer NOT NULL DEFAULT 1 CHECK (rooms >= 0),
    floor           integer NOT NULL DEFAULT 1,
    price_per_month bigint NOT NULL CHECK (price_per_month > 0),
    deposit         bigint NOT NULL DEFAULT 0 CHECK (deposit >= 0),
    status          text NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'rented', 'archived')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX properties_search_idx ON properties (status, city, type, price_per_month);
CREATE INDEX properties_owner_idx ON properties (owner_id);

CREATE TABLE property_photos (
    id           uuid PRIMARY KEY,
    property_id  uuid NOT NULL REFERENCES properties (id) ON DELETE CASCADE,
    object_key   text NOT NULL UNIQUE,         -- ключ объекта в бакете MinIO
    content_type text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX property_photos_property_idx ON property_photos (property_id, created_at);
