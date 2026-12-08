# Генерация иллюстраций-заглушек для демо-данных (плоские рисунки интерьеров и фасадов).
from PIL import Image, ImageDraw, ImageFilter
import random
W, H = 1200, 750
def grad(d, top, bot, y0=0, y1=H):
    for y in range(y0, y1):
        t = (y - y0) / max(1, y1 - y0)
        c = tuple(int(top[i] + (bot[i] - top[i]) * t) for i in range(3))
        d.line([(0, y), (W, y)], fill=c)
def facade(seed, wall, accent):
    random.seed(seed); im = Image.new("RGB", (W, H)); d = ImageDraw.Draw(im)
    grad(d, (126, 178, 221), (214, 233, 246))
    d.ellipse([950, 70, 1050, 170], fill=(255, 236, 170))
    for bx, bw, bh, col in [(60, 300, 520, (205, 210, 216)), (820, 330, 460, (190, 198, 206))]:
        d.rectangle([bx, H - bh, bx + bw, H], fill=col)
    x0, x1, top = 300, 900, 110
    d.rectangle([x0, top, x1, H], fill=wall)
    d.rectangle([x0 - 10, top - 18, x1 + 10, top], fill=accent)
    for r in range(9):
        for c in range(8):
            wx, wy = x0 + 28 + c * 72, top + 30 + r * 62
            lit = random.random() < 0.25
            d.rectangle([wx, wy, wx + 44, wy + 40], fill=(255, 226, 150) if lit else (92, 132, 168))
            d.rectangle([wx - 3, wy + 40, wx + 47, wy + 44], fill=accent)
    d.rectangle([0, H - 40, W, H], fill=(96, 104, 112))
    for tx in (120, 1000, 1120):
        d.rectangle([tx - 6, H - 120, tx + 6, H - 40], fill=(110, 80, 50)); d.ellipse([tx - 50, H - 220, tx + 50, H - 100], fill=(80, 150, 90))
    return im
def room(seed, wall, floor, sofa, kind):
    random.seed(seed); im = Image.new("RGB", (W, H)); d = ImageDraw.Draw(im)
    d.rectangle([0, 0, W, 520], fill=wall)
    grad(d, floor, tuple(max(0, v - 35) for v in floor), 520, H)
    for i in range(0, W, 90):
        d.line([(i, 520), (i - 160, H)], fill=tuple(max(0, v - 18) for v in floor), width=2)
    d.rectangle([700, 90, 1060, 420], fill=(236, 240, 242)); d.rectangle([716, 106, 1044, 404], fill=(170, 210, 236))
    d.line([(880, 106), (880, 404)], fill=(236, 240, 242), width=10); d.line([(716, 255), (1044, 255)], fill=(236, 240, 242), width=10)
    d.rectangle([680, 80, 700, 470], fill=tuple(min(255, v + 25) for v in sofa)); d.rectangle([1060, 80, 1080, 470], fill=tuple(min(255, v + 25) for v in sofa))
    if kind == "living":
        d.rounded_rectangle([90, 380, 560, 560], 30, fill=sofa); d.rounded_rectangle([110, 320, 540, 420], 30, fill=tuple(max(0, v - 20) for v in sofa))
        d.rounded_rectangle([150, 360, 260, 430], 16, fill=(240, 200, 120)); d.rounded_rectangle([390, 360, 500, 430], 16, fill=(230, 230, 230))
        d.rectangle([140, 120, 430, 280], fill=(250, 250, 250)); d.polygon([(160, 260), (260, 160), (330, 230), (370, 190), (410, 260)], fill=(110, 160, 140))
        d.ellipse([200, 600, 520, 680], fill=(200, 160, 110)); d.rectangle([600, 300, 606, 560], fill=(60, 60, 60)); d.polygon([(560, 300), (650, 300), (630, 240), (580, 240)], fill=(250, 230, 180))
    elif kind == "bed":
        d.rectangle([100, 300, 140, 600], fill=(120, 90, 70)); d.rounded_rectangle([140, 420, 620, 600], 20, fill=(245, 245, 245))
        d.rounded_rectangle([140, 470, 620, 600], 20, fill=sofa); d.rounded_rectangle([170, 380, 300, 450], 18, fill=(255, 255, 255)); d.rounded_rectangle([320, 380, 450, 450], 18, fill=(255, 255, 255))
        d.rectangle([640, 470, 700, 600], fill=(140, 105, 80)); d.ellipse([645, 400, 695, 470], fill=(250, 230, 170))
        d.rectangle([200, 140, 520, 300], fill=tuple(min(255, v + 15) for v in wall)); d.rectangle([215, 155, 505, 285], fill=(200, 170, 140))
    else:  # kitchen
        d.rectangle([60, 360, 640, 600], fill=(250, 250, 250)); d.rectangle([60, 340, 640, 365], fill=(70, 70, 75))
        for i in range(4):
            d.rectangle([75 + i * 142, 380, 205 + i * 142, 590], outline=(200, 200, 205), width=3); d.rectangle([130 + i * 142, 470, 150 + i * 142, 476], fill=(120, 120, 120))
        for i in range(4):
            d.rectangle([75 + i * 142, 110, 205 + i * 142, 260], fill=sofa, outline=tuple(max(0, v - 30) for v in sofa), width=3)
        d.rectangle([280, 300, 420, 340], fill=(40, 40, 40)); d.ellipse([110, 300, 170, 340], fill=(90, 160, 110))
    return im.filter(ImageFilter.SMOOTH)
