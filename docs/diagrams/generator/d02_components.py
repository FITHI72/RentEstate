from dlib import *
d = Diagram(1320, 820)
SVC = dict(fill="#e8f1fb", stroke="#2f5d8a", size=12)
d.container(20, 400, 1285, 300, "", stroke="#7d8b99")
d.text(32, 688, "Внутренняя сеть кластера (Kubernetes namespace «rentestate»)", 11, bold=True, color="#7d8b99")
for i, (x, t) in enumerate([(470, "Арендатор"), (630, "Арендодатель"), (790, "Администратор")]):
    d.actor(f"u{i}", x, 8, t, size=11)
d.box("web", 450, 110, 400, 70, "Веб-клиент (SPA)\n[React, TypeScript, Apollo Client; nginx]\nкаталог, заявки, договоры, платежи", fill="#eef7f4", stroke="#2c8a78", size=12)
d.box("gw", 450, 245, 400, 85, "API Gateway\n[Go, gqlgen, GraphQL]\nаутентификация JWT, агрегация, DataLoader,\nвыдача фото /media", fill="#fff4e0", stroke="#b07a12", size=12, bold=False)
svc = [("auth", 40, "auth-service\n[Go, gRPC]\nпользователи, роли, JWT"),
       ("prop", 360, "property-service\n[Go, gRPC]\nкаталог, поиск, фото"),
       ("lease", 680, "lease-service\n[Go, gRPC]\nзаявки, договоры, платежи,\nTransactional Outbox"),
       ("integ", 1000, "integration-service\n[Go, gRPC, OData-клиент]\nвыгрузка в 1С, журнал")]
for id, x, t in svc:
    d.box(id, x, 430, 250, 78, t, **SVC)
d.db("authdb", 45, 590, 110, 70, "PostgreSQL\nauth_db")
d.db("redis", 175, 590, 110, 70, "Redis\nкэш, счётчики", fill="#fdeceb", stroke="#a33d36")
d.db("propdb", 360, 590, 110, 70, "PostgreSQL\nproperty_db")
d.db("minio", 480, 590, 110, 70, "MinIO (S3)\nфото", fill="#f1ecfa", stroke="#5d4691")
d.db("leasedb", 745, 590, 120, 70, "PostgreSQL\nlease_db")
d.db("integdb", 1000, 590, 110, 70, "PostgreSQL\nintegration_db")
d.box("mq", 360, 725, 890, 50, "RabbitMQ — topic exchange «rentestate.events»  (lease.signed, payment.paid)", fill="#fff1e6", stroke="#c2621d", size=12)
d.box("onec", 1150, 590, 145, 70, "1С:Бухгалтерия\n(OData)", stereo="внешняя система", fill="#f3f3f3", stroke="#666", size=11)
for i in range(3):
    a = d.shapes[f"u{i}"]
    d.edge(f"u{i}", "web", "", pts=[(a.cx, 88), (a.cx, 110)])
d.text(462, 98, "HTTPS", 11, color="#444", anchor="end")
d.edge("web", "gw", "GraphQL поверх HTTPS\n(JSON, multipart upload)", fs="bottom", ts="top", label_dx=95, label_dy=0, label_pos=0.15)
for id, x, t in svc:
    d.edge("gw", id, "", pts=[(650 if id in ("prop", "lease") else (560 if id == "auth" else 740), 330), None, None, (x + 125, 430)][:1] + [(650 if id in ("prop","lease") else (560 if id=="auth" else 740), 380), (x + 125, 380), (x + 125, 430)])
d.text(905, 372, "gRPC (Protocol Buffers)", 11, color="#2f5d8a", bold=True)
d.edge("auth", "authdb", "SQL", fs="bottom", ts="top", ft=0.4, tt=0.5, label_dx=16, label_dy=0)
d.edge("auth", "redis", "", fs="bottom", ts="top", ft=0.8, tt=0.5)
d.edge("prop", "redis", "кэш", pts=[(380, 508), (380, 550), (260, 550), (260, 590)], label_dy=-8)
d.edge("prop", "propdb", "SQL", pts=[(415, 508), (415, 590)], label_dx=16, label_dy=8)
d.edge("prop", "minio", "S3 API", pts=[(535, 508), (535, 590)], label_dx=26, label_dy=8)
d.edge("lease", "prop", "gRPC\nGetProperty", fs="left", ts="right", ft=0.5, tt=0.5, label_dy=-16)
d.edge("lease", "leasedb", "SQL + outbox", pts=[(805, 508), (805, 590)], label_dx=0, label_dy=0)
d.edge("lease", "mq", "публикация\nсобытий", pts=[(900, 508), (900, 725)], label_dx=0, label_pos=0.62, label_dy=0)
d.edge("mq", "prop", "lease.signed", pts=[(600, 725), (600, 508)], label_pos=0.13, label_dx=0, label_dy=0)
d.edge("mq", "integ", "lease.signed,\npayment.paid", pts=[(1128, 725), (1128, 508)], label_pos=0.12, label_dy=0)
d.edge("integ", "integdb", "SQL", pts=[(1050, 508), (1050, 590)], label_dx=0, label_dy=0)
d.edge("integ", "onec", "HTTP OData\n(Basic)", pts=[(1225, 508), (1225, 590)], label_dx=0, label_dy=0)
d.edge("integ", "auth", "gRPC GetUser", pts=[(1215, 430), (1215, 228), (100, 228), (100, 430)], dashed=True, label_pos=0.62, label_dy=0)
d.text(660, 808, "Синхронные вызовы — сплошные стрелки (gRPC/HTTP), асинхронные события — через RabbitMQ", 11, italic=True, anchor="middle", color="#555")
save(d, "02_components", "Схема основных компонентов")
