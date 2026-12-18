#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, deterministic): dirt jump mounds."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
A = (251, 191, 36); BG = (23, 16, 6); CARD = (43, 29, 10); TXT = (255, 251, 235); MUT = (217, 188, 138)
TITLE = 'BMX and Dirt Jump Planner'; SUB = 'Know your margin before you drop in.'; N = "1752"
def font(s, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, s) if os.path.exists(p) else ImageFont.load_default()
def frame(t=1.0):
    W, H = 1200, 750; im = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(im, "RGBA")
    for i in range(28):
        d.ellipse([W-420+i*6, -260+i*4, W+80-i*2, 240-i*2], fill=A+(7,))
    d.rounded_rectangle([48, 44, W-48, H-44], 32, fill=CARD+(235,), outline=A+(120,), width=2)
    d.text((88, 80), f"ARA {N}", font=font(26, True), fill=A)
    d.text((88, 118), TITLE, font=font(44, True), fill=TXT)
    d.text((88, 182), SUB, font=font(25), fill=MUT)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = W-330+i*78; d.rounded_rectangle([x, 78, x+62, 118], 20, fill=A+(255,) if i == 0 else CARD+(255,))
        d.text((x+16, 87), lab, font=font(20, True), fill=(69, 26, 3) if i == 0 else TXT)
    for i in range(4):
        x=150+i*250
        d.pieslice([x,360,x+300,640], start=180, end=360, fill=A+(70+int(40*i*t),), outline=A+(255,), width=3)
    d.arc([330,300,860,560], start=180, end=345, fill=TXT+(255,), width=5)
    d.text((520,300), "7.63 m", font=font(56,True), fill=A)
    for i, (lab, val) in enumerate([('Flight distance', '7.63 m'), ('Margin', '+3.13 m'), ('Airtime', '1.16 s')]):
        x = 88+i*348; d.rounded_rectangle([x, 612, x+316, 690], 20, fill=BG, outline=A+(110,))
        d.text((x+22, 626), lab, font=font(19), fill=MUT); d.text((x+22, 650), val, font=font(32, True), fill=TXT)
    return im
if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(0.15+0.85*i/11) for i in range(12)] + [frame(1.0)]*4
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