def house(seed, wall, roof):
    random.seed(seed); im = Image.new("RGB", (W, H)); d = ImageDraw.Draw(im)
    grad(d, (140, 190, 230), (220, 236, 248), 0, 520); grad(d, (110, 170, 90), (80, 130, 70), 520, H)
    d.polygon([(0, 520), (300, 380), (700, 470), (1200, 360), (1200, 520)], fill=(120, 160, 120))
    d.rectangle([330, 320, 870, 600], fill=wall); d.polygon([(300, 330), (600, 140), (900, 330)], fill=roof)
    for wx in (380, 720):
        d.rectangle([wx, 380, wx + 100, 470], fill=(150, 200, 230)); d.rectangle([wx, 380, wx + 100, 470], outline=(255, 255, 255), width=8)
    d.rectangle([555, 430, 645, 600], fill=(130, 90, 60)); d.rectangle([680, 180, 720, 260], fill=(120, 70, 60))
    d.polygon([(500, 600), (700, 600), (760, H), (440, H)], fill=(200, 190, 170))
    for tx, s in ((140, 1.0), (1030, 1.2), (1130, 0.8)):
        d.rectangle([tx - 8, 600 - 140 * s, tx + 8, 600], fill=(100, 70, 45)); d.ellipse([tx - 70 * s, 600 - 260 * s, tx + 70 * s, 600 - 110 * s], fill=(60, 130, 70))
    return im
def office(seed, accent):
    random.seed(seed); im = Image.new("RGB", (W, H)); d = ImageDraw.Draw(im)
    grad(d, (150, 190, 220), (225, 235, 242), 0, H)
    d.rectangle([80, 80, 1120, 640], fill=(60, 70, 82))
    for c in range(6):
        d.rectangle([110 + c * 168, 110, 260 + c * 168, 360], fill=(140, 180, 205))
        d.rectangle([110 + c * 168, 390, 260 + c * 168, 610], fill=(160, 200, 220))
    d.rectangle([80, 360, 1120, 390], fill=accent); d.text((120, 366), "", fill=(255, 255, 255))
    d.rectangle([0, 640, W, H], fill=(150, 150, 155))
    return im
specs = [
    ("facade1", lambda: facade(1, (236, 226, 210), (170, 120, 90))),
    ("living1", lambda: room(2, (232, 226, 214), (196, 160, 120), (70, 110, 130), "living")),
    ("bed1", lambda: room(3, (214, 224, 230), (190, 150, 110), (120, 150, 170), "bed")),
    ("kitchen1", lambda: room(4, (240, 238, 232), (170, 140, 110), (120, 160, 150), "kitchen")),
    ("facade2", lambda: facade(5, (210, 220, 228), (60, 90, 120))),
    ("living2", lambda: room(6, (222, 232, 224), (150, 115, 85), (160, 110, 90), "living")),
    ("house1", lambda: house(7, (238, 225, 200), (150, 70, 60))),
    ("living3", lambda: room(8, (240, 232, 224), (205, 175, 140), (90, 90, 100), "living")),
    ("office1", lambda: office(9, (47, 184, 163))),
    ("bed2", lambda: room(10, (238, 228, 230), (180, 140, 100), (170, 120, 130), "bed")),
    ("facade3", lambda: facade(11, (190, 120, 100), (90, 60, 50))),
    ("kitchen2", lambda: room(12, (226, 232, 238), (160, 130, 100), (60, 80, 110), "kitchen")),
    ("house2", lambda: house(13, (210, 225, 235), (60, 80, 100))),
]
for name, f in specs:
    f().save(f"/tmp/seed/img/{name}.jpg", quality=86)
print("ok", len(specs))
