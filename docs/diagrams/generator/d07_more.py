from dlib import *
# ---------- 07: контракты API ----------
d = Diagram(1340, 620)
IF = dict(fill="#ffffff", stroke="#2f5d8a", rounded=False, size=11, align="left")
d.box("cli", 20, 40, 200, 70, "Веб-клиент\n(Apollo Client)", stereo="component", fill="#eef7f4", stroke="#2c8a78", size=12)
d.box("gql", 20, 150, 340, 400, "**«interface» GraphQL API  POST /graphql**\n\ntype Query {\n  me: User\n  properties(filter, limit, offset): PropertyPage!\n  property(id: ID!): Property\n  myProperties: [Property!]!\n  myApplications: [Application!]!\n  incomingApplications: [Application!]!\n  myLeases: [Lease!]!\n  lease(id: ID!): Lease\n  syncLog(limit: Int): [SyncRecord!]!\n}\ntype Mutation {\n  register(input): AuthPayload!\n  login(email, password): AuthPayload!\n  createProperty(input): Property!\n  updateProperty(id, input, status): Property!\n  uploadPropertyPhoto(propertyId, file: Upload!)\n  applyForProperty(input): Application!\n  approveApplication(id): Lease!\n  rejectApplication(id): Application!\n  payPayment(id): Payment!\n}\nОшибки: extensions.code = BAD_USER_INPUT |\nNOT_FOUND | FORBIDDEN | UNAUTHENTICATED | CONFLICT", **IF)
d.box("gw", 400, 330, 210, 90, "API Gateway\n(gqlgen, резолверы,\nDataLoader)", stereo="component", fill="#fff4e0", stroke="#b07a12", size=12)
rpc = [("ia", 30, "«interface» auth.v1.AuthService\n  Register(RegisterRequest) → AuthResponse\n  Login(LoginRequest) → AuthResponse\n  GetUser(GetUserRequest) → User\n  GetUsers(GetUsersRequest) → GetUsersResponse"),
       ("ip", 135, "«interface» property.v1.PropertyService\n  CreateProperty / UpdateProperty → Property\n  GetProperty(GetPropertyRequest) → Property\n  SearchProperties(Search…Request) → …Response\n  ListOwnerProperties → SearchPropertiesResponse\n  UploadPhoto(UploadPhotoRequest) → Photo\n  GetPhoto(GetPhotoRequest) → GetPhotoResponse"),
       ("il", 265, "«interface» lease.v1.LeaseService\n  CreateApplication → Application\n  ListTenantApplications / ListLandlord… → List…\n  ApproveApplication(Decide…Request) → Lease\n  RejectApplication(Decide…Request) → Application\n  ListLeases / GetLease → Lease\n  PayPayment(PayPaymentRequest) → Payment"),
       ("ii", 395, "«interface» integration.v1.IntegrationService\n  ListSyncRecords(ListSyncRecordsRequest)\n      → ListSyncRecordsResponse")]
hs = {"ia": 86, "ip": 112, "il": 112, "ii": 60}
for id, y, t in rpc:
    d.box(id, 690, y, 370, hs[id], t, **IF)
comp = [("ca", "auth-service", 30), ("cp", "property-service", 135), ("cl", "lease-service", 265), ("ci", "integration-service", 395)]
for (cid, t, y), (iid, _, _) in zip(comp, rpc):
    d.box(cid, 1140, y + hs[iid] / 2 - 28, 180, 56, t, stereo="component", fill="#e8f1fb", stroke="#2f5d8a", size=12)
    d.edge(cid, iid, "", fs="left", ts="right", tt=0.5, arrow="tri", dashed=True)   # реализация интерфейса
    d.edge("gw", iid, "", pts=[(610, 375), (650, 375), (650, y + hs[iid] / 2), (690, y + hs[iid] / 2)], arrow="open", dashed=True)
d.text(655, 600, "«use» — шлюз вызывает интерфейсы по gRPC (HTTP/2, Protocol Buffers)", 11, italic=True, color="#555", anchor="middle")
d.edge("cli", "gql", "«use»", pts=[(120, 110), (120, 150)], dashed=True, label_dx=30, label_dy=0)
d.edge("gw", "gql", "", pts=[(400, 375), (350, 375)], arrow="tri", dashed=True)
d.box("ev", 690, 480, 370, 80, "**«event» rentestate.events (RabbitMQ, topic)**\nlease.signed: lease_id, number, property_id, tenant_id,\n      landlord_id, start_date, end_date, monthly_rent, deposit\npayment.paid: payment_id, lease_id, period, amount, paid_at", fill="#fff8f0", stroke="#c2621d", rounded=False, size=10.5, align="left")
save(d, "07_api", "API и контракты между компонентами")

