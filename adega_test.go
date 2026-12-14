package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDemoValoresAncora(t *testing.T) {
	rel := RelatorioDemo()
	esperado := []struct {
		nome string
		got  int64
		want int64
	}{
		{"total arquivos", int64(rel.TotalArquivos), 16},
		{"total bytes", rel.TotalBytes, 1153433600},
		{"velhos quantidade", int64(rel.VelhosQuantidade), 10},
		{"velhos bytes", rel.VelhosBytes, 822 * 1024 * 1024},
		{"gigantes quantidade", int64(rel.GigantesQuantidade), 9},
		{"gigantes bytes", rel.GigantesBytes, 1010 * 1024 * 1024},
		{"grupos duplicados", int64(rel.GruposDuplicados), 2},
		{"duplicados arquivos", int64(rel.DuplicadosArquivos), 4},
		{"desperdicio bytes", rel.DesperdicioBytes, 200 * 1024 * 1024},
		{"indice poeira", int64(rel.IndicePoeira), 75},
		{"ignorados", int64(rel.Ignorados), 0},
		{"itens exibidos", int64(rel.ItensExibidos), 16},
	}
	for _, c := range esperado {
		if c.got != c.want {
			t.Errorf("%s: got %d, want %d", c.nome, c.got, c.want)
		}
	}
	if rel.TotalMiB != "1.100,0 MiB" {
		t.Errorf("TotalMiB = %q, want 1.100,0 MiB", rel.TotalMiB)
	}
	if rel.ItensTruncados {
		t.Error("demo não deveria truncar itens")
	}
	if !rel.SomenteLeitura || !rel.NuncaApaga {
		t.Error("relatório deve declarar somente leitura / nunca apaga")
	}
	if rel.ReferenciaUnix != ReferenciaDemo.Unix() {
		t.Error("referência do demo deve ser a data fixa")
	}
}

func TestDemoPorTipoEProjeto(t *testing.T) {
	rel := RelatorioDemo()
	porTipo := map[string]int64{}
	for _, g := range rel.PorTipo {
		porTipo[g.Nome] = g.Bytes / (1024 * 1024)
	}
	querTipo := map[string]int64{
		"artefato de build": 502, "ambiente virtual": 300, "cache": 170,
		"dependências JS": 100, "vendor": 20, "temporário": 5,
		"cache Python": 2, "log": 1,
	}
	if len(porTipo) != len(querTipo) {
		t.Fatalf("tipos = %v, want %v", porTipo, querTipo)
	}
	for nome, mib := range querTipo {
		if porTipo[nome] != mib {
			t.Errorf("tipo %s = %d MiB, want %d", nome, porTipo[nome], mib)
		}
	}
	if rel.PorTipo[0].Nome != "artefato de build" {
		t.Errorf("maior tipo = %s, want artefato de build", rel.PorTipo[0].Nome)
	}
	porProjeto := map[string]int64{}
	for _, g := range rel.PorProjeto {
		porProjeto[g.Nome] = g.Bytes / (1024 * 1024)
	}
	querProjeto := map[string]int64{
		"dados-etl": 347, "app-movel": 310, "api-pagamentos": 280, "loja-web": 163,
	}
	for nome, mib := range querProjeto {
		if porProjeto[nome] != mib {
			t.Errorf("projeto %s = %d MiB, want %d", nome, porProjeto[nome], mib)
		}
	}
	if rel.PorProjeto[0].Nome != "dados-etl" {
		t.Errorf("maior projeto = %s, want dados-etl", rel.PorProjeto[0].Nome)
	}
}

