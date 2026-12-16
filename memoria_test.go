package main

import (
	"math"
	"strings"
	"testing"
)

func TestAplicarGrauSM2(t *testing.T) {
	novo := Cartao{Frente: "a", Verso: "b", Facilidade: 2.5}
	um, err := aplicarGrau(novo, 4)
	if err != nil || um.IntervaloDias != 1 || um.Repeticoes != 1 {
		t.Fatalf("primeira revisão: %+v err=%v", um, err)
	}
	dois, _ := aplicarGrau(um, 4)
	if dois.IntervaloDias != 6 || dois.Repeticoes != 2 {
		t.Fatalf("segunda revisão: %+v", dois)
	}
	tres, _ := aplicarGrau(dois, 4)
	if tres.IntervaloDias != 15 {
		t.Fatalf("terceira revisão deveria ser 6×2,5=15: %+v", tres)
	}
	facil, _ := aplicarGrau(dois, 5)
	if facil.Facilidade <= dois.Facilidade {
		t.Fatalf("grau 5 deveria subir a facilidade: %+v", facil)
	}
	lapso, _ := aplicarGrau(tres, 1)
	if lapso.Repeticoes != 0 || lapso.IntervaloDias != 1 || lapso.Lapsos != 1 {
		t.Fatalf("lapso: %+v", lapso)
	}
	if _, err := aplicarGrau(novo, 6); err == nil {
		t.Fatal("grau 6 deveria dar erro")
	}
}

func TestFacilidadeMinima(t *testing.T) {
	c := Cartao{Frente: "a", Verso: "b", Facilidade: 1.35, IntervaloDias: 6, Repeticoes: 2}
	for i := 0; i < 5; i++ {
		c, _ = aplicarGrau(c, 0)
	}
	if c.Facilidade != facilidadeMin {
		t.Fatalf("facilidade deveria travar em 1,3: %v", c.Facilidade)
	}
}

func TestCurvaEsquecimento(t *testing.T) {
	c := Cartao{Frente: "a", Verso: "b", Facilidade: 2.5, IntervaloDias: 10, Repeticoes: 3}
	if got := retencao(c, 10); math.Abs(got-0.90) > 0.001 {
		t.Fatalf("retenção no vencimento deveria ser 90%%: %v", got)
	}
	if retencao(c, 20) >= retencao(c, 10) {
		t.Fatal("retenção deveria cair com o tempo")
	}
	novo := Cartao{Frente: "a", Verso: "b", Facilidade: 2.5}
	if retencao(novo, 0) != 0 {
		t.Fatal("cartão novo tem retenção 0")
	}
}

func TestDemoValoresConferidos(t *testing.T) {
	p := executarDemo()
	if p.TotalCartoes != 8 || p.Novos != 2 || p.NaFilaHoje != 5 {
		t.Fatalf("demo: %+v", p)
	}
	if p.IndiceSaude != 75 || p.TotalRevisoes != 20 {
		t.Fatalf("saúde/revisões: %d/%d", p.IndiceSaude, p.TotalRevisoes)
	}
	if math.Abs(p.RetencaoMediaHoje-0.934) > 0.01 {
		t.Fatalf("retenção média: %v", p.RetencaoMediaHoje)
	}
	ultimo := p.Curva[len(p.Curva)-1]
	if ultimo.Dia != 30 || ultimo.RetencaoComPlano <= ultimo.RetencaoMedia {
		t.Fatalf("curva dia 30: %+v", ultimo)
	}
	// Fila: aprendidos antes dos novos.
	if p.FilaHoje[len(p.FilaHoje)-1].Novo != true || p.FilaHoje[0].Novo {
		t.Fatalf("ordem da fila: %+v", p.FilaHoje)
	}
	if !strings.Contains(relatorioDemo(), "não promessa de memória") {
		t.Fatal("relatório sem ressalva honesta")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(graficoSVG(), "#a78bfa") {
		t.Fatal("gráfico fora do tema violeta")
	}
}

func TestValidacaoBaralho(t *testing.T) {
	if _, err := analisarBaralhoJSON([]byte(`{"cartoes":[]}`)); err == nil {
		t.Fatal("baralho vazio deveria dar erro")
	}
	if _, err := analisarBaralhoJSON([]byte(
		`{"cartoes":[{"frente":"a","verso":"b","facilidade":9}]}`)); err == nil {
		t.Fatal("facilidade absurda deveria dar erro")
	}
	b, err := analisarBaralhoJSON([]byte(
		`{"cartoes":[{"frente":"a","verso":"b"}]}`))
	if err != nil || b.Cartoes[0].Facilidade != 2.5 || b.DataReferencia != dataReferencia {
		t.Fatalf("padrões: %+v err=%v", b, err)
	}
	if _, err := planejar(b, 0); err == nil {
		t.Fatal("horizonte 0 deveria dar erro")
	}
}
