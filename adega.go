package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ARA 419 Adega — auditor local de cache e artefatos de build.
// Somente leitura: nada aqui apaga, move ou altera os arquivos varridos.

const (
	PortaPadrao            = 4190
	DiasVelhoPadrao        = 180
	GiganteMiBPadrao       = 50
	maxItensExibidos       = 50
	maxItensListados       = 20
	segundosPorDia         = 86400
	bytesPorMiB      int64 = 1024 * 1024
)

// ReferenciaDemo é o instante fixo do exemplo embutido. O demo não lê o
// disco real nem o relógio: a árvore sintética tem datas fixas derivadas
// desta referência, então a saída é idêntica em qualquer máquina.
var ReferenciaDemo = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

type Entrada struct {
	Caminho string `json:"caminho"`
	Projeto string `json:"projeto"`
	Tipo    string `json:"tipo"`
	Tamanho int64  `json:"tamanhoBytes"`
	ModUnix int64  `json:"modificadoUnix"`
	Hash    string `json:"hash,omitempty"`
}

type Item struct {
	Caminho          string `json:"caminho"`
	Projeto          string `json:"projeto"`
	Tipo             string `json:"tipo"`
	TamanhoBytes     int64  `json:"tamanhoBytes"`
	TamanhoFormatado string `json:"tamanhoFormatado"`
	IdadeDias        int64  `json:"idadeDias"`
	Hash             string `json:"hash,omitempty"`
}

type Grupo struct {
	Nome            string `json:"nome"`
	Quantidade      int    `json:"quantidade"`
	Bytes           int64  `json:"bytes"`
	BytesVelhos     int64  `json:"bytesVelhos"`
	MaiorIdadeDias  int64  `json:"maiorIdadeDias"`
	BytesFormatados string `json:"bytesFormatados"`
}

type Duplicado struct {
	Hash             string   `json:"hash"`
	Quantidade       int      `json:"quantidade"`
	BytesCada        int64    `json:"bytesCada"`
	BytesDesperdicio int64    `json:"bytesDesperdicio"`
	Caminhos         []string `json:"caminhos"`
}

type Opcoes struct {
	DiasVelho  int64
	GiganteMiB int64
	Referencia time.Time
}

func OpcoesPadrao() Opcoes {
	return Opcoes{DiasVelho: DiasVelhoPadrao, GiganteMiB: GiganteMiBPadrao, Referencia: time.Now().UTC()}
}

type Relatorio struct {
	Fonte              string      `json:"fonte"`
	ReferenciaUnix     int64       `json:"referenciaUnix"`
	DiasVelho          int64       `json:"diasVelho"`
	GiganteMiB         int64       `json:"giganteMiB"`
	TotalArquivos      int         `json:"totalArquivos"`
	TotalBytes         int64       `json:"totalBytes"`
	TotalFormatado     string      `json:"totalFormatado"`
	TotalMiB           string      `json:"totalMiB"`
	VelhosQuantidade   int         `json:"velhosQuantidade"`
	VelhosBytes        int64       `json:"velhosBytes"`
	GigantesQuantidade int         `json:"gigantesQuantidade"`
	GigantesBytes      int64       `json:"gigantesBytes"`
	GruposDuplicados   int         `json:"gruposDuplicados"`
	DuplicadosArquivos int         `json:"duplicadosArquivos"`
	DesperdicioBytes   int64       `json:"desperdicioBytes"`
	IndicePoeira       int         `json:"indicePoeira"`
	Ignorados          int         `json:"ignorados"`
	ItensExibidos      int         `json:"itensExibidos"`
	ItensTruncados     bool        `json:"itensTruncados"`
	PorTipo            []Grupo     `json:"porTipo"`
	PorProjeto         []Grupo     `json:"porProjeto"`
	MaisVelhos         []Item      `json:"maisVelhos"`
	Maiores            []Item      `json:"maiores"`
	Duplicados         []Duplicado `json:"duplicados"`
	Itens              []Item      `json:"itens"`
	SugestoesRetencao  []string    `json:"sugestoesRetencao"`
	SomenteLeitura     bool        `json:"somenteLeitura"`
	NuncaApaga         bool        `json:"nuncaApaga"`
}

