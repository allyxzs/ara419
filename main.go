package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const slogan = "O que envelhece na adega, pesado sem abrir a garrafa"

func main() {
	os.Exit(executar(os.Args[1:]))
}

func executar(args []string) int {
	// O lançador compila a partir da raiz do projeto, mas caminhos
	// relativos do scan devem valer a partir de onde o usuário chamou.
	if cwd := os.Getenv("ARA419_CWD"); cwd != "" {
		_ = os.Chdir(cwd)
	}
	if len(args) == 0 {
		ajuda(os.Stdout)
		return 0
	}
	switch args[0] {
	case "demo":
		return cmdDemo(args[1:])
	case "scan":
		return cmdScan(args[1:])
	case "serve":
		return cmdServe(args[1:])
	case "grafico":
		return cmdGrafico(args[1:])
	case "help", "-h", "--help", "ajuda":
		ajuda(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %q\n\n", args[0])
		ajuda(os.Stderr)
		return 2
	}
}

func ajuda(w *os.File) {
	fmt.Fprintf(w, `ARA 419 · Adega — auditor local de cache e artefatos de build
%s

Uso:
  bin/ara419 demo [--json]                 exemplo embutido determinístico (não lê o disco)
  bin/ara419 scan <pastas...> [opções]     varre pastas locais, somente leitura
  bin/ara419 serve [--porta N]             interface web em http://127.0.0.1:%d
  bin/ara419 grafico [arquivo.svg]         gera o gráfico SVG (padrão: assets/grafico.svg)
  bin/ara419 help                          esta ajuda

Opções do scan:
  --json              relatório em JSON
  --dias N            idade (dias) acima da qual o item é "velho" (padrão %d)
  --gigante-mib N     tamanho (MiB) a partir do qual o item é "gigante" (padrão %d)

Privacidade: 100%% local, somente leitura. A Adega nunca apaga, move ou
altera arquivo nenhum — ela mede, aponta e sugere retenção.
`, slogan, PortaPadrao, DiasVelhoPadrao, GiganteMiBPadrao)
}

func imprimirRelatorio(rel Relatorio) {
	fmt.Printf("ARA 419 · Adega — %s\n", slogan)
	fmt.Printf("Fonte: %s\n", rel.Fonte)
	fmt.Printf("Garrafas na adega: %d arquivos, %s (%s bytes)\n",
		rel.TotalArquivos, rel.TotalMiB, FormatarInteiro(rel.TotalBytes))
	fmt.Printf("Índice de poeira: %d/100 (fração do peso com mais de %d dias)\n", rel.IndicePoeira, rel.DiasVelho)
	fmt.Printf("Velhos (> %d dias): %d itens, %s\n", rel.DiasVelho, rel.VelhosQuantidade, FormatarMiB(rel.VelhosBytes))
	fmt.Printf("Gigantes (≥ %d MiB): %d itens, %s\n", rel.GiganteMiB, rel.GigantesQuantidade, FormatarMiB(rel.GigantesBytes))
	fmt.Printf("Duplicados por hash: %d grupo(s), %d arquivos, %s além da 1ª cópia\n",
		rel.GruposDuplicados, rel.DuplicadosArquivos, FormatarMiB(rel.DesperdicioBytes))
	if rel.Ignorados > 0 {
		fmt.Printf("Ignorados (links simbólicos ou sem permissão): %d\n", rel.Ignorados)
	}
	fmt.Println("\nPor tipo:")
	for _, g := range rel.PorTipo {
		fmt.Printf("  %-22s %4d itens  %12s  (velhos: %s, maior idade: %d dias)\n",
			g.Nome, g.Quantidade, FormatarMiB(g.Bytes), FormatarMiB(g.BytesVelhos), g.MaiorIdadeDias)
	}
	fmt.Println("\nPor projeto:")
	for _, g := range rel.PorProjeto {
		fmt.Printf("  %-22s %4d itens  %12s  (velhos: %s, maior idade: %d dias)\n",
			g.Nome, g.Quantidade, FormatarMiB(g.Bytes), FormatarMiB(g.BytesVelhos), g.MaiorIdadeDias)
	}
	if len(rel.MaisVelhos) > 0 {
		v := rel.MaisVelhos[0]
		fmt.Printf("\nSafra mais velha: %s — %d dias, %s (%s)\n", v.Caminho, v.IdadeDias, v.TamanhoFormatado, v.Tipo)
	}
	if len(rel.Maiores) > 0 {
		m := rel.Maiores[0]
		fmt.Printf("Garrafa mais pesada: %s — %s, %d dias (%s)\n", m.Caminho, m.TamanhoFormatado, m.IdadeDias, m.Tipo)
	}
	fmt.Println("\nRetenção sugerida (só sugestão — nada é apagado):")
	for _, s := range rel.SugestoesRetencao {
		fmt.Printf("  - %s\n", s)
	}
}

func imprimirJSON(rel Relatorio) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rel); err != nil {
		fmt.Fprintln(os.Stderr, "erro ao gerar JSON:", err)
		return 1
	}
	return 0
}