func TestDemoExtremosEDuplicados(t *testing.T) {
	rel := RelatorioDemo()
	velha := rel.MaisVelhos[0]
	if velha.IdadeDias != 720 || velha.Projeto != "dados-etl" || velha.Tipo != "ambiente virtual" {
		t.Errorf("mais velha = %+v, want 720 dias dados-etl ambiente virtual", velha)
	}
	pesada := rel.Maiores[0]
	if pesada.TamanhoBytes != 300*1024*1024 || pesada.Caminho != velha.Caminho {
		t.Errorf("mais pesada = %+v, want a garrafa de 300 MiB", pesada)
	}
	if len(rel.Duplicados) != 2 {
		t.Fatalf("duplicados = %d grupos, want 2", len(rel.Duplicados))
	}
	if rel.Duplicados[0].BytesDesperdicio != 150*1024*1024 {
		t.Errorf("maior desperdício = %d, want 150 MiB (app.apk)", rel.Duplicados[0].BytesDesperdicio)
	}
	if rel.Duplicados[1].BytesDesperdicio != 50*1024*1024 {
		t.Errorf("segundo desperdício = %d, want 50 MiB (react)", rel.Duplicados[1].BytesDesperdicio)
	}
	for _, d := range rel.Duplicados {
		if d.Quantidade != 2 || len(d.Caminhos) != 2 {
			t.Errorf("grupo %+v deveria ter 2 cópias", d)
		}
	}
	if len(rel.SugestoesRetencao) != 4 {
		t.Errorf("sugestões = %d, want 4: %v", len(rel.SugestoesRetencao), rel.SugestoesRetencao)
	}
	juntas := strings.Join(rel.SugestoesRetencao, " ")
	for _, trecho := range []string{"822,0 MiB", "200,0 MiB", "170,0 MiB", "sem apagar nada"} {
		if !strings.Contains(juntas, trecho) {
			t.Errorf("sugestões deveriam mencionar %q: %s", trecho, juntas)
		}
	}
}

func TestDemoDeterministico(t *testing.T) {
	a, b := RelatorioDemo(), RelatorioDemo()
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if !bytes.Equal(ja, jb) {
		t.Error("demo deve ser byte a byte determinístico")
	}
	entradas := EntradasDemo()
	if len(entradas) != 16 {
		t.Fatalf("árvore sintética tem %d entradas, want 16", len(entradas))
	}
	for _, e := range entradas {
		if e.ModUnix > ReferenciaDemo.Unix() {
			t.Errorf("entrada %s está no futuro da referência", e.Caminho)
		}
	}
}

func TestClassificar(t *testing.T) {
	casos := map[string]string{
		"loja/node_modules/react/index.js":   "dependências JS",
		"loja/node_modules/.cache/babel.bin": "cache",
		"app/.cache/webpack/pack.bin":        "cache",
		"app/target/release/api":             "artefato de build",
		"app/dist/bundle.js":                 "artefato de build",
		"app/vendor/lib.zip":                 "vendor",
		"etl/__pycache__/etl.pyc":            "cache Python",
		"etl/.venv/lib/pacote.bin":           "ambiente virtual",
		"etl/tmp/exportacao.csv.tmp":         "temporário",
		"loja/logs/dev.log":                  "log",
		"solto/backup.tar.gz":                "arquivo compactado",
		"solto/programa.exe":                 "binário",
		"solto/notas.txt":                    "arquivo",
		`win\node_modules\react\index.js`:    "dependências JS",
	}
	for caminho, want := range casos {
		if got := Classificar(caminho); got != want {
			t.Errorf("Classificar(%q) = %q, want %q", caminho, got, want)
		}
	}
}