// Classificar decide o tipo de um caminho pelos segmentos da pasta e,
// em último caso, pela extensão. A ordem importa: um .cache dentro de
// node_modules é cache, e um .zip dentro de vendor é vendor.
func Classificar(caminho string) string {
	normalizado := strings.ReplaceAll(caminho, "\\", "/")
	partes := strings.Split(strings.ToLower(normalizado), "/")
	tem := func(nomes ...string) bool {
		for _, p := range partes {
			for _, n := range nomes {
				if p == n {
					return true
				}
			}
		}
		return false
	}
	switch {
	case tem("__pycache__", ".pytest_cache", ".mypy_cache", ".ruff_cache"):
		return "cache Python"
	case tem(".venv", "venv"):
		return "ambiente virtual"
	case tem(".cache", "cache", ".gradle", ".npm", ".yarn", ".pnpm-store", ".cargo"):
		return "cache"
	case tem("node_modules"):
		return "dependências JS"
	case tem("vendor"):
		return "vendor"
	case tem("target", "build", "dist", "out", ".next", ".nuxt", "coverage", "obj"):
		return "artefato de build"
	case tem("tmp", "temp", ".tmp"):
		return "temporário"
	case tem("logs", "log"):
		return "log"
	}
	ext := strings.ToLower(filepath.Ext(normalizado))
	switch ext {
	case ".zip", ".tar", ".gz", ".tgz", ".xz", ".bz2", ".7z", ".rar":
		return "arquivo compactado"
	case ".o", ".a", ".so", ".dll", ".dylib", ".exe", ".bin", ".class", ".pyc", ".wasm":
		return "binário"
	case ".log":
		return "log"
	case ".tmp", ".temp", ".swp", ".part":
		return "temporário"
	case ".apk", ".ipa", ".deb", ".rpm", ".dmg", ".iso", ".img":
		return "pacote/instalador"
	}
	return "arquivo"
}

func idadeDias(modUnix, refUnix int64) int64 {
	d := (refUnix - modUnix) / segundosPorDia
	if d < 0 {
		return 0 // relógio adiantado / arquivo do futuro: idade zero, sem drama
	}
	return d
}

