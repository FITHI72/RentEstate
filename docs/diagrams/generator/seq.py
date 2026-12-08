from dlib import *
def sequence(name, title, lifelines, msgs, W, H, notes=()):
    d = Diagram(W, H)
    xs = {}
    for key, x, label, kind in lifelines:
        xs[key] = x
        if kind == "actor":
            d.actor(key, x - 18, 6, label, size=11)
            top = 92
        else:
            fill = {"svc": "#e8f1fb", "db": "#eaf2fb", "ext": "#f3f3f3", "gw": "#fff4e0", "web": "#eef7f4", "mq": "#fff1e6"}[kind]
            d.box(key, x - 66, 14, 132, 50, label, fill=fill, stroke="#4a6176", size=11.5)
            top = 64
        d.line([(x, top), (x, H - 16)], dashed=True, color="#8a98a6", sw=1)
    for m in msgs:
        if m[0] == "sep":
            _, y, text = m
            d.line([(10, y), (W - 10, y)], dashed=True, color="#b0752a", sw=1.2)
            d.box(f"sep{y}", W / 2 - 200, y - 12, 400, 24, text, fill="#fff7ea", stroke="#b0752a", size=11)
            continue
        a, b, y, label = m[:4]
        ret = len(m) > 4 and m[4] == "ret"
        x1, x2 = xs[a], xs[b]
        if a == b:
            d.edge(a, b, "", pts=[(x1, y - 8), (x1 + 34, y - 8), (x1 + 34, y + 8), (x1 + 4, y + 8)], arrow="open")
            d.text(x1 + 40, y, label, 10.5, anchor="start")
            continue
        dx = 4 if x2 > x1 else -4
        d.edge(a, b, label, pts=[(x1, y), (x2 - dx, y)], dashed=ret, arrow="open" if ret else "block", label_dy=-9, size=10.5)
    for x, y, t in notes:
        d.text(x, y, t, 10.5, italic=True, color="#555", anchor="start")
    save(d, name, title)
