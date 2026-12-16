package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoEPagina(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara780" ||
		health["porta"].(float64) != 7800 {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if demo.Nota != 63 || demo.TotalArquivos != 12 {
		t.Fatalf("demo inesperada: nota %d total %d", demo.Nota, demo.TotalArquivos)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 200000)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	pagina := string(corpo[:n])
	if !strings.Contains(pagina, "interior do cofre") ||
		!strings.Contains(pagina, "prateleira") {
		t.Fatal("página sem o cofre/prateleiras")
	}
}

func TestPostVerificar(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()

	// manifesto direto
	resp, err := http.Post(srv.URL+"/api/verificar", "application/json",
		strings.NewReader(ManifestoDemo))
	if err != nil {
		t.Fatal(err)
	}
	var rel Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if rel.Nota != 63 {
		t.Fatalf("nota = %d", rel.Nota)
	}

	// embrulhado em {"manifesto": ...}
	resp, err = http.Post(srv.URL+"/api/verificar", "application/json",
		strings.NewReader(`{"manifesto":`+ManifestoDemo+`}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	// inválido -> 400 com erro
	resp, err = http.Post(srv.URL+"/api/verificar", "application/json",
		strings.NewReader(`{"nome":"x","arquivos":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, esperado 400", resp.StatusCode)
	}
}
