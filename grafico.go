package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha o interior do cofre da demo: prateleiras com uma
// caixa de arquivo por item do manifesto, colorida pelo status do
// restore (determinístico).
func GraficoSVG() string {
	rel := RelatorioDemo()
	cores := map[string]string{"ok": "#4c956c", "corrompido": "#e0a458", "ausente": "#b3261e"}
	const porPrateleira = 4
	prateleiras := (len(rel.Arquivos) + porPrateleira - 1) / porPrateleira
	altura := 110 + prateleiras*92
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="%d" viewBox="0 0 720 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="720" height="100%" fill="#232a30"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="36" font-family="Georgia,serif" font-size="20" fill="#e8e3d5">ARA 780 — interior do cofre (demo: %s)</text>`+"\n", rel.Nome)
	fmt.Fprintf(&b, `<text x="24" y="58" font-family="Georgia,serif" font-size="13" fill="#a8b0b8">nota %d/100 · %d ok, %d corrompido, %d ausente · cobertura %.1f%% dos arquivos</text>`+"\n",
		rel.Nota, rel.OK, rel.Corrompidos, rel.Ausentes, rel.CoberturaArquivosPct)
	for i, a := range rel.Arquivos {
		coluna := i % porPrateleira
		fileira := i / porPrateleira
		x := 36 + coluna*168
		y := 84 + fileira*92
		nome := a.Caminho
		if idx := strings.LastIndex(nome, "/"); idx >= 0 {
			nome = nome[idx+1:]
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="148" height="58" rx="4" fill="#3a434b" stroke="%s" stroke-width="3"/>`+"\n", x, y, cores[a.Status])
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="148" height="14" fill="%s"/>`+"\n", x, y, cores[a.Status])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#e8e3d5">%s</text>`+"\n", x+10, y+34, nome)
		rotulo := a.Status
		if a.Critico {
			rotulo += " · crítico"
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="11" fill="#a8b0b8">%s</text>`+"\n", x+10, y+50, rotulo)
		if coluna == porPrateleira-1 || i == len(rel.Arquivos)-1 {
			fmt.Fprintf(&b, `<rect x="24" y="%d" width="672" height="8" fill="#14181c"/>`+"\n", y+62)
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
