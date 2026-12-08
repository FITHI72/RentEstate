-- База lease_db: заявки на аренду, договоры, график платежей и outbox событий.
CREATE TABLE applications (
    id           uuid PRIMARY KEY,
    property_id  uuid NOT NULL,
    tenant_id    uuid NOT NULL,
    landlord_id  uuid NOT NULL,
    message      text NOT NULL DEFAULT '',
    start_date   date NOT NULL,
    months       integer NOT NULL CHECK (months BETWEEN 1 AND 36),
    status       text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    decided_at   timestamptz
);
CREATE INDEX applications_tenant_idx ON applications (tenant_id, created_at DESC);
CREATE INDEX applications_landlord_idx ON applications (landlord_id, created_at DESC);
-- арендатор не может подать вторую активную заявку на тот же объект
CREATE UNIQUE INDEX applications_one_pending_idx ON applications (property_id, tenant_id) WHERE status = 'pending';

CREATE SEQUENCE lease_number_seq;

CREATE TABLE leases (
    id             uuid PRIMARY KEY,
    number         text NOT NULL UNIQUE,
    application_id uuid NOT NULL UNIQUE REFERENCES applications (id),
    property_id    uuid NOT NULL,
    tenant_id      uuid NOT NULL,
    landlord_id    uuid NOT NULL,
    start_date     date NOT NULL,
    end_date       date NOT NULL,
    monthly_rent   bigint NOT NULL CHECK (monthly_rent > 0),
    deposit        bigint NOT NULL DEFAULT 0,
    status         text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'terminated')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (end_date > start_date)
);
CREATE INDEX leases_tenant_idx ON leases (tenant_id);
CREATE INDEX leases_landlord_idx ON leases (landlord_id);
-- на один объект — не более одного действующего договора
CREATE UNIQUE INDEX leases_one_active_idx ON leases (property_id) WHERE status = 'active';

CREATE TABLE payments (
    id        uuid PRIMARY KEY,
    lease_id  uuid NOT NULL REFERENCES leases (id) ON DELETE CASCADE,
    period    date NOT NULL,      -- первый день расчётного месяца
    due_date  date NOT NULL,
    amount    bigint NOT NULL CHECK (amount > 0),
    status    text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid')),
    paid_at   timestamptz,
    UNIQUE (lease_id, period)
);

-- Transactional Outbox: событие пишется в той же транзакции, что и
-- изменение данных, а фоновый процесс публикует его в RabbitMQ.
CREATE TABLE outbox (
    id           uuid PRIMARY KEY,
    event_type   text NOT NULL,
    payload      jsonb NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    attempts     integer NOT NULL DEFAULT 0,
    last_error   text
);
CREATE INDEX outbox_unpublished_idx ON outbox (created_at) WHERE published_at IS NULL;
