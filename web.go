package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara780", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, RelatorioDemo())
	})
	mux.HandleFunc("/api/verificar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		corpo := http.MaxBytesReader(w, r.Body, 2<<20)
		// aceita {"manifesto": {...}} ou o manifesto direto
		var embrulho struct {
			Manifesto *Manifesto `json:"manifesto"`
		}
		dados, err := io.ReadAll(corpo)
		if err != nil {
			http.Error(w, "corpo ilegível", http.StatusBadRequest)
			return
		}
		var m Manifesto
		if err := json.Unmarshal(dados, &embrulho); err == nil && embrulho.Manifesto != nil {
			m = *embrulho.Manifesto
		} else if err := json.Unmarshal(dados, &m); err != nil {
			jsonErro(w, "JSON inválido: envie o manifesto ou {\"manifesto\": {...}}")
			return
		}
		rel, err := Verificar(m)
		if err != nil {
			jsonErro(w, "manifesto inválido: "+err.Error())
			return
		}
		jsonOut(w, rel)
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func jsonErro(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"erro": msg})
}

func Servir() error {
	fmt.Printf("ARA 780 Restore Testado em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