func TestFormatacaoPtBr(t *testing.T) {
	casos := map[int64]string{
		0: "0 B", 512: "512 B", 1024: "1,0 KiB",
		1536: "1,5 KiB", 1048576: "1,0 MiB", 1153433600: "1,1 GiB",
	}
	for n, want := range casos {
		if got := FormatarBytes(n); got != want {
			t.Errorf("FormatarBytes(%d) = %q, want %q", n, got, want)
		}
	}
	if got := FormatarMiB(1153433600); got != "1.100,0 MiB" {
		t.Errorf("FormatarMiB = %q, want 1.100,0 MiB", got)
	}
	inteiros := map[int64]string{0: "0", 999: "999", 1000: "1.000", 1153433600: "1.153.433.600", -12345: "-12.345"}
	for n, want := range inteiros {
		if got := FormatarInteiro(n); got != want {
			t.Errorf("FormatarInteiro(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestLimitesEstritos(t *testing.T) {
	ref := ReferenciaDemo
	mk := func(idade int64, mib int64) Entrada {
		return Entrada{Caminho: "p/build/x.bin", Projeto: "p", Tamanho: mib * 1024 * 1024,
			ModUnix: ref.Unix() - idade*86400}
	}
	op := Opcoes{DiasVelho: 180, GiganteMiB: 50, Referencia: ref}
	rel := Analisar("teste", []Entrada{mk(180, 49), mk(181, 50)}, 0, op)
	if rel.VelhosQuantidade != 1 {
		t.Errorf("idade exatamente no limite não é velha: velhos=%d, want 1", rel.VelhosQuantidade)
	}
	if rel.GigantesQuantidade != 1 {
		t.Errorf("tamanho exatamente no limite é gigante: gigantes=%d, want 1", rel.GigantesQuantidade)
	}
	futuro := Analisar("teste", []Entrada{{Caminho: "p/x", Projeto: "p", Tamanho: 10,
		ModUnix: ref.Unix() + 86400}}, 0, op)
	if futuro.MaisVelhos[0].IdadeDias != 0 {
		t.Errorf("arquivo do futuro deve ter idade 0, got %d", futuro.MaisVelhos[0].IdadeDias)
	}
	vazio := Analisar("teste", nil, 0, op)
	if vazio.TotalBytes != 0 || vazio.IndicePoeira != 0 || len(vazio.SugestoesRetencao) != 1 {
		t.Errorf("relatório vazio inesperado: %+v", vazio)
	}
}

func TestVarrerDiscoSomenteLeitura(t *testing.T) {
	raiz := t.TempDir()
	proj := filepath.Join(raiz, "meu-projeto")
	conteudo := bytes.Repeat([]byte("vinho"), 400) // 2000 bytes, duplicado
	for _, rel := range []string{"node_modules/a/index.js", "dist/copia.js", "src/main.go"} {
		caminho := filepath.Join(proj, rel)
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			t.Fatal(err)
		}
		dados := conteudo
		if strings.HasSuffix(rel, "main.go") {
			dados = []byte("package main\n")
		}
		if err := os.WriteFile(caminho, dados, 0o644); err != nil {
			t.Fatal(err)
		}
		velho := time.Now().Add(-400 * 24 * time.Hour)
		if err := os.Chtimes(caminho, velho, velho); err != nil {
			t.Fatal(err)
		}
	}
	// Link simbólico não deve ser seguido.
	_ = os.Symlink(filepath.Join(proj, "src", "main.go"), filepath.Join(proj, "link.go"))

	rel, err := Varrer([]string{proj}, OpcoesPadrao())
	if err != nil {
		t.Fatal(err)
	}
	if rel.TotalArquivos != 3 {
		t.Errorf("arquivos = %d, want 3 (link ignorado)", rel.TotalArquivos)
	}
	if rel.Ignorados != 1 {
		t.Errorf("ignorados = %d, want 1 (o link)", rel.Ignorados)
	}
	if rel.GruposDuplicados != 1 || rel.DesperdicioBytes != 2000 {
		t.Errorf("duplicados por hash: grupos=%d desperdício=%d, want 1 e 2000",
			rel.GruposDuplicados, rel.DesperdicioBytes)
	}
	if rel.VelhosQuantidade != 3 {
		t.Errorf("velhos = %d, want 3 (400 dias)", rel.VelhosQuantidade)
	}
	if rel.PorProjeto[0].Nome != "meu-projeto" {
		t.Errorf("projeto = %s, want meu-projeto", rel.PorProjeto[0].Nome)
	}
	// Somente leitura: tudo continua no lugar, intacto.
	for _, rel2 := range []string{"node_modules/a/index.js", "dist/copia.js", "src/main.go", "link.go"} {
		if _, err := os.Lstat(filepath.Join(proj, rel2)); err != nil {
			t.Errorf("arquivo %s sumiu após a varredura: %v", rel2, err)
		}
	}
	dados, err := os.ReadFile(filepath.Join(proj, "dist", "copia.js"))
	if err != nil || !bytes.Equal(dados, conteudo) {
		t.Error("conteúdo alterado pela varredura")
	}
}

func TestVarrerErros(t *testing.T) {
	if _, err := Varrer(nil, OpcoesPadrao()); err == nil {
		t.Error("sem pastas deveria dar erro")
	}
	if _, err := Varrer([]string{filepath.Join(t.TempDir(), "nao-existe")}, OpcoesPadrao()); err == nil {
		t.Error("pasta inexistente deveria dar erro")
	}
	arquivo := filepath.Join(t.TempDir(), "solto.txt")
	if err := os.WriteFile(arquivo, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Varrer([]string{arquivo}, OpcoesPadrao()); err == nil {
		t.Error("arquivo no lugar de pasta deveria dar erro")
	}
}

func TestGraficoByteAByte(t *testing.T) {
	gerado := GerarGrafico()
	arquivo, err := os.ReadFile(filepath.Join("assets", "grafico.svg"))
	if err != nil {
		t.Fatalf("assets/grafico.svg: %v", err)
	}
	if gerado != string(arquivo) {
		t.Error("assets/grafico.svg difere do gráfico gerado pelo código (rode bin/ara419 grafico)")
	}
	if GerarGrafico() != gerado {
		t.Error("gráfico deve ser determinístico")
	}
	for _, trecho := range []string{"ARA 419", "1.100,0 MiB", "artefato de build", "502,0 MiB", "nunca apaga"} {
		if !strings.Contains(gerado, trecho) {
			t.Errorf("gráfico deveria conter %q", trecho)
		}
	}
}

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	NovoHandler().ServeHTTP(rec, req)
	return rec
}

func TestAPI(t *testing.T) {
	// Página da adega.
	rec := pedir(t, http.MethodGet, "/", "")
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{"ARA 419", "nicho", "garrafa", "termometro", "lampiao", "etiqueta", "poeira"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página deveria conter %q", trecho)
		}
	}
	for _, proibido := range []string{"http://cdn", "https://cdn", "fonts.googleapis"} {
		if strings.Contains(pagina, proibido) {
			t.Errorf("página não pode usar CDN (%q)", proibido)
		}
	}

	// Health e demo.
	rec = pedir(t, http.MethodGet, "/api/health", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Errorf("GET /api/health = %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, http.MethodGet, "/api/demo", "")
	if rec.Code != 200 {
		t.Fatalf("GET /api/demo = %d", rec.Code)
	}
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if rel.TotalBytes != 1153433600 || rel.IndicePoeira != 75 {
		t.Errorf("demo via API: bytes=%d poeira=%d, want 1153433600 e 75", rel.TotalBytes, rel.IndicePoeira)
	}

	// Gráfico via API idêntico ao gerado.
	rec = pedir(t, http.MethodGet, "/api/grafico.svg", "")
	if rec.Code != 200 || rec.Body.String() != GerarGrafico() {
		t.Errorf("GET /api/grafico.svg = %d, corpo difere do gerado", rec.Code)
	}

	// Scan válido sobre pasta temporária.
	pasta := t.TempDir()
	if err := os.WriteFile(filepath.Join(pasta, "cache.bin"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	corpo, _ := json.Marshal(map[string]any{"pastas": []string{pasta}})
	rec = pedir(t, http.MethodPost, "/api/scan", string(corpo))
	if rec.Code != 200 {
		t.Fatalf("POST /api/scan = %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if rel.TotalArquivos != 1 || rel.TotalBytes != 3 {
		t.Errorf("scan: arquivos=%d bytes=%d, want 1 e 3", rel.TotalArquivos, rel.TotalBytes)
	}

	// 400: JSON inválido, sem pastas, pasta inexistente, limites ruins, campo extra.
	for nome, corpo := range map[string]string{
		"json quebrado":    "{",
		"sem pastas":       `{"pastas":[]}`,
		"pasta fantasma":   `{"pastas":["/nao/existe/mesmo-419"]}`,
		"dias negativo":    `{"pastas":["` + pasta + `"],"diasVelho":-3}`,
		"gigante zero-neg": `{"pastas":["` + pasta + `"],"giganteMiB":-1}`,
		"campo extra":      `{"pastas":["` + pasta + `"],"apagar":true}`,
	} {
		rec = pedir(t, http.MethodPost, "/api/scan", corpo)
		if rec.Code != 400 {
			t.Errorf("scan %s = %d, want 400 (%s)", nome, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"erro"`) {
			t.Errorf("scan %s deveria trazer erro JSON: %s", nome, rec.Body.String())
		}
	}

	// 404 e 405.
	if rec = pedir(t, http.MethodGet, "/adega-secreta", ""); rec.Code != 404 {
		t.Errorf("GET rota desconhecida = %d, want 404", rec.Code)
	}
	if rec = pedir(t, http.MethodPost, "/api/demo", ""); rec.Code != 405 {
		t.Errorf("POST /api/demo = %d, want 405", rec.Code)
	}
	if rec = pedir(t, http.MethodGet, "/api/scan", ""); rec.Code != 405 {
		t.Errorf("GET /api/scan = %d, want 405", rec.Code)
	}
	if rec = pedir(t, http.MethodDelete, "/", ""); rec.Code != 405 {
		t.Errorf("DELETE / = %d, want 405", rec.Code)
	}
}
