from dlib import *
d = Diagram(1350, 720)
DEP = dict(fill="#e8f1fb", stroke="#2f5d8a", size=11.5)
STS = dict(fill="#eef5ee", stroke="#3f7a4a", size=11.5)
SRV = dict(fill="#f3f3f3", stroke="#555", size=11.5)
d.box("br", 20, 290, 150, 90, "Браузер\n(React SPA)", stereo="device", **SRV)
d.container(200, 20, 900, 680, "«execution environment» Кластер Kubernetes · namespace «rentestate»", stroke="#2f5d8a")
d.box("ing", 230, 55, 840, 46, "Ingress (nginx-ingress) · host rentestate.local:  /  → web,   /graphql и /media → api-gateway", fill="#fff4e0", stroke="#b07a12", size=12)
d.box("web", 230, 140, 260, 78, "web ×2\nnginx + статика React · :80", stereo="Deployment", **DEP)
d.box("gw", 520, 140, 300, 78, "api-gateway ×2…6 (HPA по CPU)\nGo, gqlgen · :8080 · /healthz", stereo="Deployment", fill="#fff4e0", stroke="#b07a12", size=11.5)
d.box("cfg", 850, 140, 220, 78, "rentestate-config\nrentestate-secrets", stereo="ConfigMap / Secret", fill="#f7f3ff", stroke="#5d4691", size=11.5)
svcs = [("auth", 230, "auth-service ×2\n:50051 (gRPC)"), ("prop", 440, "property-service ×2…5\n:50052 (HPA)"),
        ("lease", 650, "lease-service ×2\n:50053"), ("integ", 860, "integration-service ×1\n:50054")]
for id, x, t in svcs:
    d.box(id, x, 290, 200 if id == "integ" else 190, 78, t, stereo="Deployment", **DEP)
stores = [("pg", 230, "postgres ×1\nPVC 5 Gi · 4 базы", "StatefulSet", STS), ("redis", 440, "redis ×1\nLRU, 256 МБ", "Deployment", dict(fill="#fdeceb", stroke="#a33d36", size=11.5)),
          ("minio", 650, "minio ×1\nPVC 10 Gi", "StatefulSet", dict(fill="#f1ecfa", stroke="#5d4691", size=11.5)),
          ("mq", 860, "rabbitmq ×1\nPVC 2 Gi", "StatefulSet", dict(fill="#fff1e6", stroke="#c2621d", size=11.5))]
for id, x, t, st, sty in stores:
    d.box(id, x, 460, 200 if id == "mq" else 190, 78, t, stereo=st, **sty)
d.box("onecm", 860, 600, 200, 70, "onec-mock ×1 (стенд)\n:8090", stereo="Deployment", fill="#f3f3f3", stroke="#777", size=11.5)
d.box("np", 230, 595, 600, 80, "NetworkPolicy: поды tier=backend принимают трафик только из namespace.\nПробы готовности: gRPC health (сервисы), HTTP (шлюз, web, MinIO).\nRollingUpdate: maxSurge=1, maxUnavailable=0 — обновление без простоя.\nРесурсы: requests/limits CPU и памяти для каждого контейнера.", fill="#ffffff", stroke="#999", dashed=True, size=11, align="left")
d.box("jenk", 1140, 40, 190, 80, "Jenkins\nCI/CD (Jenkinsfile)", stereo="server", **SRV)
d.box("reg", 1140, 175, 190, 70, "Docker Registry\nобразы rentestate/*", stereo="server", **SRV)
d.box("onec", 1140, 430, 190, 90, "1С:Бухгалтерия\nпредприятия\nвеб-публикация OData", stereo="server", **SRV)
d.edge("br", "ing", "HTTPS", pts=[(170, 335), (186, 335), (186, 78), (230, 78)], label_pos=0.04, label_dx=0, label_dy=-10)
d.edge("ing", "web", "", pts=[(360, 101), (360, 140)])
d.edge("ing", "gw", "", pts=[(670, 101), (670, 140)])
for id, x, t in svcs:
    cx = x + (100 if id == "integ" else 95)
    d.edge("gw", id, "", pts=[(670, 218), (670, 255), (cx, 255), (cx, 290)] if True else None)
d.text(690, 248, "gRPC", 11, bold=True, color="#2f5d8a")
for id, x, t in svcs:
    cx = x + (100 if id == "integ" else 95)
    d.line([(cx, 368), (cx, 420)], color="#555")
d.line([(325, 420), (960, 420)], color="#555")
for id, x, t, st, sty in stores:
    cx = x + (100 if id == "mq" else 95)
    d.edge("x", id, "", pts=[(cx, 420), (cx, 460)])
d.text(240, 438, "TCP 5432 / 6379 / 9000 / 5672", 10.5, color="#444")
d.edge("integ", "onec", "HTTP(S) OData", pts=[(1060, 329), (1110, 329), (1110, 475), (1140, 475)], label_pos=0.45, label_dx=0, label_dy=0)
d.edge("integ", "onecm", "", pts=[(1045, 368), (1045, 600)], dashed=True)
d.edge("jenk", "reg", "docker push", pts=[(1235, 120), (1235, 175)], label_dx=40, label_dy=0)
d.edge("jenk", "ing", "kubectl apply -k", pts=[(1140, 80), (1100, 80)], label_dy=-10, label_dx=-50)
d.edge("reg", "cfg", "image pull", pts=[(1140, 210), (1100, 210)], dashed=True, label_dy=-10, label_dx=-40)
save(d, "06_deploy", "Диаграмма развёртывания")
