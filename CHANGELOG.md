# Changelog

## 1.0.0 — 2026-12-14

- Lançamento do ARA 419 Adega: auditor local de cache e artefatos de build
  em Go (somente biblioteca padrão), 100% local e somente leitura — nunca
  apaga, move ou altera arquivo nenhum.
- CLI `bin/ara419` com `demo` (árvore sintética determinística, datas fixas,
  sem ler o disco), `scan <pastas...>` com `--json`, `--dias` e
  `--gigante-mib`, `serve` em `127.0.0.1:4190`, `grafico` e `help`.
- Medição de tamanho, idade e quantidade por tipo e por projeto; itens
  velhos, gigantes, duplicados por hash SHA-256 e sugestões de retenção.
- Interface de adega de vinhos: parede de tijolos, nichos em arco com
  garrafas deitadas e etiquetas de safra, poeira proporcional à idade,
  termômetro de poeira, quadro de giz e luz quente de lampião — sem CDN.
- API JSON com contrato 200/400/404/405 e gráfico SVG gerado pelo código,
  conferido byte a byte nos testes e no CI.
