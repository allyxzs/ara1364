#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#d08a4e"; ACCENT2 = "#f0b429"; BG = (22, 15, 8)
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        k = y / H
        d.line([(0, y), (W, y)], fill=tuple(int(BG[i] + (26 - BG[i]) * k) for i in range(3)))
    d.ellipse([-190, -230, 430, 330], fill=hx(ACCENT) + (52,))
    d.ellipse([810, 420, 1370, 910], fill=hx(ACCENT2) + (42,))
    d.rounded_rectangle([48, 34, 620, 92], 28, fill=(255,255,255,18), outline=(255,255,255,48))
    d.text((72, 49), "ARA 1364 · Regional Cuisine Atelier", font=font(25, True), fill=(242,246,255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x+60, 92], 28, fill=hx(ACCENT) if i == 0 else (255,255,255,22))
        d.text((x+16, 50), lab, font=font(20, True), fill=(18,12,2) if i == 0 else (225,235,250))
    d.text((52, 116), "Kitchen bench · project plan", font=font(31, True), fill=(244,248,255))
    d.rounded_rectangle([48, 176, 716, 696], 32, fill=(255,255,255,15), outline=(255,255,255,52), width=2)
    # old kitchen bench: shelf, copper pots, recipe cards
    d.rounded_rectangle([96, 560, 668, 596], 10, fill=(120, 74, 38, 255))
    for i, (x, r) in enumerate([(190, 74), (382, 92), (574, 68)]):
        bob = int(4 * math.sin(t * 6 + i * 2))
        d.ellipse([x-r, 560-2*r+bob, x+r, 560+bob], fill=hx(ACCENT), outline=(255,226,184), width=4)
        d.rectangle([x-r, 470-r+bob, x+r, 486-r+bob], fill=hx(ACCENT2))
        for k in range(3):
            sx = x - 34 + k * 34
            d.arc([sx-14, 330-r+bob, sx+14, 420-r+bob], 300, 140, fill=(255,240,220,200), width=5)
    for i, lab in enumerate(["Pão de queijo", "Frango c/ quiabo", "Feijão tropeiro"]):
        x = 110 + i * 196
        d.rounded_rectangle([x, 216, x+176, 300], 14, fill=(255,246,230,235))
        d.ellipse([x+74, 204, x+102, 232], fill=hx(ACCENT))
        d.text((x+14, 244), lab, font=font(17, True), fill=(70,42,16))
        d.text((x+14, 270), ["R$ 57.60", "R$ 187.20", "R$ 134.40"][i], font=font(19, True), fill=(150,84,30))
    d.text((110, 626), "BENCH · SHOPPING · SCHEDULE", font=font(20, True), fill=(255,232,200))

    cards = [('ESTIMATED COST', 'R$ 379.20'), ('OF BUDGET', '42%'), ('SERVINGS', '24')]
    for i, (lab, val) in enumerate(cards):
        y = 176 + i * 138
        d.rounded_rectangle([742, y, 1152, y+118], 28, fill=(255,255,255,18), outline=(255,255,255,48))
        d.text((772, y+18), lab, font=font(18, True), fill=hx(ACCENT))
        d.text((772, y+50), val, font=font(37, True), fill=(255,255,255))
        bw = int(320 * (0.35 + 0.6 * ((i + 1) / len(cards))) * (0.82 + 0.18 * t))
        d.rounded_rectangle([772, y+98, 772+bw, y+108], 5, fill=hx(ACCENT2))
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__":
    main()
