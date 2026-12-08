-- База integration_db: соответствие объектов системы и 1С, журнал обмена.
CREATE TABLE onec_refs (
    entity_type text NOT NULL,   -- tenant | lease
    entity_id   uuid NOT NULL,   -- идентификатор в нашей системе
    onec_object text NOT NULL,   -- Catalog_Контрагенты, Catalog_ДоговорыКонтрагентов
    ref_key     uuid NOT NULL,   -- Ref_Key объекта в 1С
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (entity_type, entity_id)
);

-- Журнал обработки событий; event_id делает обработку идемпотентной
-- (RabbitMQ гарантирует доставку «как минимум один раз»).
CREATE TABLE sync_log (
    id          uuid PRIMARY KEY,
    event_id    uuid NOT NULL UNIQUE,
    event_type  text NOT NULL,
    entity_id   uuid NOT NULL,
    onec_object text NOT NULL DEFAULT '',
    onec_ref    text NOT NULL DEFAULT '',
    status      text NOT NULL CHECK (status IN ('sent', 'failed', 'retrying')),
    error       text NOT NULL DEFAULT '',
    attempts    integer NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sync_log_created_idx ON sync_log (created_at DESC);
