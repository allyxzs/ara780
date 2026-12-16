package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7800

func uso() {
	fmt.Print(`ARA 780 — Restore Testado (interior do cofre do banco)
Backup que já foi restaurado: checksum, ausências e lacunas conferidos.
Nada sai da máquina.

Uso:
  ara780 demo                    confere o manifesto de exemplo
  ara780 verificar [backup.json] confere um manifesto (sem arquivo: stdin)
  ara780 verificar --json arq    relatório em JSON
  ara780 grafico [arquivo]       gera assets/grafico.svg (ou stdout)
  ara780 serve                   interface web em http://127.0.0.1:7800
  ara780 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara780", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "verificar":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		var dados []byte
		var err error
		if len(rest) > 0 && rest[0] != "-" {
			dados, err = os.ReadFile(rest[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler manifesto:", err)
			os.Exit(1)
		}
		var m Manifesto
		if err := json.Unmarshal(dados, &m); err != nil {
			fmt.Fprintln(os.Stderr, "manifesto JSON inválido:", err)
			os.Exit(1)
		}
		rel, err := Verificar(m)
		if err != nil {
			fmt.Fprintln(os.Stderr, "manifesto inválido:", err)
			os.Exit(1)
		}
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
		if rel.Nota < 70 {
			os.Exit(2)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
