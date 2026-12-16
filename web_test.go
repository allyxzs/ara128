package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func chamar(t *testing.T, metodo, caminho, corpo string) (int, string) {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func TestPortaPadrao(t *testing.T) {
	if portaPadrao != 1280 {
		t.Fatalf("porta padrão: %d", portaPadrao)
	}
}

func TestPaginaCartoesSemCDN(t *testing.T) {
	status, html := chamar(t, http.MethodGet, "/", "")
	if status != 200 {
		t.Fatalf("status %d", status)
	}
	for _, trecho := range []string{"Memorização Inteligente", "cartao", "#a78bfa", "Esqueci"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(html, "https://") {
		t.Fatal("página com recurso externo")
	}
}

func TestHealthEDemo(t *testing.T) {
	status, corpo := chamar(t, http.MethodGet, "/api/health", "")
	var health map[string]any
	if err := json.Unmarshal([]byte(corpo), &health); err != nil {
		t.Fatal(err)
	}
	if status != 200 || health["ok"] != true || health["agente"] != "ara128" ||
		health["porta"] != float64(1280) {
		t.Fatalf("health: %s", corpo)
	}
	status, corpo = chamar(t, http.MethodGet, "/api/demo", "")
	if status != 200 || !strings.Contains(corpo, `"indice_saude":75`) {
		t.Fatalf("demo: %d %s", status, corpo)
	}
}

func TestPostPlanejar(t *testing.T) {
	corpo := `{"titulo":"T","cartoes":[{"frente":"a?","verso":"b","facilidade":2.5,"intervalo_dias":6,"repeticoes":2,"vence_em_dias":0}]}`
	status, resposta := chamar(t, http.MethodPost, "/api/planejar", corpo)
	if status != 200 || !strings.Contains(resposta, `"na_fila_hoje":1`) {
		t.Fatalf("planejar: %d %s", status, resposta)
	}
}

func TestErros(t *testing.T) {
	if status, _ := chamar(t, http.MethodPost, "/api/planejar", `{}`); status != 400 {
		t.Fatalf("corpo inválido: %d", status)
	}
	if status, _ := chamar(t, http.MethodGet, "/api/nada", ""); status != 404 {
		t.Fatalf("rota desconhecida: %d", status)
	}
	if status, _ := chamar(t, http.MethodGet, "/api/planejar", ""); status != 405 {
		t.Fatalf("método errado: %d", status)
	}
	if status, _ := chamar(t, http.MethodPost, "/api/health", `{}`); status != 405 {
		t.Fatalf("health POST: %d", status)
	}
}