# ---------- 08: состояния ----------
d = Diagram(1200, 430)
ST = dict(fill="#f4f8fc", stroke="#2f5d8a", size=12)
def init(x, y):
    d.items.append(("ellipse", Shape(d._id(), x, y, 18, 18), dict(text="", fill="#222", stroke="#222", size=1)))
def final(x, y):
    d.items.append(("ellipse", Shape(d._id(), x, y, 22, 22), dict(text="", fill="#fff", stroke="#222", size=1)))
    d.items.append(("ellipse", Shape(d._id(), x + 5, y + 5, 12, 12), dict(text="", fill="#222", stroke="#222", size=1)))
d.container(10, 10, 560, 410, "Заявка (Application)", stroke="#4a5a6a")
init(40, 191)
d.box("pend", 100, 175, 150, 50, "PENDING\nна рассмотрении", **ST)
d.box("appr", 380, 80, 150, 50, "APPROVED\nодобрена", fill="#eef7ef", stroke="#3f7a4a", size=12)
d.box("rej", 380, 290, 150, 50, "REJECTED\nотклонена", fill="#fcefef", stroke="#a33d36", size=12)
d.edge("x", "pend", "подача (арендатор)", pts=[(58, 200), (100, 200)], label_dy=-24, label_dx=10)
d.edge("pend", "appr", "approve [владелец,\nобъект свободен]\n/ создать Lease", pts=[(250, 190), (300, 190), (300, 105), (380, 105)], label_pos=0.55, label_dx=0, label_dy=0)
d.edge("pend", "rej", "reject [владелец] или\nодобрена другая заявка", pts=[(250, 212), (300, 212), (300, 315), (380, 315)], label_pos=0.5, label_dx=0, label_dy=0)
final(535, 383); final(535, 22)
d.edge("appr", "x", "", pts=[(455, 80), (455, 33), (535, 33)])
d.edge("rej", "x", "", pts=[(455, 340), (455, 394), (535, 394)])
d.container(600, 10, 590, 410, "Договор (Lease) и платёж (Payment)", stroke="#4a5a6a")
init(630, 101)
d.box("act", 690, 85, 150, 50, "ACTIVE\nдействует", fill="#eef7ef", stroke="#3f7a4a", size=12)
d.box("comp", 1000, 40, 160, 50, "COMPLETED\nзавершён", **ST)
d.box("term", 1000, 130, 160, 50, "TERMINATED\nрасторгнут", fill="#fcefef", stroke="#a33d36", size=12)
d.edge("x", "act", "lease.signed", pts=[(648, 110), (690, 110)], label_dy=-24)
d.edge("act", "comp", "[дата окончания]", pts=[(840, 100), (920, 100), (920, 65), (1000, 65)], label_pos=0.5, label_dx=0, label_dy=0)
d.edge("act", "term", "расторжение", pts=[(840, 122), (920, 122), (920, 155), (1000, 155)], label_pos=0.5, label_dy=0)
init(630, 281)
d.box("ppend", 690, 265, 150, 50, "PENDING\nк оплате", **ST)
d.box("pover", 690, 355, 150, 50, "OVERDUE\nпросрочен", fill="#fcefef", stroke="#a33d36", size=12)
d.box("ppaid", 1000, 265, 160, 50, "PAID\nоплачен", fill="#eef7ef", stroke="#3f7a4a", size=12)
d.edge("x", "ppend", "график", pts=[(648, 290), (690, 290)], label_dy=-24)
d.edge("ppend", "pover", "[due_date < сегодня]", pts=[(765, 315), (765, 355)], label_dx=62, label_dy=0)
d.edge("ppend", "ppaid", "pay / payment.paid", pts=[(840, 290), (1000, 290)], label_dy=-12)
d.edge("pover", "ppaid", "pay / payment.paid", pts=[(840, 380), (1080, 380), (1080, 315)], label_pos=0.4, label_dy=-12)
d.text(895, 410, "OVERDUE вычисляется при чтении и в БД не хранится", 10.5, italic=True, anchor="middle", color="#555")
save(d, "08_states", "Диаграмма состояний")

