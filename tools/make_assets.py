#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (1000x620) com PIL.

Cena: o palco violeta da UI real — cartão de memória de vidro
virando à esquerda (frente → verso) e a curva de esquecimento com
os números grandes à direita. No GIF, o cartão vira e a fila
avança. Números da demo de verdade (bin/ara128 demo --json).
"""
import json
import math
import re
import os
import subprocess

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 1000, 620
FUNDO = (21, 8, 38)
VIDRO = (34, 16, 58)
NEON = (167, 139, 250)
ROXO = (139, 92, 246)
CLARO = (237, 233, 254)
SUAVE = (196, 181, 253)


def fonte(tamanho, negrito=False, serifada=False):
    if serifada:
        nomes = ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"]
    else:
        nomes = ["DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for nome in nomes:
        for pasta in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
            caminho = pasta + nome
            if os.path.exists(caminho):
                return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def dados_demo():
    saida = subprocess.run(
        [os.path.join(RAIZ, "bin", "ara128"), "demo", "--json"],
        capture_output=True, text=True, check=True)
    return json.loads(saida.stdout)["plano"]


def quebrar(dr, texto, fnt, largura):
    linhas, atual = [], ""
    for palavra in texto.split():
        teste = (atual + " " + palavra).strip()
        if dr.textlength(teste, font=fnt) <= largura:
            atual = teste
        else:
            linhas.append(atual)
            atual = palavra
    if atual:
        linhas.append(atual)
    return linhas


def cena(plano, progresso):
    fila = plano["fila_hoje"]
    indice = min(len(fila) - 1, int(progresso * len(fila)))
    cartao = fila[indice]
    virado = (progresso * len(fila)) % 1 > 0.45
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img, "RGBA")
    for i in range(60):
        dr.ellipse([760 - i * 6, -260 + i * 3, 1240 - i * 6, 220 - i * 3],
                   fill=(59, 20, 112, 8))
    dr.text((36, 28), "128 · Memorização Inteligente", font=fonte(34, True), fill=CLARO)
    dr.text((36, 72), "Revisar pouco, no dia certo, lembra muito.",
            font=fonte(17), fill=SUAVE)
    for i, pilula in enumerate(["Revisão", "Curva", "Agenda"]):
        x = 700 + i * 96
        dr.rounded_rectangle([x, 34, x + 86, 66], 16, fill=(255, 255, 255, 16),
                             outline=(167, 139, 250, 110), width=1)
        dr.text((x + 43, 50), pilula, font=fonte(14), fill=CLARO, anchor="mm")
    # cartão-herói
    dr.rounded_rectangle([36, 116, 560, 470], 24, fill=(46, 16, 101, 235),
                         outline=(167, 139, 250, 160), width=2)
    dr.text((298, 152), f"{(cartao.get('tema') or 'geral').upper()} · CARTÃO "
            f"{indice + 1} DE {len(fila)}",
            font=fonte(14, True), fill=SUAVE, anchor="mm")
    conteudo = cartao["verso"] if virado else cartao["frente"]
    # A fonte do PIL não tem glifos CJK: mostra só a parte latina.
    conteudo = re.sub(r"\s*\([^)]*[^\x00-\xff][^)]*\)", "", conteudo)
    y = 240
    for linha in quebrar(dr, conteudo, fonte(30, serifada=True), 460)[:3]:
        dr.text((298, y), linha, font=fonte(30, serifada=True),
                fill=CLARO, anchor="mm")
        y += 42
    dr.text((298, 420), "resposta — dê o grau honesto" if virado
            else "tente lembrar antes de clicar ↻",
            font=fonte(15), fill=SUAVE, anchor="mm")
    for i, (rotulo, cor) in enumerate(
            [("Esqueci", (251, 113, 133)), ("Difícil", NEON),
             ("Bom", NEON), ("Fácil", ROXO)]):
        x = 36 + i * 134
        preenchimento = cor if rotulo == "Fácil" else (30, 10, 69)
        dr.rounded_rectangle([x, 490, x + 122, 548], 16, fill=preenchimento + (255,),
                             outline=cor + (160,), width=1)
        dr.text((x + 61, 519), rotulo, font=fonte(17, True), fill=CLARO, anchor="mm")
    # painel: números + curva
    dr.rounded_rectangle([584, 116, 964, 560], 22, fill=VIDRO + (238,),
                         outline=(167, 139, 250, 90), width=2)
    dr.text((610, 138), "SAÚDE DO BARALHO", font=fonte(14, True), fill=SUAVE)
    dr.text((610, 162), str(plano["indice_saude"]), font=fonte(76, True), fill=NEON)
    dr.text((716, 216), "/100", font=fonte(24, True), fill=SUAVE)
    dr.text((800, 176), str(plano["na_fila_hoje"]), font=fonte(44, True), fill=CLARO)
    dr.text((800, 226), "na fila hoje", font=fonte(13), fill=SUAVE)
    dr.text((610, 272), "CURVA DE ESQUECIMENTO · 30 DIAS",
            font=fonte(14, True), fill=SUAVE)
    x0, y0, x1, y1 = 640, 480, 930, 320
    for ret in (0, 0.5, 1.0):
        y = y0 - ret * (y0 - y1)
        dr.line([(x0, y), (x1, y)], fill=(167, 139, 250, 60), width=1)
        dr.text((x0 - 8, y), f"{int(ret * 100)}%", font=fonte(12),
                fill=SUAVE, anchor="rm")
    for chave, cor, largura in (("retencao_media", (109, 90, 143), 3),
                                ("retencao_com_plano", NEON, 4)):
        pontos = [(x0 + p["dia"] / 30 * (x1 - x0),
                   y0 - p[chave] * (y0 - y1)) for p in plano["curva"]]
        dr.line(pontos, fill=cor, width=largura, joint="curve")
        for px, py in pontos:
            dr.ellipse([px - 3, py - 3, px + 3, py + 3], fill=CLARO)
    dr.text((610, 506), "— seguindo o plano   - - sem revisar",
            font=fonte(14), fill=SUAVE)
    dr.text((610, 532), f"{plano['total_revisoes']} revisões em "
            f"{plano['horizonte_dias']} dias · retenção média "
            f"{round(plano['retencao_media_hoje'] * 100)}%",
            font=fonte(14), fill=SUAVE)
    dr.rounded_rectangle([36, 560, 560, 568], 4, fill=(255, 255, 255, 28))
    dr.rounded_rectangle([36, 560, 36 + 524 * progresso, 568], 4, fill=NEON)
    dr.text((36, 582), "local e privado · 127.0.0.1:1280 · SM-2 + curva exponencial",
            font=fonte(14), fill=SUAVE)
    return img


def main():
    plano = dados_demo()
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(plano, 0.12).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(plano, i / 12) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("print.png e demo.gif gerados (1000x620, 12 quadros)")


if __name__ == "__main__":
    main()
