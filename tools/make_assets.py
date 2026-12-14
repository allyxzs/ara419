#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) da adega do ARA 419.

Cena desenhada com PIL: parede de tijolos, nichos em arco com garrafas
deitadas e etiquetas de safra, lampião de luz quente, termômetro de
poeira e quadro de giz com os valores-âncora do exemplo embutido.
"""
import math
import os
import random

from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def font(path, size):
    return ImageFont.truetype(path, size)


def parede(d):
    d.rectangle([0, 0, W, H], fill=(43, 29, 22))
    rng = random.Random(419)
    for linha in range(13):
        y = linha * 38
        desloc = -45 if linha % 2 else 0
        for x in range(desloc, W, 90):
            tom = rng.choice([(93, 52, 35), (107, 61, 39), (83, 48, 31), (99, 56, 36)])
            d.rounded_rectangle([x + 2, y + 2, x + 88, y + 36], 3, fill=tom, outline=(28, 16, 10), width=2)
    # Viga de madeira no topo.
    d.rectangle([0, 0, W, 24], fill=(61, 37, 19))
    d.rectangle([0, 24, W, 29], fill=(32, 18, 6))
    for x in range(0, W, 130):
        d.line([x, 0, x, 24], fill=(45, 26, 12), width=3)


def brilho(img, cx, cy, raio, intensidade):
    glow = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    gd = ImageDraw.Draw(glow)
    for r in range(raio, 0, -14):
        alfa = int(intensidade * (1 - r / raio) ** 2)
        gd.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(255, 176, 72, alfa))
    img.alpha_composite(glow)


def lampiao(d, cx, cy, chama=1.0):
    d.line([cx, 24, cx, cy - 46], fill=(18, 12, 8), width=3)
    d.rounded_rectangle([cx - 27, cy - 46, cx + 27, cy + 34], 15,
                        fill=(255, 201, 94), outline=(28, 17, 8), width=4)
    fh = int(30 * chama)
    d.ellipse([cx - 8, cy + 18 - fh, cx + 8, cy + 20], fill=(255, 251, 232))
    d.ellipse([cx - 4, cy + 8 - fh // 2, cx + 4, cy + 18], fill=(255, 180, 40))
    d.rounded_rectangle([cx - 33, cy + 34, cx + 33, cy + 46], 4, fill=(28, 17, 8))


def termometro(d, x, y, fracao):
    d.rounded_rectangle([x, y, x + 86, y + 210], 9, fill=(232, 217, 184),
                        outline=(58, 36, 18), width=4)
    d.text((x + 43, y + 12), "POEIRA", font=font(SERIF_B, 11), fill=(67, 42, 20), anchor="ma")
    tubo = [x + 34, y + 36, x + 52, y + 148]
    d.rounded_rectangle(tubo, 9, fill=(251, 244, 223), outline=(122, 90, 51), width=2)
    altura = int((tubo[3] - tubo[1] - 4) * fracao)
    if altura > 0:
        d.rounded_rectangle([tubo[0] + 2, tubo[3] - 2 - altura, tubo[2] - 2, tubo[3] - 2], 7,
                            fill=(168, 42, 26))
    for i in range(5):
        ty = tubo[3] - 4 - i * 26
        d.line([tubo[2] + 3, ty, tubo[2] + 11, ty], fill=(122, 90, 51), width=2)
    d.ellipse([x + 24, y + 142, x + 62, y + 180], fill=(165, 42, 24), outline=(122, 90, 51), width=2)
    d.text((x + 43, y + 182), "75/100", font=font(MONO_B, 13), fill=(67, 42, 20), anchor="ma")


def garrafa(d, x, y, largura, cor, cor_clara, safra, tipo, poeira):
    # Rolha, gargalo e corpo deitado.
    d.rounded_rectangle([x, y + 13, x + 12, y + 31], 3, fill=(201, 161, 95), outline=(122, 90, 44), width=1)
    d.polygon([(x + 12, y + 16), (x + 42, y + 7), (x + 42, y + 37), (x + 12, y + 28)], fill=cor)
    d.rounded_rectangle([x + 40, y, x + largura, y + 44], 11, fill=cor)
    d.rounded_rectangle([x + 40, y, x + largura, y + 14], 7, fill=cor_clara)
    if poeira > 0:
        camada = Image.new("RGBA", (largura - 40, 26), (0, 0, 0, 0))
        cd = ImageDraw.Draw(camada)
        alfa = int(215 * poeira)
        cd.ellipse([2, -12, (largura - 40) * 0.62, 16], fill=(232, 220, 196, alfa))
        cd.ellipse([(largura - 40) * 0.45, -14, largura - 48, 13], fill=(232, 220, 196, int(alfa * 0.8)))
    etiqueta = [x + 52, y + 7, x + largura - 6, y + 37]
    d.rounded_rectangle(etiqueta, 2, fill=(247, 239, 219), outline=(179, 148, 92), width=1)
    d.text((etiqueta[0] + 6, etiqueta[1] + 2), safra, font=font(MONO_B, 10), fill=(74, 47, 20))
    d.text((etiqueta[0] + 6, etiqueta[1] + 16), tipo, font=font(SERIF_I, 10), fill=(107, 74, 47))
    return camada if poeira > 0 else None


def nicho(img, d, x, y, w, h, projeto, total, cor, cor_clara, safra, tipo, poeira, duplicada=False):
    d.rounded_rectangle([x, y, x + w, y + h], 60, fill=(29, 17, 9), outline=(107, 61, 39), width=6)
    d.rectangle([x, y + h - 26, x + w, y + h], fill=(29, 17, 9))
    d.line([x - 2, y + h - 2, x + w + 2, y + h - 2], fill=(87, 53, 27), width=7)
    camada = garrafa(d, x + 14, y + h - 66, w - 28, cor, cor_clara, safra, tipo, poeira)
    if camada is not None:
        img.alpha_composite(camada, (x + 54, y + h - 68))
        # Redesenha a etiqueta sobre a poeira, como na parede real.
        d2 = ImageDraw.Draw(img)
        etiqueta = [x + 66, y + h - 59, x + w - 20, y + h - 29]
        d2.rounded_rectangle(etiqueta, 2, fill=(247, 239, 219), outline=(179, 148, 92), width=1)
        d2.text((etiqueta[0] + 6, etiqueta[1] + 2), safra, font=font(MONO_B, 10), fill=(74, 47, 20))
        d2.text((etiqueta[0] + 6, etiqueta[1] + 16), tipo, font=font(SERIF_I, 10), fill=(107, 74, 47))
    if duplicada:
        d.rounded_rectangle([x + w - 86, y + 16, x + w - 14, y + 34], 3,
                            outline=(217, 106, 74), width=2, fill=(60, 16, 8))
        d.text((x + w - 50, y + 19), "DUPLICADA", font=font(MONO_B, 9), fill=(255, 181, 157), anchor="ma")
    # Tabuleta do projeto pendurada sob o nicho.
    d.rounded_rectangle([x + 8, y + h + 6, x + w - 8, y + h + 32], 4,
                        fill=(95, 63, 26), outline=(46, 26, 12), width=2)
    d.text((x + w // 2, y + h + 11), projeto + "  ·  " + total,
           font=font(SERIF_B, 12), fill=(255, 233, 189), anchor="ma")


def cena(fracao_poeira=0.75, chama=1.0, brilho_int=120, poeira_ar=0, quadro_linhas=5):
    img = Image.new("RGBA", (W, H), (43, 29, 22, 255))
    d = ImageDraw.Draw(img)
    parede(d)
    brilho(img, 648, 96, 230, brilho_int)
    d = ImageDraw.Draw(img)

    # Placa de madeira com o nome.
    d.rounded_rectangle([30, 44, 432, 128], 6, fill=(94, 58, 28), outline=(46, 26, 12), width=3)
    d.line([34, 70, 428, 70], fill=(70, 42, 18), width=2)
    d.line([34, 102, 428, 102], fill=(70, 42, 18), width=2)
    d.text((48, 54), "ARA 419 · Adega", font=font(SERIF_B, 30), fill=(255, 233, 189))
    d.text((48, 94), "O que envelhece na adega, pesado sem abrir a garrafa",
           font=font(SERIF_I, 13), fill=(243, 217, 164))

    lampiao(d, 648, 96, chama)
    termometro(d, 712, 44, fracao_poeira)

    # Quadro de giz com os totais do exemplo.
    d.rounded_rectangle([30, 142, 500, 252], 4, fill=(34, 46, 39), outline=(74, 47, 23), width=8)
    linhas = [
        ("Garrafas na adega", "16 arquivos · 1.100,0 MiB"),
        ("Velhas (> 180 dias)", "10 itens · 822,0 MiB"),
        ("Gigantes (≥ 50 MiB)", "9 itens · 1.010,0 MiB"),
        ("Duplicadas por hash", "2 grupos · 200,0 MiB"),
        ("Safra mais velha", "720d · 300 MiB"),
    ]
    d.text((48, 152), "Livro da adega, a giz", font=font(SERIF, 16), fill=(233, 240, 226))
    for i, (rotulo, valor) in enumerate(linhas[:quadro_linhas]):
        y = 180 + i * 15
        d.text((48, y), rotulo, font=font(SERIF, 12), fill=(220, 232, 212))
        d.text((486, y), valor, font=font(MONO, 12), fill=(245, 233, 184), anchor="ra")

    d.text((528, 168), "somente leitura", font=font(SERIF_I, 15), fill=(243, 217, 164))
    d.text((528, 192), "nunca apaga", font=font(SERIF_I, 15), fill=(243, 217, 164))
    d.text((528, 222), "127.0.0.1:4190", font=font(MONO, 13), fill=(217, 184, 120))

    nichos = [
        ("dados-etl", "347,0 MiB", (184, 162, 78), (204, 184, 102), "720d · 300 MiB", "ambiente virtual", 0.92, False),
        ("app-movel", "310,0 MiB", (169, 106, 36), (196, 132, 58), "620d · 150 MiB", "artefato de build", 0.86, True),
        ("api-pagamentos", "280,0 MiB", (126, 44, 51), (154, 66, 72), "500d · 20 MiB", "vendor", 0.69, False),
        ("loja-web", "163,0 MiB", (46, 93, 58), (61, 107, 69), "95d · 100 MiB", "cache", 0.13, False),
    ]
    for i, n in enumerate(nichos):
        nicho(img, ImageDraw.Draw(img), 26 + i * 198, 272, 182, 140, *n)

    if poeira_ar:
        rng = random.Random(419 + poeira_ar)
        camada = Image.new("RGBA", (W, H), (0, 0, 0, 0))
        cd = ImageDraw.Draw(camada)
        for _ in range(70):
            x = rng.randrange(W)
            y = (rng.randrange(H) + poeira_ar * 7) % H
            r = rng.choice([1, 1, 2])
            cd.ellipse([x, y, x + r, y + r], fill=(255, 226, 170, rng.randrange(40, 130)))
        img.alpha_composite(camada)
    return img.convert("RGB")


def main():
    assets = os.path.join(ROOT, "assets")
    os.makedirs(assets, exist_ok=True)
    cena().save(os.path.join(assets, "print.png"))

    quadros = []
    total = 30
    for i in range(total):
        t = i / (total - 1)
        # Mercúrio sobe até 75%, chama tremula, giz escreve linha a linha.
        fracao = 0.75 * min(1.0, t * 1.6)
        chama = 1.0 + 0.16 * math.sin(i * 1.7) + 0.07 * math.sin(i * 4.3)
        brilho_int = int(118 + 26 * math.sin(i * 1.7))
        linhas = max(1, min(5, int(t * 7)))
        quadros.append(cena(fracao, chama, brilho_int, poeira_ar=i + 1, quadro_linhas=linhas))
    quadros[0].save(
        os.path.join(assets, "demo.gif"),
        save_all=True,
        append_images=quadros[1:],
        duration=110,
        loop=0,
        optimize=True,
    )
    print("print.png e demo.gif gerados em", assets)


if __name__ == "__main__":
    main()
