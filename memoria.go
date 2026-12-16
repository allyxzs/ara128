package main

// Núcleo do ARA 128 Memorização Inteligente.
//
// Técnicas de memória baseadas em evidência, sem sair da máquina:
// revisão espaçada pelo algoritmo SM-2 (o clássico do SuperMemo),
// curva de esquecimento exponencial R(t) = e^(-t/S) calibrada para
// 90% de retenção no vencimento, fila de hoje ordenada pelo que
// está mais esquecido, agenda simulada de revisões e recomendações
// práticas (recuperação ativa, intercalação, elaboração).

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	versao          = "1.0.0"
	portaPadrao     = 1280
	dataReferencia  = "2026-12-16"
	facilidadeMin   = 1.3
	retencaoAlvo    = 0.90
	horizontePadrao = 30
)

type Cartao struct {
	Frente        string  `json:"frente"`
	Verso         string  `json:"verso"`
	Tema          string  `json:"tema,omitempty"`
	Facilidade    float64 `json:"facilidade"`
	IntervaloDias int     `json:"intervalo_dias"`
	Repeticoes    int     `json:"repeticoes"`
	Lapsos        int     `json:"lapsos"`
	VenceEmDias   int     `json:"vence_em_dias"`
}

type Baralho struct {
	Titulo         string   `json:"titulo"`
	DataReferencia string   `json:"data_referencia,omitempty"`
	Cartoes        []Cartao `json:"cartoes"`
}

type CartaoAnalisado struct {
	Cartao
	Indice          int     `json:"indice"`
	Novo            bool    `json:"novo"`
	DiasDesdeUltima int     `json:"dias_desde_ultima"`
	RetencaoAtual   float64 `json:"retencao_atual"`
	ProximaData     string  `json:"proxima_data"`
	IntervaloSeBom  int     `json:"intervalo_se_bom"`
}

type PontoCurva struct {
	Dia              int     `json:"dia"`
	RetencaoMedia    float64 `json:"retencao_media"`
	RetencaoComPlano float64 `json:"retencao_com_plano"`
}

type DiaAgenda struct {
	Data     string `json:"data"`
	EmDias   int    `json:"em_dias"`
	Revisoes int    `json:"revisoes"`
}

type Plano struct {
	Titulo            string            `json:"titulo"`
	DataReferencia    string            `json:"data_referencia"`
	HorizonteDias     int               `json:"horizonte_dias"`
	TotalCartoes      int               `json:"total_cartoes"`
	Novos             int               `json:"novos"`
	NaFilaHoje        int               `json:"na_fila_hoje"`
	FilaHoje          []CartaoAnalisado `json:"fila_hoje"`
	Cartoes           []CartaoAnalisado `json:"cartoes"`
	Curva             []PontoCurva      `json:"curva"`
	Agenda            []DiaAgenda       `json:"agenda"`
	TotalRevisoes     int               `json:"total_revisoes"`
	RetencaoMediaHoje float64           `json:"retencao_media_hoje"`
	IndiceSaude       int               `json:"indice_saude"`
	Recomendacoes     []string          `json:"recomendacoes"`
	Tecnicas          []string          `json:"tecnicas"`
}

func analisarBaralhoJSON(dados []byte) (Baralho, error) {
	var b Baralho
	if err := json.Unmarshal(dados, &b); err != nil {
		return b, fmt.Errorf("JSON inválido: %v", err)
	}
	if err := validarBaralho(&b); err != nil {
		return b, err
	}
	return b, nil
}