// Analisar resume entradas já coletadas. É o núcleo puro: o demo alimenta
// a árvore sintética, o scan alimenta o que leu do disco.
func Analisar(fonte string, entradas []Entrada, ignorados int, op Opcoes) Relatorio {
	if op.DiasVelho <= 0 {
		op.DiasVelho = DiasVelhoPadrao
	}
	if op.GiganteMiB <= 0 {
		op.GiganteMiB = GiganteMiBPadrao
	}
	if op.Referencia.IsZero() {
		op.Referencia = time.Now().UTC()
	}
	refUnix := op.Referencia.Unix()
	limiteGigante := op.GiganteMiB * bytesPorMiB

	rel := Relatorio{
		Fonte:          fonte,
		ReferenciaUnix: refUnix,
		DiasVelho:      op.DiasVelho,
		GiganteMiB:     op.GiganteMiB,
		Ignorados:      ignorados,
		SomenteLeitura: true,
		NuncaApaga:     true,
		PorTipo:        []Grupo{},
		PorProjeto:     []Grupo{},
		MaisVelhos:     []Item{},
		Maiores:        []Item{},
		Duplicados:     []Duplicado{},
		Itens:          []Item{},
	}

	itens := make([]Item, 0, len(entradas))
	porTipo := map[string]*Grupo{}
	porProjeto := map[string]*Grupo{}
	acumula := func(mapa map[string]*Grupo, nome string, it Item, velho bool) {
		g, ok := mapa[nome]
		if !ok {
			g = &Grupo{Nome: nome}
			mapa[nome] = g
		}
		g.Quantidade++
		g.Bytes += it.TamanhoBytes
		if velho {
			g.BytesVelhos += it.TamanhoBytes
		}
		if it.IdadeDias > g.MaiorIdadeDias {
			g.MaiorIdadeDias = it.IdadeDias
		}
	}

	var cacheVelhoBytes int64
	var cacheVelhoQtd int
	for _, e := range entradas {
		tipo := e.Tipo
		if tipo == "" {
			tipo = Classificar(e.Caminho)
		}
		it := Item{
			Caminho:          e.Caminho,
			Projeto:          e.Projeto,
			Tipo:             tipo,
			TamanhoBytes:     e.Tamanho,
			TamanhoFormatado: FormatarBytes(e.Tamanho),
			IdadeDias:        idadeDias(e.ModUnix, refUnix),
			Hash:             e.Hash,
		}
		itens = append(itens, it)
		rel.TotalArquivos++
		rel.TotalBytes += e.Tamanho
		velho := it.IdadeDias > op.DiasVelho
		if velho {
			rel.VelhosQuantidade++
			rel.VelhosBytes += e.Tamanho
		}
		if e.Tamanho >= limiteGigante {
			rel.GigantesQuantidade++
			rel.GigantesBytes += e.Tamanho
		}
		if (tipo == "cache" || tipo == "cache Python") && it.IdadeDias > 90 {
			cacheVelhoBytes += e.Tamanho
			cacheVelhoQtd++
		}
		acumula(porTipo, tipo, it, velho)
		acumula(porProjeto, e.Projeto, it, velho)
	}
	rel.TotalFormatado = FormatarBytes(rel.TotalBytes)
	rel.TotalMiB = FormatarMiB(rel.TotalBytes)
	if rel.TotalBytes > 0 {
		rel.IndicePoeira = int(math.Round(100 * float64(rel.VelhosBytes) / float64(rel.TotalBytes)))
	}

	rel.PorTipo = gruposOrdenados(porTipo)
	rel.PorProjeto = gruposOrdenados(porProjeto)

	// Duplicados por hash: desperdício é tudo além da maior cópia guardada.
	porHash := map[string][]Item{}
	for _, it := range itens {
		if it.Hash != "" && it.TamanhoBytes > 0 {
			porHash[it.Hash] = append(porHash[it.Hash], it)
		}
	}
	for hash, grupo := range porHash {
		if len(grupo) < 2 {
			continue
		}
		var total, maior int64
		caminhos := make([]string, 0, len(grupo))
		for _, it := range grupo {
			total += it.TamanhoBytes
			if it.TamanhoBytes > maior {
				maior = it.TamanhoBytes
			}
			caminhos = append(caminhos, it.Caminho)
		}
		sort.Strings(caminhos)
		desperdicio := total - maior
		rel.Duplicados = append(rel.Duplicados, Duplicado{
			Hash: hash, Quantidade: len(grupo), BytesCada: maior,
			BytesDesperdicio: desperdicio, Caminhos: caminhos,
		})
		rel.DuplicadosArquivos += len(grupo)
		rel.DesperdicioBytes += desperdicio
	}
	sort.Slice(rel.Duplicados, func(i, j int) bool {
		if rel.Duplicados[i].BytesDesperdicio != rel.Duplicados[j].BytesDesperdicio {
			return rel.Duplicados[i].BytesDesperdicio > rel.Duplicados[j].BytesDesperdicio
		}
		return rel.Duplicados[i].Hash < rel.Duplicados[j].Hash
	})
	rel.GruposDuplicados = len(rel.Duplicados)

	porIdade := append([]Item(nil), itens...)
	sort.Slice(porIdade, func(i, j int) bool {
		if porIdade[i].IdadeDias != porIdade[j].IdadeDias {
			return porIdade[i].IdadeDias > porIdade[j].IdadeDias
		}
		if porIdade[i].TamanhoBytes != porIdade[j].TamanhoBytes {
			return porIdade[i].TamanhoBytes > porIdade[j].TamanhoBytes
		}
		return porIdade[i].Caminho < porIdade[j].Caminho
	})
	rel.MaisVelhos = limitar(porIdade, maxItensListados)

	porTamanho := append([]Item(nil), itens...)
	sort.Slice(porTamanho, func(i, j int) bool {
		if porTamanho[i].TamanhoBytes != porTamanho[j].TamanhoBytes {
			return porTamanho[i].TamanhoBytes > porTamanho[j].TamanhoBytes
		}
		if porTamanho[i].IdadeDias != porTamanho[j].IdadeDias {
			return porTamanho[i].IdadeDias > porTamanho[j].IdadeDias
		}
		return porTamanho[i].Caminho < porTamanho[j].Caminho
	})
	rel.Maiores = limitar(porTamanho, maxItensListados)
	rel.Itens = limitar(porTamanho, maxItensExibidos)
	rel.ItensExibidos = len(rel.Itens)
	rel.ItensTruncados = len(itens) > len(rel.Itens)

	rel.SugestoesRetencao = sugerirRetencao(rel, op, cacheVelhoQtd, cacheVelhoBytes)
	return rel
}

