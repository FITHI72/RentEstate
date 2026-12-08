"""Мини-библиотека диаграмм: одно описание → SVG (для PNG) и .drawio (mxGraph XML)."""
import html, math

FONT = "Arial"

def esc(s): return html.escape(str(s), quote=True)

class Shape:
    def __init__(self, id, x, y, w, h): self.id, self.x, self.y, self.w, self.h = id, x, y, w, h
    @property
    def cx(self): return self.x + self.w / 2
    @property
    def cy(self): return self.y + self.h / 2
    def side_point(self, side, t=0.5):
        if side == "top": return (self.x + self.w * t, self.y)
        if side == "bottom": return (self.x + self.w * t, self.y + self.h)
        if side == "left": return (self.x, self.y + self.h * t)
        return (self.x + self.w, self.y + self.h * t)

class Diagram:
    def __init__(self, w, h, title=None):
        self.w, self.h, self.items, self.shapes, self.n = w, h, [], {}, 0
    def _id(self, id=None):
        self.n += 1
        return id or f"c{self.n}"
    # ---------- фигуры ----------
    def box(self, id, x, y, w, h, text, fill="#ffffff", stroke="#333333", rounded=True, size=13, bold=False,
            stereo=None, dashed=False, font_color="#111111", align="center", valign="middle", sw=1.4):
        s = Shape(id, x, y, w, h); self.shapes[id] = s
        self.items.append(("box", s, dict(text=text, fill=fill, stroke=stroke, rounded=rounded, size=size, bold=bold,
                                          stereo=stereo, dashed=dashed, fc=font_color, align=align, valign=valign, sw=sw)))
        return s
    def db(self, id, x, y, w, h, text, fill="#eaf2fb", stroke="#335c85", size=12):
        s = Shape(id, x, y, w, h); self.shapes[id] = s
        self.items.append(("db", s, dict(text=text, fill=fill, stroke=stroke, size=size))); return s
    def ellipse(self, id, x, y, w, h, text, fill="#fff8e6", stroke="#9a7b2f", size=12):
        s = Shape(id, x, y, w, h); self.shapes[id] = s
        self.items.append(("ellipse", s, dict(text=text, fill=fill, stroke=stroke, size=size))); return s
    def actor(self, id, x, y, label, size=12):
        s = Shape(id, x, y, 36, 64); self.shapes[id] = s
        self.items.append(("actor", s, dict(text=label, size=size))); return s
    def container(self, x, y, w, h, label, stroke="#6b7c8d", fill="none", dashed=True, size=12, id=None):
        s = Shape(self._id(id), x, y, w, h)
        self.items.insert(0, ("container", s, dict(text=label, stroke=stroke, fill=fill, dashed=dashed, size=size))); return s
    def text(self, x, y, text, size=12, bold=False, anchor="start", color="#111111", w=None, italic=False):
        s = Shape(self._id(), x, y, w or 10, size + 4)
        self.items.append(("text", s, dict(text=text, size=size, bold=bold, anchor=anchor, color=color, italic=italic))); return s
    def entity(self, id, x, y, w, title, rows, fill="#eef5ee", stroke="#3f7a4a", row_h=20):
        h = 26 + row_h * len(rows)
        s = Shape(id, x, y, w, h); self.shapes[id] = s
        self.items.append(("entity", s, dict(title=title, rows=rows, fill=fill, stroke=stroke, rh=row_h))); return s
    def line(self, pts, dashed=False, color="#333333", sw=1.3):
        self.items.append(("line", None, dict(pts=pts, dashed=dashed, color=color, sw=sw)))
    def rect(self, x, y, w, h, fill="#ffffff", stroke="#333333", dashed=False):
        self.items.append(("rect", Shape(self._id(), x, y, w, h), dict(fill=fill, stroke=stroke, dashed=dashed)))
    # ---------- связи ----------
    def edge(self, a, b, label="", fs="right", ts="left", ft=0.5, tt=0.5, via=None, dashed=False, arrow="open",
             start=None, color="#333333", label_pos=0.5, label_dx=0, label_dy=-6, size=11, orth=True, pts=None):
        A, B = self.shapes.get(a), self.shapes.get(b)
        p1 = pts[0] if pts else A.side_point(fs, ft)
        p2 = pts[-1] if pts else B.side_point(ts, tt)
        mid = list(via or [])
        if pts: mid = list(pts[1:-1])
        elif orth and not via:
            if fs in ("right", "left") and ts in ("right", "left") and abs(p1[1] - p2[1]) > 1:
                mx = (p1[0] + p2[0]) / 2; mid = [(mx, p1[1]), (mx, p2[1])]
            elif fs in ("top", "bottom") and ts in ("top", "bottom") and abs(p1[0] - p2[0]) > 1:
                my = (p1[1] + p2[1]) / 2; mid = [(p1[0], my), (p2[0], my)]
            elif fs in ("top", "bottom") and ts in ("left", "right"): mid = [(p1[0], p2[1])]
            elif fs in ("left", "right") and ts in ("top", "bottom"): mid = [(p2[0], p1[1])]
        self.items.append(("edge", None, dict(a=a, b=b, p=[p1] + mid + [p2], label=label, dashed=dashed, arrow=arrow,
                                              start=start, color=color, lp=label_pos, ldx=label_dx, ldy=label_dy, size=size,
                                              fs=fs, ts=ts, ft=ft, tt=tt, has_pts=bool(pts))))

    # ---------- SVG ----------
    def _tspans(self, text, x, y, size, bold=False, anchor="middle", color="#111111", italic=False):
        lines = str(text).split("\n"); out = []
        y0 = y - (len(lines) - 1) * size * 0.6
        for i, ln in enumerate(lines):
            b = bold
            if ln.startswith("**") and ln.endswith("**"): ln, b = ln[2:-2], True
            it = italic
            if ln.startswith("«") : it = True
            out.append(f'<text x="{x:.1f}" y="{y0 + i * size * 1.2:.1f}" font-family="{FONT}" font-size="{size}" '
                       f'text-anchor="{anchor}" dominant-baseline="middle" xml:space="preserve" fill="{color}"'
                       f'{" font-weight=\"bold\"" if b else ""}{" font-style=\"italic\"" if it else ""}>{esc(ln)}</text>')
        return "".join(out)
    def svg(self):
        o = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{self.w}" height="{self.h}" viewBox="0 0 {self.w} {self.h}">',
             '<defs><marker id="open" viewBox="0 0 12 12" refX="11" refY="6" markerWidth="11" markerHeight="11" orient="auto-start-reverse">'
             '<path d="M1,1 L11,6 L1,11" fill="none" stroke="context-stroke" stroke-width="1.5"/></marker>'
             '<marker id="block" viewBox="0 0 12 12" refX="11" refY="6" markerWidth="10" markerHeight="10" orient="auto-start-reverse">'
             '<path d="M1,1 L11,6 L1,11 z" fill="context-stroke"/></marker>'
             '<marker id="tri" viewBox="0 0 14 14" refX="13" refY="7" markerWidth="13" markerHeight="13" orient="auto-start-reverse">'
             '<path d="M1,1 L13,7 L1,13 z" fill="#fff" stroke="context-stroke" stroke-width="1.3"/></marker>'
             '<marker id="many" viewBox="0 0 16 16" refX="15" refY="8" markerWidth="15" markerHeight="15" orient="auto-start-reverse">'
             '<path d="M15,1 L1,8 L15,15 M1,1 L1,15" fill="none" stroke="context-stroke" stroke-width="1.3"/></marker>'
             '<marker id="one" viewBox="0 0 16 16" refX="15" refY="8" markerWidth="15" markerHeight="15" orient="auto-start-reverse">'
             '<path d="M10,1 L10,15 M5,1 L5,15" fill="none" stroke="context-stroke" stroke-width="1.3"/></marker>'
             '</defs><rect width="100%" height="100%" fill="#ffffff"/>']
        for kind, s, a in self.items:
            if kind == "container":
                o.append(f'<rect x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" rx="8" fill="{a["fill"]}" stroke="{a["stroke"]}" '
                         f'stroke-width="1.3" {"stroke-dasharray=\"7 5\"" if a["dashed"] else ""}/>')
                o.append(self._tspans(a["text"], s.x + 10, s.y + 14, a["size"], bold=True, anchor="start", color=a["stroke"]))
            elif kind == "rect":
                o.append(f'<rect x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" fill="{a["fill"]}" stroke="{a["stroke"]}" {"stroke-dasharray=\"5 4\"" if a["dashed"] else ""}/>')
            elif kind == "box":
                rx = 8 if a["rounded"] else 0
                o.append(f'<rect x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" rx="{rx}" fill="{a["fill"]}" stroke="{a["stroke"]}" '
                         f'stroke-width="{a["sw"]}" {"stroke-dasharray=\"6 4\"" if a["dashed"] else ""}/>')
                txt = (("«" + a["stereo"] + "»\n") if a["stereo"] else "") + a["text"]
                if a["align"] == "left":
                    n = len(str(txt).split("\n"))
                    o.append(self._tspans(txt, s.x + 10, s.y + 12 + (n - 1) * a["size"] * 0.6, a["size"], a["bold"], "start", a["fc"]))
                else:
                    o.append(self._tspans(txt, s.cx, s.cy, a["size"], a["bold"], "middle", a["fc"]))
            elif kind == "db":
                e = 10
                o.append(f'<path d="M{s.x},{s.y+e} L{s.x},{s.y+s.h-e} A{s.w/2},{e} 0 0 0 {s.x+s.w},{s.y+s.h-e} L{s.x+s.w},{s.y+e} '
                         f'A{s.w/2},{e} 0 0 0 {s.x},{s.y+e} Z" fill="{a["fill"]}" stroke="{a["stroke"]}" stroke-width="1.4"/>')
                o.append(f'<ellipse cx="{s.cx}" cy="{s.y+e}" rx="{s.w/2}" ry="{e}" fill="{a["fill"]}" stroke="{a["stroke"]}" stroke-width="1.4"/>')
                o.append(self._tspans(a["text"], s.cx, s.cy + 6, a["size"]))
            elif kind == "ellipse":
                o.append(f'<ellipse cx="{s.cx}" cy="{s.cy}" rx="{s.w/2}" ry="{s.h/2}" fill="{a["fill"]}" stroke="{a["stroke"]}" stroke-width="1.3"/>')
                o.append(self._tspans(a["text"], s.cx, s.cy, a["size"]))
            elif kind == "actor":
                cx = s.cx
                o.append(f'<circle cx="{cx}" cy="{s.y+8}" r="8" fill="#fff" stroke="#333" stroke-width="1.5"/>'
                         f'<path d="M{cx},{s.y+16} L{cx},{s.y+40} M{cx-14},{s.y+24} L{cx+14},{s.y+24} M{cx},{s.y+40} L{cx-12},{s.y+58} '
                         f'M{cx},{s.y+40} L{cx+12},{s.y+58}" stroke="#333" stroke-width="1.5" fill="none"/>')
                o.append(self._tspans(a["text"], cx, s.y + 76, a["size"]))
            elif kind == "text":
                o.append(self._tspans(a["text"], s.x, s.y, a["size"], a["bold"], a["anchor"], a["color"], a["italic"]))
            elif kind == "entity":
                o.append(f'<rect x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" fill="#fff" stroke="{a["stroke"]}" stroke-width="1.4"/>')
                o.append(f'<rect x="{s.x}" y="{s.y}" width="{s.w}" height="26" fill="{a["fill"]}" stroke="{a["stroke"]}" stroke-width="1.4"/>')
                o.append(self._tspans(a["title"], s.cx, s.y + 13, 12.5, True))
                for i, (nm, tp, key) in enumerate(a["rows"]):
                    yy = s.y + 26 + i * a["rh"] + a["rh"] / 2
                    o.append(self._tspans(key, s.x + 8, yy, 10.5, True, "start", "#7a5b00"))
                    o.append(self._tspans(nm, s.x + 34, yy, 11.5, key == "PK", "start"))
                    o.append(self._tspans(tp, s.x + s.w - 8, yy, 10.5, False, "end", "#555555"))
            elif kind == "line":
                pts = " ".join(f"{x:.1f},{y:.1f}" for x, y in a["pts"])
                o.append(f'<polyline points="{pts}" fill="none" stroke="{a["color"]}" stroke-width="{a["sw"]}" {"stroke-dasharray=\"6 4\"" if a["dashed"] else ""}/>')
            elif kind == "edge":
                pts = " ".join(f"{x:.1f},{y:.1f}" for x, y in a["p"])
                me = f'marker-end="url(#{a["arrow"]})"' if a["arrow"] else ""
                ms = f'marker-start="url(#{a["start"]})"' if a["start"] else ""
                o.append(f'<polyline points="{pts}" fill="none" stroke="{a["color"]}" stroke-width="1.3" '
                         f'{"stroke-dasharray=\"6 4\"" if a["dashed"] else ""} {me} {ms}/>')
                if a["label"]:
                    lx, ly = self._label_point(a["p"], a["lp"])
                    lines = str(a["label"]).split("\n")
                    wmax = max(len(l) for l in lines) * a["size"] * 0.55 + 6
                    hh = len(lines) * a["size"] * 1.2 + 2
                    cx, cy = lx + a["ldx"], ly + a["ldy"]
                    o.append(f'<rect x="{cx-wmax/2:.1f}" y="{cy-hh/2:.1f}" width="{wmax:.1f}" height="{hh:.1f}" fill="#ffffff" fill-opacity="0.92"/>')
                    o.append(self._tspans(a["label"], cx, cy, a["size"], color="#222222"))
        o.append("</svg>")
        return "\n".join(o)
    @staticmethod
    def _label_point(p, t):
        segs = [(p[i], p[i + 1]) for i in range(len(p) - 1)]
        L = sum(math.dist(a, b) for a, b in segs); target = L * t; acc = 0
        for a, b in segs:
            d = math.dist(a, b)
            if acc + d >= target and d > 0:
                k = (target - acc) / d; return (a[0] + (b[0] - a[0]) * k, a[1] + (b[1] - a[1]) * k)
            acc += d
        return p[-1]

    # ---------- draw.io ----------
    def drawio(self, name="Диаграмма"):
        cells = ['<mxCell id="0"/>', '<mxCell id="1" parent="0"/>']; k = 0
        def nid():
            nonlocal k; k += 1; return f"x{k}"
        def val(t): return esc(str(t).replace("**", "")).replace("\n", "&#xa;")
        for kind, s, a in self.items:
            if kind == "container":
                st = f"rounded=1;arcSize=3;whiteSpace=wrap;html=0;fillColor=none;strokeColor={a['stroke']};dashed={1 if a['dashed'] else 0};verticalAlign=top;align=left;spacingLeft=8;fontStyle=1;fontColor={a['stroke']};fontSize={a['size']};fontFamily={FONT};"
                cells.append(f'<mxCell id="{nid()}" value="{val(a["text"])}" style="{st}" vertex="1" parent="1"><mxGeometry x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" as="geometry"/></mxCell>')
            elif kind == "rect":
                st = f"rounded=0;fillColor={a['fill']};strokeColor={a['stroke']};dashed={1 if a['dashed'] else 0};"
                cells.append(f'<mxCell id="{nid()}" value="" style="{st}" vertex="1" parent="1"><mxGeometry x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" as="geometry"/></mxCell>')
            elif kind == "box":
                txt = (("«" + a["stereo"] + "»\n") if a["stereo"] else "") + a["text"]
                st = (f"rounded={1 if a['rounded'] else 0};arcSize=10;whiteSpace=wrap;html=0;fillColor={a['fill']};strokeColor={a['stroke']};"
                      f"dashed={1 if a['dashed'] else 0};fontSize={a['size']};fontFamily={FONT};fontColor={a['fc']};fontStyle={1 if a['bold'] else 0};"
                      f"align={a['align']};verticalAlign={'top' if a['align']=='left' else 'middle'};spacingLeft=6;")
                cells.append(f'<mxCell id="{s.id}" value="{val(txt)}" style="{st}" vertex="1" parent="1"><mxGeometry x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" as="geometry"/></mxCell>')
            elif kind == "db":
                st = f"shape=cylinder3;whiteSpace=wrap;html=0;boundedLbl=1;size=10;fillColor={a['fill']};strokeColor={a['stroke']};fontSize={a['size']};fontFamily={FONT};"
                cells.append(f'<mxCell id="{s.id}" value="{val(a["text"])}" style="{st}" vertex="1" parent="1"><mxGeometry x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" as="geometry"/></mxCell>')
            elif kind == "ellipse":
                st = f"ellipse;whiteSpace=wrap;html=0;fillColor={a['fill']};strokeColor={a['stroke']};fontSize={a['size']};fontFamily={FONT};"
                cells.append(f'<mxCell id="{s.id}" value="{val(a["text"])}" style="{st}" vertex="1" parent="1"><mxGeometry x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" as="geometry"/></mxCell>')
            elif kind == "actor":
                st = f"shape=umlActor;verticalLabelPosition=bottom;verticalAlign=top;html=0;fontSize={a['size']};fontFamily={FONT};"
                cells.append(f'<mxCell id="{s.id}" value="{val(a["text"])}" style="{st}" vertex="1" parent="1"><mxGeometry x="{s.x}" y="{s.y}" width="{s.w}" height="60" as="geometry"/></mxCell>')
            elif kind == "text":
                al = {"start": "left", "middle": "center", "end": "right"}[a["anchor"]]
                w = max(40, len(max(str(a["text"]).split("\n"), key=len)) * a["size"] * 0.6)
                x = s.x if al == "left" else (s.x - w / 2 if al == "center" else s.x - w)
                nl = len(str(a["text"]).split("\n"))
                st = f"text;html=0;align={al};verticalAlign=middle;fontSize={a['size']};fontFamily={FONT};fontStyle={(1 if a['bold'] else 0) + (2 if a['italic'] else 0)};fontColor={a['color']};"
                cells.append(f'<mxCell id="{nid()}" value="{val(a["text"])}" style="{st}" vertex="1" parent="1"><mxGeometry x="{x:.0f}" y="{s.y - a["size"]*0.6*nl:.0f}" width="{w:.0f}" height="{a["size"]*1.3*nl:.0f}" as="geometry"/></mxCell>')
            elif kind == "entity":
                pid = s.id
                st = f"swimlane;fontStyle=1;childLayout=stackLayout;horizontal=1;startSize=26;fillColor={a['fill']};strokeColor={a['stroke']};horizontalStack=0;resizeParent=1;collapsible=0;fontFamily={FONT};fontSize=12;"
                cells.append(f'<mxCell id="{pid}" value="{val(a["title"])}" style="{st}" vertex="1" parent="1"><mxGeometry x="{s.x}" y="{s.y}" width="{s.w}" height="{s.h}" as="geometry"/></mxCell>')
                for i, (nm, tp, key) in enumerate(a["rows"]):
                    label = f"{key + ' ' if key else ''}{nm} : {tp}"
                    st2 = f"text;strokeColor=none;fillColor=none;align=left;verticalAlign=middle;spacingLeft=6;fontFamily={FONT};fontSize=11;fontStyle={1 if key=='PK' else 0};"
                    cells.append(f'<mxCell id="{nid()}" value="{val(label)}" style="{st2}" vertex="1" parent="{pid}"><mxGeometry y="{26 + i * a["rh"]}" width="{s.w}" height="{a["rh"]}" as="geometry"/></mxCell>')
            elif kind in ("line", "edge"):
                p = a["pts"] if kind == "line" else a["p"]
                arrow = {"open": "open", "block": "block", "tri": "block;endFill=0", "many": "ERmany", "one": "ERmandOne", None: "none"}
                if kind == "line":
                    st = f"endArrow=none;html=0;strokeColor={a['color']};dashed={1 if a['dashed'] else 0};"
                    src = tgt = ""
                else:
                    st = (f"edgeStyle=none;html=0;endArrow={arrow[a['arrow']]};startArrow={arrow[a['start']]};strokeColor={a['color']};"
                          f"dashed={1 if a['dashed'] else 0};fontSize={a['size']};fontFamily={FONT};labelBackgroundColor=#ffffff;")
                    src = tgt = ""
                    if not a["has_pts"] and a["a"] in self.shapes and a["b"] in self.shapes:
                        ex = {"left": (0, a["ft"]), "right": (1, a["ft"]), "top": (a["ft"], 0), "bottom": (a["ft"], 1)}[a["fs"]]
                        en = {"left": (0, a["tt"]), "right": (1, a["tt"]), "top": (a["tt"], 0), "bottom": (a["tt"], 1)}[a["ts"]]
                        st += f"exitX={ex[0]};exitY={ex[1]};exitDx=0;exitDy=0;entryX={en[0]};entryY={en[1]};entryDx=0;entryDy=0;"
                        src, tgt = f' source="{a["a"]}"', f' target="{a["b"]}"'
                lab = val(a.get("label", "")) if kind == "edge" else ""
                way = "".join(f'<mxPoint x="{x:.1f}" y="{y:.1f}"/>' for x, y in p[1:-1])
                cells.append(f'<mxCell id="{nid()}" value="{lab}" style="{st}" edge="1" parent="1"{src}{tgt}><mxGeometry relative="1" as="geometry">'
                             f'<mxPoint x="{p[0][0]:.1f}" y="{p[0][1]:.1f}" as="sourcePoint"/><mxPoint x="{p[-1][0]:.1f}" y="{p[-1][1]:.1f}" as="targetPoint"/>'
                             f'{"<Array as=\"points\">" + way + "</Array>" if way else ""}</mxGeometry></mxCell>')
        return (f'<mxfile host="rentestate-diagrams"><diagram name="{esc(name)}" id="d1"><mxGraphModel dx="{self.w}" dy="{self.h}" grid="1" gridSize="10" '
                f'page="1" pageWidth="{self.w}" pageHeight="{self.h}" background="#ffffff"><root>{"".join(cells)}</root></mxGraphModel></diagram></mxfile>')

def save(d, name, title, outdir="out"):
    import os; os.makedirs(outdir, exist_ok=True)
    open(f"{outdir}/{name}.svg", "w").write(d.svg())
    open(f"{outdir}/{name}.drawio", "w").write(d.drawio(title))