func validarBaralho(b *Baralho) error {
	if len(b.Cartoes) == 0 || len(b.Cartoes) > 500 {
		return fmt.Errorf("baralho precisa de 1 a 500 cartões")
	}
	if strings.TrimSpace(b.Titulo) == "" {
		b.Titulo = "Baralho sem título"
	}
	if b.DataReferencia == "" {
		b.DataReferencia = dataReferencia
	}
	if _, err := time.Parse("2006-01-02", b.DataReferencia); err != nil {
		return fmt.Errorf("data_referencia inválida (use AAAA-MM-DD): %s", b.DataReferencia)
	}
	for i := range b.Cartoes {
		c := &b.Cartoes[i]
		c.Frente = strings.TrimSpace(c.Frente)
		c.Verso = strings.TrimSpace(c.Verso)
		if c.Frente == "" || c.Verso == "" {
			return fmt.Errorf("cartão %d precisa de frente e verso", i+1)
		}
		if c.Facilidade == 0 {
			c.Facilidade = 2.5
		}
		if c.Facilidade < facilidadeMin || c.Facilidade > 3.5 {
			return fmt.Errorf("cartão %d com facilidade fora de 1,3–3,5: %.2f", i+1, c.Facilidade)
		}
		if c.IntervaloDias < 0 || c.Repeticoes < 0 || c.Lapsos < 0 || c.VenceEmDias < 0 {
			return fmt.Errorf("cartão %d com valor negativo", i+1)
		}
	}
	return nil
}

// aplicarGrau é o SM-2 clássico: grau 0–5 (abaixo de 3 é lapso).
func aplicarGrau(c Cartao, grau int) (Cartao, error) {
	if grau < 0 || grau > 5 {
		return c, fmt.Errorf("grau fora de 0–5: %d", grau)
	}
	novo := c
	if grau < 3 {
		novo.Repeticoes = 0
		novo.IntervaloDias = 1
		novo.Lapsos++
	} else {
		novo.Repeticoes++
		switch novo.Repeticoes {
		case 1:
			novo.IntervaloDias = 1
		case 2:
			novo.IntervaloDias = 6
		default:
			anterior := c.IntervaloDias
			if anterior < 1 {
				anterior = 6
			}
			novo.IntervaloDias = int(math.Round(float64(anterior) * c.Facilidade))
			if novo.IntervaloDias <= anterior {
				novo.IntervaloDias = anterior + 1
			}
		}
	}
	diferenca := float64(5 - grau)
	novo.Facilidade = c.Facilidade + (0.1 - diferenca*(0.08+diferenca*0.02))
	if novo.Facilidade < facilidadeMin {
		novo.Facilidade = facilidadeMin
	}
	novo.Facilidade = math.Round(novo.Facilidade*100) / 100
	novo.VenceEmDias = novo.IntervaloDias
	return novo, nil
}

// estabilidade S da curva R(t)=e^(-t/S), calibrada para R=90% no
// fim do intervalo atual. Cartão novo: memória ainda não formada.
func estabilidade(c Cartao) float64 {
	if c.Repeticoes == 0 || c.IntervaloDias <= 0 {
		return 0.5
	}
	return float64(c.IntervaloDias) / (-math.Log(retencaoAlvo))
}

func retencao(c Cartao, diasDesdeUltima float64) float64 {
	if c.Repeticoes == 0 {
		return 0
	}
	return math.Exp(-diasDesdeUltima / estabilidade(c))
}

func diasDesdeUltima(c Cartao) int {
	d := c.IntervaloDias - c.VenceEmDias
	if d < 0 {
		return 0
	}
	return d
}

func arredondar3(v float64) float64 { return math.Round(v*1000) / 1000 }

