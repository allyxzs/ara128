package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha a curva de esquecimento da demo: retenção
// média sem revisar (cinza-violeta) × seguindo o plano (neon roxo).
func graficoSVG() string {
	p := executarDemo()
	const largura, altura = 760, 420
	const x0, y0, x1, y1 = 80, 330, 700, 110
	px := func(dia int) float64 { return x0 + float64(dia)/30*(x1-x0) }
	py := func(ret float64) float64 { return y0 - ret*(y0-y1) }
	var sem, com []string
	for _, ponto := range p.Curva {
		sem = append(sem, fmt.Sprintf("%.1f,%.1f", px(ponto.Dia), py(ponto.RetencaoMedia)))
		com = append(com, fmt.Sprintf("%.1f,%.1f", px(ponto.Dia), py(ponto.RetencaoComPlano)))
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\" role=\"img\">\n", largura, altura, largura, altura)
	fmt.Fprintf(&sb, "<rect width=\"%d\" height=\"%d\" fill=\"#12081f\"/>\n", largura, altura)
	sb.WriteString("<text x=\"32\" y=\"42\" font-family=\"Georgia, serif\" font-size=\"25\" fill=\"#ede9fe\">ARA 128 · curva de esquecimento da demonstração</text>\n")
	fmt.Fprintf(&sb, "<text x=\"32\" y=\"68\" font-family=\"monospace\" font-size=\"13\" fill=\"#c4b5fd\">%s</text>\n", escaparXML(p.Titulo))
	fmt.Fprintf(&sb, "<text x=\"32\" y=\"88\" font-family=\"monospace\" font-size=\"13\" fill=\"#c4b5fd\">%d cartões · fila de hoje %d · índice de saúde %d/100 · %d revisões em %d dias</text>\n",
		p.TotalCartoes, p.NaFilaHoje, p.IndiceSaude, p.TotalRevisoes, p.HorizonteDias)
	for _, ret := range []float64{0, 0.25, 0.5, 0.75, 1.0} {
		y := py(ret)
		fmt.Fprintf(&sb, "<line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#a78bfa33\"/>\n", x0, y, x1, y)
		fmt.Fprintf(&sb, "<text x=\"%d\" y=\"%.1f\" text-anchor=\"end\" font-family=\"monospace\" font-size=\"12\" fill=\"#c4b5fd\">%.0f%%</text>\n", x0-10, y+4, ret*100)
	}
	for _, dia := range []int{0, 7, 14, 21, 30} {
		fmt.Fprintf(&sb, "<text x=\"%.1f\" y=\"%d\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"12\" fill=\"#c4b5fd\">dia %d</text>\n", px(dia), y0+24, dia)
	}
	fmt.Fprintf(&sb, "<polyline points=\"%s\" fill=\"none\" stroke=\"#6d5a8f\" stroke-width=\"3\" stroke-dasharray=\"6 5\"/>\n", strings.Join(sem, " "))
	fmt.Fprintf(&sb, "<polyline points=\"%s\" fill=\"none\" stroke=\"#a78bfa\" stroke-width=\"4\"/>\n", strings.Join(com, " "))
	for _, ponto := range p.Curva {
		fmt.Fprintf(&sb, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"4\" fill=\"#ede9fe\"/>\n", px(ponto.Dia), py(ponto.RetencaoComPlano))
	}
	fmt.Fprintf(&sb, "<text x=\"%d\" y=\"%d\" font-family=\"monospace\" font-size=\"13\" fill=\"#a78bfa\">— seguindo o plano de revisão espaçada</text>\n", x0, altura-44)
	fmt.Fprintf(&sb, "<text x=\"%d\" y=\"%d\" font-family=\"monospace\" font-size=\"13\" fill=\"#8f7fb8\">- - sem revisar · modelo SM-2 + curva exponencial · offline · 127.0.0.1:1280</text>\n", x0, altura-20)
	sb.WriteString("</svg>\n")
	return sb.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
