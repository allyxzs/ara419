# ARA 419 · Adega

![Demonstração do ARA 419 Adega](assets/demo.gif)

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 419 Adega: garrafa deitada num nicho de tijolos" width="140">
</p>

## O que envelhece na adega, pesado sem abrir a garrafa

A **Adega** é um auditor local de cache e artefatos de build, escrito em Go
usando somente a biblioteca padrão. Você informa as pastas — `node_modules`,
`.cache`, `target`, `dist`, `.venv` e companhia — e ela desce com o lampião
aceso pesando cada garrafa: tamanho, idade e quantidade **por tipo** e **por
projeto**, os itens velhos, os gigantes, os duplicados confirmados por hash
SHA-256 e uma sugestão de retenção escrita a giz. Ela **nunca apaga nada**:
mede, aponta e sugere; quem decide e remove é você, manualmente.

Faz parte da família **ARA 4xx** — ferramentas de desenvolvimento locais e
privadas, especialistas que rodam na sua máquina sem mandar código para a
nuvem.

![A parede de nichos da Adega](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## A interface: uma adega de vinhos

A página local não é um painel genérico: é a **parede de tijolos da adega**
sob uma viga de madeira, iluminada pela luz quente de um **lampião** pendurado
que tremula devagar. Cada projeto ganha uma **prateleira** com tabuleta de
madeira, e os itens mais pesados deitam em **nichos em arco** como garrafas:
rolha, gargalo, corpo de vidro verde, âmbar, rubi, palha ou ardósia conforme
o tipo, e uma **etiqueta de safra** com idade e tamanho. Quanto mais velha a
garrafa, mais **poeira** cobre o vidro. Duplicados por hash levam um carimbo
`DUPLICADA`. Na parede, um **termômetro** marca o índice de poeira (a fração
do peso acima do limite de idade) e um **quadro de giz** anota os totais e as
sugestões de retenção. As pastas para inspecionar são escritas numa folha
sobre a **caixa de madeira** de controles. Tipografia serifada com mono nas
etiquetas, só pilhas do sistema — nenhum CDN, fonte ou imagem externa.

## Privacidade, sem letra miúda

- **100% local.** Nenhuma requisição externa, nenhuma telemetria. O servidor
  web escuta exclusivamente em `127.0.0.1:4190`.
- **Somente leitura, nunca apaga.** A varredura lê metadados (tamanho e data)
  e, apenas para confirmar duplicados entre arquivos de mesmo tamanho, o
  conteúdo para o hash SHA-256. Nada é apagado, movido, truncado ou alterado —
  retenção é só sugestão em texto.
- **Links simbólicos não são seguidos.** Eles são contados como ignorados,
  junto com arquivos sem permissão de leitura.
- **Sem dependências próprias.** O `go.mod` não declara nenhum módulo externo.

## Como rodar

Requer Go 1.22 ou mais novo. Sem instalar nada:

```sh
./bin/ara419 demo                    # exemplo embutido determinístico (não lê o disco)
./bin/ara419 demo --json             # o mesmo relatório em JSON
./bin/ara419 scan ~/projetos ~/.cache          # varre as pastas informadas
./bin/ara419 scan ~/projetos --dias 90 --gigante-mib 20 --json
./bin/ara419 serve                   # interface em http://127.0.0.1:4190
./bin/ara419 grafico                 # regenera assets/grafico.svg
./bin/ara419 help
```

Ou pelos atalhos do `Makefile`: `make test`, `make demo`, `make grafico`,
`make serve`.

Cada pasta informada é um **projeto** (o nome é o da pasta; nomes repetidos
ganham sufixo `(2)`, `(3)`…). O **tipo** de cada arquivo vem dos segmentos do
caminho — `__pycache__`/`.pytest_cache` viram *cache Python*, `.venv` vira
*ambiente virtual*, `.cache` vira *cache* (mesmo dentro de `node_modules`),
`node_modules` vira *dependências JS*, `vendor`, `target`/`build`/`dist`
viram *artefato de build*, `tmp` vira *temporário*, `logs` vira *log* — e, em
último caso, da extensão (compactado, binário, pacote/instalador, arquivo).

## Valores-âncora do exemplo embutido

O `demo` usa uma árvore sintética de 4 projetos e 16 arquivos, com datas
fixas em relação a 14/12/2026 — a saída é idêntica em qualquer máquina, sem
depender do disco real:

| Medida | Valor |
|---|---|
| Total | 16 arquivos · 1.100,0 MiB (1.153.433.600 bytes) |
| Índice de poeira | 75/100 |
| Velhos (> 180 dias) | 10 itens · 822,0 MiB |
| Gigantes (≥ 50 MiB) | 9 itens · 1.010,0 MiB |
| Duplicados por hash | 2 grupos · 4 arquivos · 200,0 MiB além da 1ª cópia |
| Safra mais velha / garrafa mais pesada | 720 dias · 300,0 MiB (`dados-etl/.venv/...`) |
| Por tipo | artefato de build 502,0 MiB · ambiente virtual 300,0 MiB · cache 170,0 MiB · dependências JS 100,0 MiB · vendor 20,0 MiB · temporário 5,0 MiB · cache Python 2,0 MiB · log 1,0 MiB |
| Por projeto | dados-etl 347,0 MiB · app-movel 310,0 MiB · api-pagamentos 280,0 MiB · loja-web 163,0 MiB |

Idade exatamente no limite (180 dias) ainda não é "velho"; tamanho exatamente
no limite (50 MiB) já é "gigante". Arquivos com data no futuro contam idade 0.

## API JSON local

| Rota | Método | Resposta |
|---|---|---|
| `/` | GET | a adega (HTML) |
| `/api/health` | GET | `{"status":"ok", ...}` |
| `/api/demo` | GET | relatório do exemplo embutido |
| `/api/scan` | POST | `{"pastas":[...], "diasVelho":180, "giganteMiB":50}` → relatório |
| `/api/grafico.svg` | GET | o gráfico SVG gerado pelo código |

Erros seguem o contrato: **400** para JSON inválido, lista de pastas vazia,
pasta inexistente ou limites fora da faixa; **404** para rota desconhecida;
**405** para método errado na rota certa — sempre com `{"erro": "..."}`.

O relatório traz totais, índice de poeira, agregados por tipo e por projeto,
os 20 mais velhos, os 20 maiores, os grupos duplicados com caminhos, os 50
itens mais pesados para os nichos (com `itensTruncados` quando há mais) e as
sugestões de retenção.

## Retenção sugerida

As sugestões são geradas a partir dos números da própria varredura, por
exemplo: revisar manualmente o peso acima do limite de idade, conferir as
cópias duplicadas além da primeira, tratar cache com mais de 90 dias como
retenção curta e confirmar se cada gigante ainda tem dono. É texto no quadro
de giz — a Adega não executa remoção nenhuma, nem oferece botão para isso.

## Limitações

- A idade vem da data de modificação do arquivo; tocar num arquivo velho o
  "rejuvenesce" aos olhos da Adega.
- Duplicados são confirmados por SHA-256 apenas entre arquivos de mesmo
  tamanho e tamanho maior que zero; arquivos vazios duplicados não são
  apontados, e hashear muitos arquivos grandes iguais pode demorar.
- O tipo é heurística por caminho/extensão: uma pasta chamada `build` com
  código-fonte dentro será contada como artefato de build.
- Os nichos e as listas mostram os itens mais pesados/velhos (50/20), embora
  os totais e agregados cubram a varredura inteira.
- Sem histórico entre varreduras: cada inspeção é uma foto do momento.

## Testes

```sh
go test ./...
```

Os testes cobrem os valores-âncora do demo, agregados por tipo/projeto,
classificação de caminhos, formatação pt-BR, limites estritos, varredura real
em pasta temporária (duplicado por hash, link simbólico ignorado, arquivos
intactos depois), erros de varredura, o gráfico byte a byte contra
`assets/grafico.svg` e a API completa (200/400/404/405).

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