func planejar(b Baralho, horizonte int) (Plano, error) {
	if horizonte < 1 || horizonte > 365 {
		return Plano{}, fmt.Errorf("horizonte fora de 1–365 dias: %d", horizonte)
	}
	referencia, _ := time.Parse("2006-01-02", b.DataReferencia)
	plano := Plano{
		Titulo:         b.Titulo,
		DataReferencia: b.DataReferencia,
		HorizonteDias:  horizonte,
		TotalCartoes:   len(b.Cartoes),
	}
	somaRetencao := 0.0
	aprendidos := 0
	for i, c := range b.Cartoes {
		seBom, _ := aplicarGrau(c, 4)
		analisado := CartaoAnalisado{
			Cartao:          c,
			Indice:          i + 1,
			Novo:            c.Repeticoes == 0,
			DiasDesdeUltima: diasDesdeUltima(c),
			RetencaoAtual:   arredondar3(retencao(c, float64(diasDesdeUltima(c)))),
			ProximaData:     referencia.AddDate(0, 0, c.VenceEmDias).Format("2006-01-02"),
			IntervaloSeBom:  seBom.IntervaloDias,
		}
		plano.Cartoes = append(plano.Cartoes, analisado)
		if analisado.Novo {
			plano.Novos++
		} else {
			somaRetencao += analisado.RetencaoAtual
			aprendidos++
		}
		if c.VenceEmDias == 0 {
			plano.FilaHoje = append(plano.FilaHoje, analisado)
		}
	}
	// Fila de hoje: primeiro o mais esquecido (menor retenção);
	// cartões novos vão para o fim da fila.
	sort.SliceStable(plano.FilaHoje, func(i, j int) bool {
		a, bb := plano.FilaHoje[i], plano.FilaHoje[j]
		if a.Novo != bb.Novo {
			return !a.Novo
		}
		return a.RetencaoAtual < bb.RetencaoAtual
	})
	plano.NaFilaHoje = len(plano.FilaHoje)
	if aprendidos > 0 {
		plano.RetencaoMediaHoje = arredondar3(somaRetencao / float64(aprendidos))
	}

	// Agenda simulada: cada cartão é revisado no vencimento com
	// grau 4 (bom) e reagendado pelo SM-2, até o horizonte.
	contagem := map[int]int{}
	ultimaRevisaoSimulada := make([]int, len(b.Cartoes))
	for i := range ultimaRevisaoSimulada {
		ultimaRevisaoSimulada[i] = -diasDesdeUltima(b.Cartoes[i])
	}
	for i, c := range b.Cartoes {
		estado := c
		dia := c.VenceEmDias
		for dia <= horizonte {
			contagem[dia]++
			plano.TotalRevisoes++
			ultimaRevisaoSimulada[i] = dia
			estado, _ = aplicarGrau(estado, 4)
			dia += estado.IntervaloDias
			if estado.IntervaloDias <= 0 {
				break
			}
		}
	}
	for dia := 0; dia <= horizonte; dia++ {
		if contagem[dia] > 0 {
			plano.Agenda = append(plano.Agenda, DiaAgenda{
				Data:     referencia.AddDate(0, 0, dia).Format("2006-01-02"),
				EmDias:   dia,
				Revisoes: contagem[dia],
			})
		}
	}

	// Curva de esquecimento média: sem revisar × seguindo o plano
	// (no plano, a retenção de cada cartão é medida desde a última
	// revisão simulada até aquele dia, com a estabilidade final).
	diasCurva := []int{0, 1, 2, 3, 5, 7, 10, 14, 21, 30}
	for _, dia := range diasCurva {
		if dia > horizonte && dia != 30 {
			continue
		}
		somaSem, somaCom := 0.0, 0.0
		n := 0
		for i, c := range b.Cartoes {
			if c.Repeticoes == 0 {
				continue
			}
			n++
			somaSem += retencao(c, float64(diasDesdeUltima(c)+dia))
			desde := float64(dia - ultimaRevisaoSimulada[i])
			if desde < 0 {
				desde = float64(diasDesdeUltima(c) + dia)
			}
			somaCom += math.Exp(-desde / estabilidade(c))
		}
		if n == 0 {
			continue
		}
		plano.Curva = append(plano.Curva, PontoCurva{
			Dia:              dia,
			RetencaoMedia:    arredondar3(somaSem / float64(n)),
			RetencaoComPlano: arredondar3(somaCom / float64(n)),
		})
	}

	// Índice de saúde transparente: retenção média de hoje (50),
	// fila sob controle (25), poucos lapsos (25).
	indice := 50 * plano.RetencaoMediaHoje
	indice += 25 * math.Max(0, 1-float64(plano.NaFilaHoje)/float64(len(b.Cartoes)))
	totalLapsos := 0
	for _, c := range b.Cartoes {
		totalLapsos += c.Lapsos
	}
	indice += 25 * math.Max(0, 1-float64(totalLapsos)/(2*float64(len(b.Cartoes))))
	plano.IndiceSaude = int(math.Round(math.Max(0, math.Min(100, indice))))

	plano.Recomendacoes = recomendar(b, plano)
	plano.Tecnicas = []string{
		"Recuperação ativa: tente lembrar antes de virar o cartão — é o esforço que fixa.",
		"Espaçamento: revise no vencimento, não tudo de uma vez na véspera.",
		"Intercalação: misture temas na mesma sessão em vez de blocos únicos.",
		"Elaboração: ligue o cartão a um exemplo seu, uma imagem ou uma história.",
		"Sono: revisar antes de dormir e dormir bem consolida a memória.",
	}
	return plano, nil
}

