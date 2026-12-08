from dlib import *
d = Diagram(1340, 830)
RH = 18
def ent(id, x, y, w, title, rows, **k): return d.entity(id, x, y, w, title, rows, row_h=RH, **k)
d.container(20, 20, 280, 240, "auth_db (auth-service)", stroke="#3f6b8f")
d.container(20, 290, 280, 520, "property_db (property-service)", stroke="#3f6b8f")
d.container(320, 20, 620, 560, "lease_db (lease-service)", stroke="#3f6b8f")
d.container(960, 20, 360, 460, "integration_db (integration-service)", stroke="#3f6b8f")
U = ent("users", 40, 50, 240, "users", [("id", "uuid", "PK"), ("email", "text, unique", ""), ("password_hash", "text", ""),
    ("full_name", "text", ""), ("phone", "text", ""), ("role", "tenant|landlord|admin", ""), ("created_at", "timestamptz", "")])
P = ent("props", 40, 320, 240, "properties", [("id", "uuid", "PK"), ("owner_id", "uuid", "LR"), ("title", "text", ""), ("description", "text", ""),
    ("type", "text (enum)", ""), ("city", "text", ""), ("address", "text", ""), ("area", "numeric(8,2)", ""), ("rooms", "integer", ""),
    ("floor", "integer", ""), ("price_per_month", "bigint", ""), ("deposit", "bigint", ""), ("status", "text (enum)", ""),
    ("created_at", "timestamptz", ""), ("updated_at", "timestamptz", "")])
PH = ent("photos", 40, 670, 240, "property_photos", [("id", "uuid", "PK"), ("property_id", "uuid", "FK"), ("object_key", "text, unique", ""),
    ("content_type", "text", ""), ("created_at", "timestamptz", "")])
A = ent("apps", 340, 50, 270, "applications", [("id", "uuid", "PK"), ("property_id", "uuid", "LR"), ("tenant_id", "uuid", "LR"),
    ("landlord_id", "uuid", "LR"), ("message", "text", ""), ("start_date", "date", ""), ("months", "integer 1..36", ""),
    ("status", "pending|approved|rejected", ""), ("created_at", "timestamptz", ""), ("decided_at", "timestamptz", "")])
L = ent("leases", 650, 50, 270, "leases", [("id", "uuid", "PK"), ("number", "text, unique", ""), ("application_id", "uuid, unique", "FK"),
    ("property_id", "uuid", "LR"), ("tenant_id", "uuid", "LR"), ("landlord_id", "uuid", "LR"), ("start_date", "date", ""), ("end_date", "date", ""),
    ("monthly_rent", "bigint", ""), ("deposit", "bigint", ""), ("status", "active|completed|…", ""), ("created_at", "timestamptz", "")])
PA = ent("pays", 650, 360, 270, "payments", [("id", "uuid", "PK"), ("lease_id", "uuid", "FK"), ("period", "date", ""), ("due_date", "date", ""),
    ("amount", "bigint", ""), ("status", "pending|paid", ""), ("paid_at", "timestamptz", "")])
O = ent("outbox", 340, 330, 270, "outbox", [("id", "uuid", "PK"), ("event_type", "text", ""), ("payload", "jsonb", ""), ("created_at", "timestamptz", ""),
    ("published_at", "timestamptz", ""), ("attempts", "integer", ""), ("last_error", "text", "")], fill="#fff3e3", stroke="#b06a1e")
R = ent("refs", 980, 50, 320, "onec_refs", [("entity_type", "tenant|lease", "PK"), ("entity_id", "uuid", "PK"), ("onec_object", "text", ""),
    ("ref_key", "uuid (Ref_Key 1С)", ""), ("created_at", "timestamptz", "")])
S = ent("sync", 980, 210, 320, "sync_log", [("id", "uuid", "PK"), ("event_id", "uuid, unique", ""), ("event_type", "text", ""), ("entity_id", "uuid", ""),
    ("onec_object", "text", ""), ("onec_ref", "text", ""), ("status", "sent|retrying|failed", ""), ("error", "text", ""), ("attempts", "integer", ""),
    ("created_at", "timestamptz", ""), ("updated_at", "timestamptz", "")])
# внешние ключи внутри БД (crow's foot)
d.edge("photos", "props", "", pts=[(160, 670), (160, 616)], arrow="one", start="many")
d.edge("leases", "apps", "1 : 0..1", pts=[(650, 122), (610, 122)], arrow="one", start="one", label_dy=-10)
d.edge("pays", "leases", "", pts=[(785, 360), (785, 312)], arrow="one", start="many")
# логические ссылки между базами (без внешних ключей)
LR = dict(dashed=True, color="#8a6d3b", arrow="open", size=10)
d.edge("props", "users", "owner_id", pts=[(240, 320), (240, 182)], label_dx=0, label_dy=0, **LR)
d.edge("apps", "props", "property_id", pts=[(340, 95), (315, 95), (315, 380), (280, 380)], label_pos=0.55, label_dx=0, label_dy=0, **LR)
d.edge("apps", "users", "tenant_id,\nlandlord_id", pts=[(340, 113), (280, 113)], label_dx=0, label_dy=0, **LR)
d.edge("refs", "leases", "entity_id", pts=[(980, 140), (920, 140)], label_dy=-10, **LR)
d.text(960, 520, "Обозначения", 12, bold=True)
d.text(960, 545, "PK — первичный ключ, FK — внешний ключ внутри БД;", 11)
d.text(960, 565, "LR — логическая ссылка на данные другого сервиса", 11)
d.text(960, 585, "(хранится только идентификатор, без FOREIGN KEY:", 11)
d.text(960, 605, "у каждого микросервиса своя база данных).", 11)
d.line([(960, 635), (1010, 635)], dashed=True, color="#8a6d3b"); d.text(1020, 635, "логическая ссылка между БД", 11)
d.line([(960, 660), (1010, 660)], color="#333"); d.text(1020, 660, "связь «один ко многим» (crow’s foot)", 11)
d.text(960, 690, "Частичные уникальные индексы:", 11, bold=True)
d.text(960, 710, "applications (property_id, tenant_id) WHERE pending;", 11)
d.text(960, 730, "leases (property_id) WHERE status = 'active'.", 11)
save(d, "05_er", "ER-диаграмма баз данных")
