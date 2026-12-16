package main

// CLI do ARA 128 Memorização Inteligente.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 128 · Memorização Inteligente 1.0.0
Revisar pouco, no dia certo, lembra muito.

Técnicas de memória baseadas em evidência: revisão espaçada pelo
SM-2, curva de esquecimento, fila de hoje ordenada pelo mais
esquecido, agenda simulada de revisões e índice de saúde do
baralho. Tudo local e privado, só biblioteca padrão do Go.

Uso:
  ./bin/ara128 demo                          demonstração offline (baralho fictício)
  ./bin/ara128 demo --json                   a mesma demo em JSON
  ./bin/ara128 planejar exemplo/baralho.json plano de revisão do baralho
  ./bin/ara128 planejar meu.json --json --dias 60
  ./bin/ara128 grafico [arquivo]             curva SVG (padrão: stdout)
  ./bin/ara128 serve [--porta 1280]          cartões em http://127.0.0.1:1280/
  ./bin/ara128 --version                     versão
  ./bin/ara128 help                          esta ajuda
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	var err error
	switch args[0] {
	case "help", "--help", "-h":
		io.WriteString(os.Stdout, ajuda)
	case "--version", "-v", "version":
		fmt.Printf("ara128 %s\n", versao)
	case "demo":
		if contem(args[1:], "--json") {
			err = imprimirJSON(map[string]any{
				"ok": true, "data_referencia": dataReferencia, "plano": executarDemo(),
			})
		} else {
			fmt.Print(relatorioDemo())
		}
	case "planejar":
		err = comandoPlanejar(args[1:])
	case "grafico":
		err = comandoGrafico(args[1:])
	case "serve":
		porta := portaPadrao
		for i, a := range args[1:] {
			if a == "--porta" && i+2 <= len(args[1:]) {
				p, convErr := strconv.Atoi(args[1:][i+1])
				if convErr != nil || p < 1 || p > 65535 {
					fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1:][i+1])
					os.Exit(2)
				}
				porta = p
			}
		}
		err = servir(porta)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func contem(args []string, alvo string) bool {
	for _, a := range args {
		if a == alvo {
			return true
		}
	}
	return false
}

func imprimirJSON(valor any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(valor)
}

func comandoPlanejar(args []string) error {
	arquivo := ""
	dias := horizontePadrao
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
		case a == "--dias" && i+1 < len(args):
			d, err := strconv.Atoi(args[i+1])
			if err != nil {
				return fmt.Errorf("dias inválidos: %s", args[i+1])
			}
			dias = d
			i++
		case strings.HasPrefix(a, "--"):
			return fmt.Errorf("opção desconhecida: %s", a)
		case arquivo == "":
			arquivo = a
		default:
			return fmt.Errorf("argumento extra inesperado: %s", a)
		}
	}
	if arquivo == "" {
		return fmt.Errorf("informe o arquivo do baralho (ex.: exemplo/baralho.json)")
	}
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return err
	}
	baralho, err := analisarBaralhoJSON(dados)
	if err != nil {
		return err
	}
	plano, err := planejar(baralho, dias)
	if err != nil {
		return err
	}
	if contem(args, "--json") {
		return imprimirJSON(map[string]any{"ok": true, "plano": plano})
	}
	fmt.Print(relatorioPlano(plano))
	return nil
}

func comandoGrafico(args []string) error {
	svg := graficoSVG()
	for _, a := range args {
		if !strings.HasPrefix(a, "--") {
			if err := os.WriteFile(a, []byte(svg), 0o644); err != nil {
				return err
			}
			fmt.Printf("gráfico em %s\n", a)
			return nil
		}
	}
	fmt.Print(svg)
	return nil
}
