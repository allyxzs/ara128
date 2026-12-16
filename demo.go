package main

import _ "embed"

//go:embed exemplo/baralho.json
var baralhoExemplo []byte

func executarDemo() Plano {
	b, err := analisarBaralhoJSON(baralhoExemplo)
	if err != nil {
		panic(err)
	}
	plano, err := planejar(b, horizontePadrao)
	if err != nil {
		panic(err)
	}
	return plano
}

func relatorioDemo() string {
	return "ARA 128 · Memorização Inteligente — demonstração (offline, baralho fictício)\n" +
		"Revisar pouco, no dia certo, lembra muito.\n" +
		"Data de referência fixa: " + dataReferencia + "\n\n" +
		relatorioPlano(executarDemo())
}
