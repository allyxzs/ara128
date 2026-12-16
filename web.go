package main

// Servidor local do ARA 128: só 127.0.0.1:1280, corpo limitado,
// Cache-Control: no-store. Nenhuma rota acessa a rede externa.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxCorpo = 256 << 10

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/planejar", apiPlanejar)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 128 · Memorização Inteligente em http://127.0.0.1:%d/\n", porta)
	fmt.Println("Cartões embaralhados. Ctrl+C para guardar o baralho.")
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"ok": false, "erro": msg})
}

func metodo(w http.ResponseWriter, r *http.Request, permitido string) bool {
	if r.Method == permitido {
		return true
	}
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "use "+permitido+" nesta rota")
	return false
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada")
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, paginaHTML)
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara128", "nome": "Memorização Inteligente",
		"versao": versao, "porta": portaPadrao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "data_referencia": dataReferencia, "plano": executarDemo(),
	})
}

func apiPlanejar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	dados, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCorpo))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "corpo grande demais ou ilegível")
		return
	}
	baralho, err := analisarBaralhoJSON(dados)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	plano, err := planejar(baralho, horizontePadrao)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "plano": plano})
}
