package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoContagensENota(t *testing.T) {
	rel := RelatorioDemo()
	if rel.TotalArquivos != 12 || rel.OK != 10 || rel.Corrompidos != 1 || rel.Ausentes != 1 {
		t.Fatalf("contagens inesperadas: %+v", rel)
	}
	if rel.CriticosComProblema != 2 {
		t.Fatalf("críticos com problema = %d, esperado 2", rel.CriticosComProblema)
	}
	if rel.CoberturaArquivosPct != 83.3 {
		t.Fatalf("cobertura arquivos = %.1f, esperado 83.3", rel.CoberturaArquivosPct)
	}
	// 83,3 − 10×2 críticos = 63,3 → nota 63, backup não confiável
	if rel.Nota != 63 {
		t.Fatalf("nota = %d, esperado 63", rel.Nota)
	}
	if !strings.Contains(rel.Veredito, "não confiável") {
		t.Fatalf("veredito inesperado: %s", rel.Veredito)
	}
	if rel.DiasDesdeTeste != 25 {
		t.Fatalf("dias desde teste = %d, esperado 25", rel.DiasDesdeTeste)
	}
	if rel.BytesTotal != 327680000 {
		t.Fatalf("bytes total = %d", rel.BytesTotal)
	}
}

func TestExemploIgualAoDemo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/backup.json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(dados)) != ManifestoDemo {
		t.Fatal("exemplo/backup.json difere do manifesto demo embutido")
	}
}

func manifestoLimpo() Manifesto {
	h := strings.Repeat("a", 64)
	return Manifesto{
		Nome: "backup-teste", CriadoEm: "2026-12-15T02:00:00-03:00",
		UltimoRestoreTestado: "2026-12-10", RPOHoras: 24,
		TempoRestoreRegistradoSeg: 60,
		Arquivos: []ArquivoManifesto{
			{Caminho: "a.sql", Bytes: 1048576, SHA256Esperado: h,
				SHA256Encontrado: h, Restaurado: true, Critico: true},
			{Caminho: "b.sql", Bytes: 2097152, SHA256Esperado: h,
				SHA256Encontrado: h, Restaurado: true},
		},
	}
}

func TestRestoreComprovado(t *testing.T) {
	rel, err := Verificar(manifestoLimpo())
	if err != nil {
		t.Fatal(err)
	}
	if rel.Nota != 100 || !strings.Contains(rel.Veredito, "comprovado") {
		t.Fatalf("nota %d veredito %s", rel.Nota, rel.Veredito)
	}
	if len(rel.Lacunas) != 0 {
		t.Fatalf("lacunas inesperadas: %v", rel.Lacunas)
	}
	if rel.TempoEstimadoSeg != 1 { // 3 MiB a 40 MiB/s
		t.Fatalf("tempo estimado = %d", rel.TempoEstimadoSeg)
	}
}

func TestNuncaTestadoERPOAltoViramLacuna(t *testing.T) {
	m := manifestoLimpo()
	m.UltimoRestoreTestado = ""
	m.RPOHoras = 72
	rel, err := Verificar(m)
	if err != nil {
		t.Fatal(err)
	}
	if rel.DiasDesdeTeste != -1 {
		t.Fatalf("dias = %d, esperado -1", rel.DiasDesdeTeste)
	}
	if rel.Nota != 85 { // 100 − 10 (nunca testado) − 5 (RPO)
		t.Fatalf("nota = %d, esperado 85", rel.Nota)
	}
	if len(rel.Lacunas) != 2 {
		t.Fatalf("lacunas = %v", rel.Lacunas)
	}
}

func TestTesteVencido(t *testing.T) {
	m := manifestoLimpo()
	m.UltimoRestoreTestado = "2026-10-01" // 75 dias antes
	rel, _ := Verificar(m)
	if rel.DiasDesdeTeste != 75 {
		t.Fatalf("dias = %d", rel.DiasDesdeTeste)
	}
	if !strings.Contains(strings.Join(rel.Lacunas, " "), "prova venceu") {
		t.Fatalf("lacunas = %v", rel.Lacunas)
	}
}

func TestCorrompidoEAusenteNaoCriticos(t *testing.T) {
	m := manifestoLimpo()
	m.Arquivos[1].SHA256Encontrado = strings.Repeat("b", 64)
	m.Arquivos = append(m.Arquivos, ArquivoManifesto{
		Caminho: "c.sql", Bytes: 10, SHA256Esperado: strings.Repeat("c", 64),
		Restaurado: false,
	})
	rel, _ := Verificar(m)
	if rel.OK != 1 || rel.Corrompidos != 1 || rel.Ausentes != 1 {
		t.Fatalf("contagens: %+v", rel)
	}
	if rel.CriticosComProblema != 0 {
		t.Fatalf("críticos = %d", rel.CriticosComProblema)
	}
}

func TestValidacao(t *testing.T) {
	casos := []Manifesto{
		{Nome: "", Arquivos: manifestoLimpo().Arquivos},
		{Nome: "x"},
	}
	m := manifestoLimpo()
	m.Arquivos[0].SHA256Esperado = "curto"
	casos = append(casos, m)
	m = manifestoLimpo()
	m.Arquivos[1].Caminho = m.Arquivos[0].Caminho
	casos = append(casos, m)
	m = manifestoLimpo()
	m.Arquivos[0].SHA256Encontrado = ""
	casos = append(casos, m)
	for i, c := range casos {
		if _, err := Verificar(c); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestGraficoEResumoDeterministicos(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(GraficoSVG(), "interior do cofre") {
		t.Fatal("gráfico sem o cofre")
	}
	resumo := RelatorioDemo().ResumoTexto()
	if !strings.Contains(resumo, "Nota 63/100") {
		t.Fatalf("resumo sem a nota:\n%s", resumo)
	}
	if !strings.Contains(resumo, "notas_fiscais.sql") ||
		!strings.Contains(resumo, "pagamentos.sql") {
		t.Fatalf("resumo sem os arquivos com problema:\n%s", resumo)
	}
}

func TestJSONDoRelatorio(t *testing.T) {
	dados, err := json.Marshal(RelatorioDemo())
	if err != nil {
		t.Fatal(err)
	}
	var volta map[string]any
	if err := json.Unmarshal(dados, &volta); err != nil {
		t.Fatal(err)
	}
	if volta["nota"].(float64) != 63 {
		t.Fatalf("nota no JSON = %v", volta["nota"])
	}
}
