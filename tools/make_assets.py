#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): o interior do
cofre com prateleiras de caixas de arquivo da demo (10 ok, 1
corrompido, 1 ausente); o GIF acende a luz de status caixa a caixa."""
from PIL import Image, ImageDraw, ImageFont
import os

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460
# (nome, status) na ordem do manifesto demo
CAIXAS = [("clientes.sql", "ok"), ("pedidos.sql", "ok"),
          ("produtos.sql", "ok"), ("usuarios.sql", "ok"),
          ("estoque.sql", "ok"), ("notas_fiscais.sql", "ausente"),
          ("pagamentos.sql", "corrompido"), ("enderecos.sql", "ok"),
          ("categorias.sql", "ok"), ("cupons.sql", "ok"),
          ("auditoria.sql", "ok"), ("config.sql", "ok")]
CORES = {"ok": (76, 149, 108), "corrompido": (224, 164, 88),
         "ausente": (228, 87, 78)}


def fonte(tam, negrito=False):
    nome = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
            else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    return ImageFont.truetype(nome, tam) if os.path.exists(nome) \
        else ImageFont.load_default()


def cena(acesas=99):
    img = Image.new("RGB", (W, H), (38, 46, 53))
    d = ImageDraw.Draw(img)
    # porta redonda aberta à esquerda
    d.ellipse([-190, 30, 210, 430], fill=(57, 67, 76), outline=(20, 24, 28), width=16)
    d.ellipse([-130, 90, 150, 370], outline=(20, 24, 28), width=8)
    cx, cy, r = 10, 230, 62
    d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=(201, 162, 39), width=11)
    for dx, dy in [(r, 0), (-r, 0), (0, r), (0, -r),
                   (44, 44), (-44, -44), (44, -44), (-44, 44)]:
        d.line([cx, cy, cx + dx, cy + dy], fill=(201, 162, 39), width=8)
    d.ellipse([cx - 20, cy - 20, cx + 20, cy + 20], fill=(201, 162, 39),
              outline=(138, 109, 20), width=4)
    d.text((512, 36), "ARA 780 · Restore Testado", font=fonte(28, True),
           fill=(232, 227, 213), anchor="mm")
    d.text((512, 66), "nota 63/100 · 10 ok, 1 corrompido, 1 ausente · cobertura 83,3%",
           font=fonte(15), fill=(168, 176, 184), anchor="mm")
    for i, (nome, status) in enumerate(CAIXAS):
        coluna, fileira = i % 4, i // 4
        x = 232 + coluna * 146
        y = 92 + fileira * 104
        cor = CORES[status] if i < acesas else (90, 102, 111)
        d.rounded_rectangle([x, y, x + 132, y + 78], 5, fill=(70, 82, 91),
                            outline=(20, 24, 28), width=3)
        d.rectangle([x, y, x + 132, y + 16], fill=cor)
        d.ellipse([x + 108, y + 26, x + 122, y + 40], fill=cor)
        d.text((x + 10, y + 36), nome, font=fonte(11 if len(nome) > 13 else 12, True),
               fill=(232, 227, 213), anchor="lm")
        d.text((x + 10, y + 58), status if i < acesas else "…",
               font=fonte(12), fill=(168, 176, 184), anchor="lm")
        if coluna == 3:
            d.rectangle([224, y + 84, 812, y + 92], fill=(20, 24, 28))
    d.text((512, 438), "cofre local em 127.0.0.1:7800 — backup sem restore testado é só esperança",
           font=fonte(14), fill=(168, 176, 184), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena().save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(round(q * 12 / 11)) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=200, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
