package main

import (
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// ARA 780 — Restore Testado: backup que já foi restaurado.
//
// Recebe o manifesto de um backup (arquivos, tamanhos, SHA-256 esperado
// e o encontrado no restore de teste) e confere, arquivo a arquivo, se
// o restore realmente devolveu o que o backup prometia: checksum
// íntegro, ausências, arquivos críticos com problema, cobertura,
// tempo estimado de restore, RPO e há quanto tempo o restore foi
// testado pela última vez. Backup sem restore testado é só esperança.

const throughputBytesPorSegundo = 40 * 1024 * 1024 // 40 MiB/s, estimativa

type ArquivoManifesto struct {
	Caminho          string `json:"caminho"`
	Bytes            int64  `json:"bytes"`
	SHA256Esperado   string `json:"sha256_esperado"`
	SHA256Encontrado string `json:"sha256_encontrado"`
	Restaurado       bool   `json:"restaurado"`
	Critico          bool   `json:"critico"`
}

type Manifesto struct {
	Nome                      string             `json:"nome"`
	CriadoEm                  string             `json:"criado_em"`
	UltimoRestoreTestado      string             `json:"ultimo_restore_testado"`
	RPOHoras                  float64            `json:"rpo_horas"`
	TempoRestoreRegistradoSeg int64              `json:"tempo_restore_registrado_s"`
	Arquivos                  []ArquivoManifesto `json:"arquivos"`
}

type ArquivoVerificado struct {
	Caminho string `json:"caminho"`
	Bytes   int64  `json:"bytes"`
	Status  string `json:"status"` // ok | corrompido | ausente
	Critico bool   `json:"critico"`
	Detalhe string `json:"detalhe"`
}

type Relatorio struct {
	Nome                 string              `json:"nome"`
	CriadoEm             string              `json:"criado_em"`
	TotalArquivos        int                 `json:"total_arquivos"`
	OK                   int                 `json:"ok"`
	Corrompidos          int                 `json:"corrompidos"`
	Ausentes             int                 `json:"ausentes"`
	CriticosComProblema  int                 `json:"criticos_com_problema"`
	BytesTotal           int64               `json:"bytes_total"`
	BytesOK              int64               `json:"bytes_ok"`
	CoberturaArquivosPct float64             `json:"cobertura_arquivos_pct"`
	CoberturaBytesPct    float64             `json:"cobertura_bytes_pct"`
	TempoEstimadoSeg     int64               `json:"tempo_estimado_restore_s"`
	TempoRegistradoSeg   int64               `json:"tempo_registrado_restore_s"`
	RPOHoras             float64             `json:"rpo_horas"`
	DiasDesdeTeste       int                 `json:"dias_desde_ultimo_teste"` // -1 = nunca
	Nota                 int                 `json:"nota"`
	Veredito             string              `json:"veredito"`
	Lacunas              []string            `json:"lacunas"`
	Arquivos             []ArquivoVerificado `json:"arquivos"`
}

func hashValido(h string) bool {
	if len(h) != 64 {
		return false
	}
	_, err := hex.DecodeString(h)
	return err == nil
}

func ValidarManifesto(m Manifesto) error {
	if strings.TrimSpace(m.Nome) == "" {
		return fmt.Errorf("manifesto precisa do campo 'nome'")
	}
	if len(m.Arquivos) == 0 {
		return fmt.Errorf("manifesto sem 'arquivos': nada para conferir")
	}
	vistos := map[string]bool{}
	for _, a := range m.Arquivos {
		if strings.TrimSpace(a.Caminho) == "" {
			return fmt.Errorf("arquivo sem 'caminho'")
		}
		if vistos[a.Caminho] {
			return fmt.Errorf("caminho duplicado no manifesto: %s", a.Caminho)
		}
		vistos[a.Caminho] = true
		if a.Bytes < 0 {
			return fmt.Errorf("%s: bytes negativo", a.Caminho)
		}
		if !hashValido(a.SHA256Esperado) {
			return fmt.Errorf("%s: sha256_esperado precisa ser hex de 64 caracteres", a.Caminho)
		}
		if a.Restaurado && !hashValido(a.SHA256Encontrado) {
			return fmt.Errorf("%s: restaurado mas sha256_encontrado inválido", a.Caminho)
		}
	}
	return nil
}

func diasDesdeTeste(m Manifesto) int {
	if strings.TrimSpace(m.UltimoRestoreTestado) == "" {
		return -1
	}
	teste, err1 := time.Parse("2006-01-02", m.UltimoRestoreTestado)
	criado, err2 := time.Parse(time.RFC3339, m.CriadoEm)
	if err1 != nil || err2 != nil {
		return -1
	}
	dias := int(criado.Sub(teste).Hours() / 24)
	if dias < 0 {
		return 0
	}
	return dias
}

func Verificar(m Manifesto) (Relatorio, error) {
	if err := ValidarManifesto(m); err != nil {
		return Relatorio{}, err
	}
	rel := Relatorio{
		Nome:               m.Nome,
		CriadoEm:           m.CriadoEm,
		TotalArquivos:      len(m.Arquivos),
		TempoRegistradoSeg: m.TempoRestoreRegistradoSeg,
		RPOHoras:           m.RPOHoras,
		DiasDesdeTeste:     diasDesdeTeste(m),
		Lacunas:            []string{},
	}
	for _, a := range m.Arquivos {
		v := ArquivoVerificado{Caminho: a.Caminho, Bytes: a.Bytes, Critico: a.Critico}
		rel.BytesTotal += a.Bytes
		switch {
		case !a.Restaurado:
			v.Status = "ausente"
			v.Detalhe = "não voltou no restore de teste"
			rel.Ausentes++
		case !strings.EqualFold(a.SHA256Esperado, a.SHA256Encontrado):
			v.Status = "corrompido"
			v.Detalhe = fmt.Sprintf("checksum diverge (esperado %s…, encontrado %s…)",
				a.SHA256Esperado[:8], a.SHA256Encontrado[:8])
			rel.Corrompidos++
		default:
			v.Status = "ok"
			v.Detalhe = "checksum confere"
			rel.OK++
			rel.BytesOK += a.Bytes
		}
		if v.Status != "ok" {
			if a.Critico {
				rel.CriticosComProblema++
			}
			rotulo := ""
			if a.Critico {
				rotulo = " (CRÍTICO)"
			}
			rel.Lacunas = append(rel.Lacunas,
				fmt.Sprintf("%s%s: %s — %s", a.Caminho, rotulo, v.Status, v.Detalhe))
		}
		rel.Arquivos = append(rel.Arquivos, v)
	}
	// lacunas primeiro os críticos, depois o resto, ordem estável
	sort.SliceStable(rel.Lacunas, func(i, j int) bool {
		return strings.Contains(rel.Lacunas[i], "(CRÍTICO)") &&
			!strings.Contains(rel.Lacunas[j], "(CRÍTICO)")
	})

	rel.CoberturaArquivosPct = arred1(100 * float64(rel.OK) / float64(rel.TotalArquivos))
	if rel.BytesTotal > 0 {
		rel.CoberturaBytesPct = arred1(100 * float64(rel.BytesOK) / float64(rel.BytesTotal))
	}
	rel.TempoEstimadoSeg = int64(math.Ceil(float64(rel.BytesOK) / throughputBytesPorSegundo))
	if rel.TempoEstimadoSeg < 1 && rel.BytesOK > 0 {
		rel.TempoEstimadoSeg = 1
	}

	if rel.DiasDesdeTeste < 0 {
		rel.Lacunas = append(rel.Lacunas,
			"restore nunca testado (ou sem data registrada): backup sem prova")
	} else if rel.DiasDesdeTeste > 30 {
		rel.Lacunas = append(rel.Lacunas,
			fmt.Sprintf("último restore testado há %d dias (> 30): a prova venceu", rel.DiasDesdeTeste))
	}
	if m.RPOHoras > 24 {
		rel.Lacunas = append(rel.Lacunas,
			fmt.Sprintf("RPO de %.0f h: um desastre pode perder mais de um dia de dados", m.RPOHoras))
	}

	nota := rel.CoberturaArquivosPct
	nota -= 10 * float64(rel.CriticosComProblema)
	if rel.DiasDesdeTeste < 0 || rel.DiasDesdeTeste > 30 {
		nota -= 10
	}
	if m.RPOHoras > 24 {
		nota -= 5
	}
	rel.Nota = int(math.Round(math.Max(0, math.Min(100, nota))))

	switch {
	case rel.CoberturaArquivosPct >= 100 && rel.DiasDesdeTeste >= 0 && rel.DiasDesdeTeste <= 30:
		rel.Veredito = "restore comprovado: o cofre abre e tudo confere"
	case rel.Nota >= 70:
		rel.Veredito = "restore com lacunas: corrija antes de confiar neste backup"
	default:
		rel.Veredito = "backup não confiável: não conte com ele num desastre"
	}
	return rel, nil
}

func arred1(v float64) float64 { return math.Round(v*10) / 10 }

func mib(bytes int64) string {
	return fmt.Sprintf("%.1f MiB", float64(bytes)/(1024*1024))
}

func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Restore testado — %s (criado em %s)\n", r.Nome, r.CriadoEm)
	fmt.Fprintf(&b, "Arquivos: %d ok, %d corrompido(s), %d ausente(s) de %d · cobertura %.1f%% dos arquivos, %.1f%% dos bytes (%s de %s)\n",
		r.OK, r.Corrompidos, r.Ausentes, r.TotalArquivos,
		r.CoberturaArquivosPct, r.CoberturaBytesPct, mib(r.BytesOK), mib(r.BytesTotal))
	teste := "nunca testado"
	if r.DiasDesdeTeste >= 0 {
		teste = fmt.Sprintf("último teste há %d dia(s)", r.DiasDesdeTeste)
	}
	fmt.Fprintf(&b, "Nota %d/100 — %s\n", r.Nota, r.Veredito)
	fmt.Fprintf(&b, "Tempo de restore: registrado %d s · estimado %d s (a 40 MiB/s) · RPO %.0f h · %s\n",
		r.TempoRegistradoSeg, r.TempoEstimadoSeg, r.RPOHoras, teste)
	for _, a := range r.Arquivos {
		marca := "✓"
		if a.Status != "ok" {
			marca = "✗"
		}
		critico := ""
		if a.Critico {
			critico = " [crítico]"
		}
		fmt.Fprintf(&b, "  %s %-28s %-10s %s%s\n", marca, a.Caminho, a.Status, a.Detalhe, critico)
	}
	if len(r.Lacunas) > 0 {
		b.WriteString("Lacunas:\n")
		for _, l := range r.Lacunas {
			fmt.Fprintf(&b, "  ! %s\n", l)
		}
	}
	return b.String()
}