func limitar(itens []Item, max int) []Item {
	if len(itens) > max {
		return itens[:max]
	}
	if itens == nil {
		return []Item{}
	}
	return itens
}

func gruposOrdenados(mapa map[string]*Grupo) []Grupo {
	grupos := make([]Grupo, 0, len(mapa))
	for _, g := range mapa {
		g.BytesFormatados = FormatarBytes(g.Bytes)
		grupos = append(grupos, *g)
	}
	sort.Slice(grupos, func(i, j int) bool {
		if grupos[i].Bytes != grupos[j].Bytes {
			return grupos[i].Bytes > grupos[j].Bytes
		}
		return grupos[i].Nome < grupos[j].Nome
	})
	return grupos
}

// sugerirRetencao propõe uma política de retenção. Sugestão é só texto:
// a Adega nunca apaga, move ou trunca arquivo nenhum.
func sugerirRetencao(rel Relatorio, op Opcoes, cacheVelhoQtd int, cacheVelhoBytes int64) []string {
	sugestoes := []string{}
	if rel.VelhosQuantidade > 0 {
		sugestoes = append(sugestoes, fmt.Sprintf(
			"Revisar manualmente %s em %d itens com mais de %d dias: candidatos a retenção curta, sem apagar nada automaticamente.",
			FormatarBytes(rel.VelhosBytes), rel.VelhosQuantidade, op.DiasVelho))
	}
	if rel.DesperdicioBytes > 0 {
		sugestoes = append(sugestoes, fmt.Sprintf(
			"Duplicados por hash somam %s além da primeira cópia em %d grupo(s): confira se as cópias extras ainda servem antes de qualquer remoção manual.",
			FormatarBytes(rel.DesperdicioBytes), rel.GruposDuplicados))
	}
	if cacheVelhoQtd > 0 {
		sugestoes = append(sugestoes, fmt.Sprintf(
			"Cache com mais de 90 dias soma %s em %d itens: cache velho raramente volta a ser lido; retenção sugerida de 90 dias.",
			FormatarBytes(cacheVelhoBytes), cacheVelhoQtd))
	}
	if rel.GigantesQuantidade > 0 {
		sugestoes = append(sugestoes, fmt.Sprintf(
			"%d itens gigantes (≥ %d MiB) ocupam %s: vale confirmar se cada safra grande ainda tem dono.",
			rel.GigantesQuantidade, op.GiganteMiB, FormatarBytes(rel.GigantesBytes)))
	}
	if len(sugestoes) == 0 {
		sugestoes = append(sugestoes, "Nada passou dos limites de idade, tamanho ou duplicação: a adega está em dia, nenhuma retenção a revisar.")
	}
	return sugestoes
}