func cmdDemo(args []string) int {
	jsonSaida := false
	for _, a := range args {
		switch a {
		case "--json":
			jsonSaida = true
		default:
			fmt.Fprintf(os.Stderr, "opção desconhecida no demo: %q\n", a)
			return 2
		}
	}
	rel := RelatorioDemo()
	if jsonSaida {
		return imprimirJSON(rel)
	}
	imprimirRelatorio(rel)
	return 0
}

func cmdScan(args []string) int {
	op := OpcoesPadrao()
	jsonSaida := false
	var pastas []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			jsonSaida = true
		case a == "--dias" || a == "--gigante-mib":
			if i+1 >= len(args) {
				fmt.Fprintf(os.Stderr, "opção %s precisa de um número\n", a)
				return 2
			}
			n, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil || n < 1 {
				fmt.Fprintf(os.Stderr, "valor inválido para %s: %q\n", a, args[i+1])
				return 2
			}
			if a == "--dias" {
				op.DiasVelho = n
			} else {
				op.GiganteMiB = n
			}
			i++
		case strings.HasPrefix(a, "--"):
			fmt.Fprintf(os.Stderr, "opção desconhecida no scan: %q\n", a)
			return 2
		default:
			pastas = append(pastas, a)
		}
	}
	if len(pastas) == 0 {
		fmt.Fprintln(os.Stderr, "uso: bin/ara419 scan <pastas...> [--json] [--dias N] [--gigante-mib N]")
		return 2
	}
	rel, err := Varrer(pastas, op)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 1
	}
	if jsonSaida {
		return imprimirJSON(rel)
	}
	imprimirRelatorio(rel)
	return 0
}

func cmdGrafico(args []string) int {
	destino := filepath.Join("assets", "grafico.svg")
	if raiz := os.Getenv("ARA419_ROOT"); raiz != "" {
		destino = filepath.Join(raiz, "assets", "grafico.svg")
	}
	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, "uso: bin/ara419 grafico [arquivo.svg]")
		return 2
	}
	if len(args) == 1 {
		destino = args[0]
	}
	if dir := filepath.Dir(destino); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
	}
	if err := os.WriteFile(destino, []byte(GerarGrafico()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 1
	}
	fmt.Printf("Gráfico da adega gravado em %s\n", destino)
	return 0
}

func cmdServe(args []string) int {
	porta := PortaPadrao
	for i := 0; i < len(args); i++ {
		if args[i] == "--porta" && i+1 < len(args) {
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 || n > 65535 {
				fmt.Fprintf(os.Stderr, "porta inválida: %q\n", args[i+1])
				return 2
			}
			porta = n
			i++
		} else {
			fmt.Fprintf(os.Stderr, "opção desconhecida no serve: %q\n", args[i])
			return 2
		}
	}
	endereco := net.JoinHostPort("127.0.0.1", strconv.Itoa(porta))
	servidor := &http.Server{
		Addr:              endereco,
		Handler:           NovoHandler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Printf("ARA 419 · Adega aberta em http://%s (só nesta máquina, somente leitura)\n", endereco)
	if err := servidor.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "erro no servidor:", err)
		return 1
	}
	return 0
}