# ---------- 09: слои микросервиса ----------
d = Diagram(1200, 470)
L = dict(rounded=False, size=12)
d.box("t", 40, 30, 520, 70, "Транспортный слой — internal/grpcapi\nпреобразование protobuf ↔ доменные модели, коды ошибок gRPC", fill="#fff4e0", stroke="#b07a12", **L)
d.box("s", 40, 140, 520, 80, "Слой бизнес-логики — internal/service\nправила предметной области, проверка прав (authctx),\nсценарии: Apply, Approve, Pay …", fill="#e8f1fb", stroke="#2f5d8a", **L)
d.box("dm", 40, 260, 250, 70, "Доменная модель — internal/domain\nApplication, Lease, Payment,\nBuildSchedule()", fill="#eef5ee", stroke="#3f7a4a", rounded=False, size=11)
d.box("r", 310, 260, 250, 70, "Репозитории (порты/адаптеры)\ninternal/repository, clients,\noutbox", fill="#f7f3ff", stroke="#5d4691", rounded=False, size=11)
d.box("inf", 40, 370, 520, 60, "Инфраструктура: PostgreSQL (pgx) · Redis · MinIO · RabbitMQ · gRPC-клиенты", fill="#f3f3f3", stroke="#666", **L)
d.edge("t", "s", "", pts=[(300, 100), (300, 140)])
d.edge("s", "dm", "", pts=[(165, 220), (165, 260)])
d.edge("s", "r", "интерфейсы\n(Repository, Catalog)", pts=[(435, 220), (435, 260)], label_dx=70, label_dy=0)
d.edge("r", "inf", "", pts=[(435, 330), (435, 370)])
d.text(600, 40, "Общий каркас всех сервисов (pkg/)", 13, bold=True)
items = ["grpcx — сервер с перехватчиками: восстановление после", "   паники, журнал вызовов, пользователь из метаданных,", "   перевод доменных ошибок apperr в коды gRPC, health-check", "authctx — передача x-user-id / x-user-role от шлюза", "events — публикация/подписка RabbitMQ, переподключение", "pgdb — пул соединений, встроенные SQL-миграции (embed)", "jwtx — выпуск и проверка JWT (HS256)", "config, logger — настройки из окружения, JSON-журнал (slog)"]
for i, t in enumerate(items):
    d.text(610, 72 + i * 22, t, 11.5)
d.text(600, 270, "Направление зависимостей", 13, bold=True)
for i, t in enumerate(["Верхние слои зависят от нижних только через интерфейсы,", "объявленные в слое бизнес-логики (инверсия зависимостей).", "Благодаря этому сервис тестируется без БД (заглушки",
                       "репозиториев), а хранилище можно заменить, не меняя", "правила предметной области."]):
    d.text(610, 300 + i * 22, t, 11.5)
save(d, "09_layers", "Слоистая структура микросервиса")

# ---------- 10: CI/CD ----------
d = Diagram(1300, 300)
steps = [("git", "Разработчик\ngit push → GitHub", "#f3f3f3", "#666"), ("chk", "Jenkins:\nCheckout", "#fff4e0", "#b07a12"),
         ("tst", "Tests (параллельно)\ngo vet, go test -race\nnpm ci, tsc, vite build", "#e8f1fb", "#2f5d8a"),
         ("img", "Build images\n7 образов Docker\n(multi-stage, distroless)", "#e8f1fb", "#2f5d8a"),
         ("push", "Push\nв Docker Registry\nтег = SHA коммита", "#eef5ee", "#3f7a4a"),
         ("dep", "Deploy\nkustomize set image,\nkubectl apply -k,\nrollout status", "#eef5ee", "#3f7a4a"),
         ("smk", "Smoke test\nGraphQL-запрос\nк Ingress", "#eef5ee", "#3f7a4a")]
x = 20
for i, (id, t, f, s) in enumerate(steps):
    d.box(id, x, 70, 160, 100, t, fill=f, stroke=s, size=11.5)
    if i:
        d.edge(steps[i - 1][0], id, "", fs="right", ts="left")
    x += 182
d.container(196, 30, 1090, 180, "Jenkinsfile (declarative pipeline)", stroke="#b07a12")
d.text(20, 235, "Стадии Push, Deploy и Smoke test выполняются только для ветки main. При ошибке тестов конвейер останавливается и развёртывание не происходит;", 11, color="#444")
d.text(20, 257, "Kubernetes выполняет RollingUpdate (maxUnavailable = 0), поэтому новая версия выкатывается без простоя, а неуспешная — не принимает трафик (readiness).", 11, color="#444")
save(d, "10_cicd", "Конвейер CI/CD")