func recomendar(b Baralho, plano Plano) []string {
	var rec []string
	if plano.NaFilaHoje > 0 {
		rec = append(rec, fmt.Sprintf(
			"%d cartão(ões) na fila de hoje: comece pelo mais esquecido e pare quando a fila zerar.",
			plano.NaFilaHoje))
	}
	if plano.Novos > 10 {
		rec = append(rec, fmt.Sprintf(
			"%d cartões novos é muito de uma vez: limite a 10 por dia para não entupir as revisões.",
			plano.Novos))
	}
	for _, c := range plano.Cartoes {
		if c.Lapsos >= 2 {
			rec = append(rec, fmt.Sprintf(
				"“%s” já teve %d lapsos: reformule a frente menor, com dica ou mnemônico.",
				c.Frente, c.Lapsos))
		}
		if !c.Novo && c.RetencaoAtual < 0.75 && c.VenceEmDias > 0 {
			rec = append(rec, fmt.Sprintf(
				"“%s” está com retenção de %.0f%% e só vence em %d dia(s): antecipe a revisão.",
				c.Frente, c.RetencaoAtual*100, c.VenceEmDias))
		}
	}
	if len(rec) == 0 {
		rec = append(rec, "Baralho saudável: mantenha o ritmo das revisões no vencimento.")
	}
	return rec
}

func fmtPct(v float64) string {
	return fmt.Sprintf("%.0f%%", v*100)
}

func relatorioPlano(p Plano) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "“%s”\n", p.Titulo)
	fmt.Fprintf(&sb, "Referência %s · horizonte de %d dias · %d cartões (%d novos)\n",
		p.DataReferencia, p.HorizonteDias, p.TotalCartoes, p.Novos)
	fmt.Fprintf(&sb, "Fila de hoje: %d · retenção média dos aprendidos: %s · índice de saúde %d/100\n",
		p.NaFilaHoje, fmtPct(p.RetencaoMediaHoje), p.IndiceSaude)
	fmt.Fprintf(&sb, "Revisões simuladas no horizonte (grau bom): %d\n\n", p.TotalRevisoes)
	sb.WriteString("Fila de hoje (mais esquecido primeiro):\n")
	if len(p.FilaHoje) == 0 {
		sb.WriteString("  (vazia — nada vencendo hoje)\n")
	}
	for _, c := range p.FilaHoje {
		estado := fmt.Sprintf("retenção %s", fmtPct(c.RetencaoAtual))
		if c.Novo {
			estado = "novo"
		}
		fmt.Fprintf(&sb, "  [%02d] %s → %s (%s, se acertar volta em %d dia(s))\n",
			c.Indice, c.Frente, c.Verso, estado, c.IntervaloSeBom)
	}
	sb.WriteString("\nCurva de esquecimento (retenção média):\n")
	for _, ponto := range p.Curva {
		fmt.Fprintf(&sb, "  dia %2d: sem revisar %s · seguindo o plano %s\n",
			ponto.Dia, fmtPct(ponto.RetencaoMedia), fmtPct(ponto.RetencaoComPlano))
	}
	sb.WriteString("\nAgenda de revisões:\n")
	for _, dia := range p.Agenda {
		fmt.Fprintf(&sb, "  %s (+%d dia(s)): %d revisão(ões)\n", dia.Data, dia.EmDias, dia.Revisoes)
	}
	sb.WriteString("\nRecomendações:\n")
	for _, r := range p.Recomendacoes {
		fmt.Fprintf(&sb, "  🧠 %s\n", r)
	}
	sb.WriteString("\nModelo SM-2 + curva exponencial: estimativa para planejar, não promessa de memória.\n")
	return sb.String()
}