// EntradasDemo monta a árvore sintética determinística do exemplo embutido:
// 4 projetos, 16 garrafas, tamanhos redondos em MiB e idades fixas.
func EntradasDemo() []Entrada {
	type garrafa struct {
		projeto, caminho string
		miB              int64
		idadeDias        int64
		hash             string
	}
	garrafas := []garrafa{
		{"loja-web", "loja-web/node_modules/react/index.js", 50, 400, "demo-aaaa"},
		{"api-pagamentos", "api-pagamentos/node_modules/react/index.js", 50, 380, "demo-aaaa"},
		{"loja-web", "loja-web/dist/bundle.js", 12, 210, "demo-bbbb"},
		{"loja-web", "loja-web/.cache/webpack/pack.bin", 100, 95, "demo-cccc"},
		{"api-pagamentos", "api-pagamentos/target/release/api", 75, 260, "demo-dddd"},
		{"api-pagamentos", "api-pagamentos/target/debug/api", 75, 30, "demo-eeee"},
		{"api-pagamentos", "api-pagamentos/vendor/lib.zip", 20, 500, "demo-ffff"},
		{"app-movel", "app-movel/build/app.apk", 150, 190, "demo-gggg"},
		{"app-movel", "app-movel/build/app-velho.apk", 150, 620, "demo-gggg"},
		{"dados-etl", "dados-etl/__pycache__/etl.pyc", 2, 45, "demo-hhhh"},
		{"dados-etl", "dados-etl/.venv/lib/site-packages/pacote.bin", 300, 720, "demo-iiii"},
		{"dados-etl", "dados-etl/tmp/exportacao.csv.tmp", 5, 365, "demo-jjjj"},
		{"loja-web", "loja-web/logs/dev.log", 1, 10, "demo-kkkk"},
		{"api-pagamentos", "api-pagamentos/.cache/go-build/cache.bin", 60, 150, "demo-llll"},
		{"app-movel", "app-movel/node_modules/.cache/babel.bin", 10, 200, "demo-mmmm"},
		{"dados-etl", "dados-etl/dist/modelo.bin", 40, 90, "demo-nnnn"},
	}
	entradas := make([]Entrada, 0, len(garrafas))
	for _, g := range garrafas {
		entradas = append(entradas, Entrada{
			Caminho: g.caminho,
			Projeto: g.projeto,
			Tamanho: g.miB * bytesPorMiB,
			ModUnix: ReferenciaDemo.Unix() - g.idadeDias*segundosPorDia,
			Hash:    g.hash,
		})
	}
	return entradas
}

func RelatorioDemo() Relatorio {
	op := Opcoes{DiasVelho: DiasVelhoPadrao, GiganteMiB: GiganteMiBPadrao, Referencia: ReferenciaDemo}
	return Analisar("exemplo embutido (árvore sintética, datas fixas)", EntradasDemo(), 0, op)
}

// Varrer lê as pastas informadas em modo somente leitura. Links simbólicos
// não são seguidos. Duplicados são confirmados por SHA-256, calculado só
// para arquivos que compartilham o mesmo tamanho com outro arquivo.
func Varrer(pastas []string, op Opcoes) (Relatorio, error) {
	if len(pastas) == 0 {
		return Relatorio{}, fmt.Errorf("informe ao menos uma pasta para varrer")
	}
	var entradas []Entrada
	ignorados := 0
	nomesUsados := map[string]int{}
	for _, pasta := range pastas {
		info, err := os.Stat(pasta)
		if err != nil {
			return Relatorio{}, fmt.Errorf("pasta %q: %w", pasta, err)
		}
		if !info.IsDir() {
			return Relatorio{}, fmt.Errorf("pasta %q não é um diretório", pasta)
		}
		projeto := nomeProjeto(pasta)
		nomesUsados[projeto]++
		if nomesUsados[projeto] > 1 {
			projeto = fmt.Sprintf("%s (%d)", projeto, nomesUsados[projeto])
		}
		err = filepath.WalkDir(pasta, func(caminho string, d os.DirEntry, err error) error {
			if err != nil {
				ignorados++
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				ignorados++
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			fi, err := d.Info()
			if err != nil || !fi.Mode().IsRegular() {
				ignorados++
				return nil
			}
			entradas = append(entradas, Entrada{
				Caminho: caminho,
				Projeto: projeto,
				Tamanho: fi.Size(),
				ModUnix: fi.ModTime().Unix(),
			})
			return nil
		})
		if err != nil {
			return Relatorio{}, fmt.Errorf("varrendo %q: %w", pasta, err)
		}
	}

	// Hash só onde pode haver duplicado: mesmo tamanho, tamanho > 0.
	porTamanho := map[int64]int{}
	for _, e := range entradas {
		if e.Tamanho > 0 {
			porTamanho[e.Tamanho]++
		}
	}
	for i := range entradas {
		if entradas[i].Tamanho > 0 && porTamanho[entradas[i].Tamanho] > 1 {
			hash, err := hashArquivo(entradas[i].Caminho)
			if err != nil {
				ignorados++
				continue
			}
			entradas[i].Hash = hash
		}
	}

	fonte := strings.Join(pastas, ", ")
	return Analisar(fonte, entradas, ignorados, op), nil
}

func nomeProjeto(pasta string) string {
	limpa := filepath.Clean(pasta)
	nome := filepath.Base(limpa)
	if nome == "." || nome == string(filepath.Separator) || nome == "" {
		abs, err := filepath.Abs(limpa)
		if err == nil {
			nome = filepath.Base(abs)
		}
	}
	if nome == string(filepath.Separator) || nome == "" {
		return "raiz"
	}
	return nome
}

func hashArquivo(caminho string) (string, error) {
	f, err := os.Open(caminho) // somente leitura
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// FormatarBytes usa unidades binárias com vírgula decimal (pt-BR).
func FormatarBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	unidades := []string{"KiB", "MiB", "GiB", "TiB"}
	valor := float64(n)
	i := -1
	for valor >= 1024 && i < len(unidades)-1 {
		valor /= 1024
		i++
	}
	return fmt.Sprintf("%s %s", decimalPt(valor, 1), unidades[i])
}

func FormatarMiB(n int64) string {
	return decimalPt(float64(n)/float64(bytesPorMiB), 1) + " MiB"
}

// FormatarInteiro agrupa milhares com ponto (pt-BR).
func FormatarInteiro(n int64) string {
	negativo := n < 0
	if negativo {
		n = -n
	}
	digitos := fmt.Sprintf("%d", n)
	var partes []string
	for len(digitos) > 3 {
		partes = append([]string{digitos[len(digitos)-3:]}, partes...)
		digitos = digitos[:len(digitos)-3]
	}
	partes = append([]string{digitos}, partes...)
	s := strings.Join(partes, ".")
	if negativo {
		s = "-" + s
	}
	return s
}

func decimalPt(valor float64, casas int) string {
	s := fmt.Sprintf("%.*f", casas, valor)
	inteiro, fracao, temFracao := strings.Cut(s, ".")
	negativo := strings.HasPrefix(inteiro, "-")
	inteiro = strings.TrimPrefix(inteiro, "-")
	var n int64
	fmt.Sscanf(inteiro, "%d", &n)
	formatado := FormatarInteiro(n)
	if negativo {
		formatado = "-" + formatado
	}
	if temFracao {
		formatado += "," + fracao
	}
	return formatado
}
