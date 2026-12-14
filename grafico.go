package main

import (
	"fmt"
	"html"
	"strings"
)

// GerarGrafico desenha, de forma determinística, o peso por tipo da adega
// do exemplo embutido: barras-garrafa sobre a parede de tijolos.
func GerarGrafico() string {
	rel := RelatorioDemo()
	const largura, altura = 820, 460
	const margemEsq, margemDir = 210, 90
	larguraBarraMax := float64(largura - margemEsq - margemDir)
	var maxBytes int64
	for _, g := range rel.PorTipo {
		if g.Bytes > maxBytes {
			maxBytes = g.Bytes
		}
	}

	cores := []string{"#7a2e2e", "#2e5d3a", "#b07d2b", "#4a3b63", "#8a5a33", "#38606b", "#6b7a2e", "#555049"}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Peso por tipo na adega do exemplo">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#2b1d16"/>` + "\n")
	// Fileiras de tijolo ao fundo.
	for linha := 0; linha < 12; linha++ {
		y := linha * 40
		desloc := 0
		if linha%2 == 1 {
			desloc = -45
		}
		for x := desloc; x < largura; x += 90 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="86" height="36" rx="3" fill="#3a271c" stroke="#241811" stroke-width="2"/>`+"\n", x+2, y+2)
		}
	}
	b.WriteString(`<rect x="24" y="20" width="772" height="420" rx="10" fill="#f3e6cf" opacity="0.96"/>` + "\n")
	b.WriteString(`<text x="48" y="58" font-family="Georgia, 'Times New Roman', serif" font-size="25" font-weight="bold" fill="#3a2415">ARA 419 · Adega — peso por tipo</text>` + "\n")
	fmt.Fprintf(&b, `<text x="48" y="84" font-family="Georgia, serif" font-size="14" fill="#6b4a2f">Exemplo embutido: %d garrafas, %s no total, índice de poeira %d/100</text>`+"\n",
		rel.TotalArquivos, rel.TotalMiB, rel.IndicePoeira)

	y := 112
	for i, g := range rel.PorTipo {
		larguraBarra := 0.0
		if maxBytes > 0 {
			larguraBarra = larguraBarraMax * float64(g.Bytes) / float64(maxBytes)
		}
		cor := cores[i%len(cores)]
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" font-family="Georgia, serif" font-size="14" fill="#3a2415">%s</text>`+"\n",
			margemEsq-12, y+17, html.EscapeString(g.Nome))
		// Corpo da garrafa deitada + gargalo + rolha.
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="22" rx="10" fill="%s"/>`+"\n", margemEsq, y, larguraBarra, cor)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="16" height="10" rx="4" fill="%s"/>`+"\n", float64(margemEsq)+larguraBarra-2, y+6, cor)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="7" height="10" rx="2" fill="#c9a15f"/>`+"\n", float64(margemEsq)+larguraBarra+13, y+6)
		// Etiqueta de safra no corpo.
		if larguraBarra > 70 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="54" height="14" rx="2" fill="#f7efdb"/>`+"\n", margemEsq+14, y+4)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="'Courier New', monospace" font-size="10" fill="#5a3d22">%d itens</text>`+"\n", margemEsq+19, y+15, g.Quantidade)
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="'Courier New', monospace" font-size="13" fill="#3a2415">%s</text>`+"\n",
			float64(margemEsq)+larguraBarra+28, y+16, FormatarMiB(g.Bytes))
		y += 38
	}
	fmt.Fprintf(&b, `<text x="48" y="428" font-family="Georgia, serif" font-size="12.5" fill="#6b4a2f">Velhos (&gt; %d dias): %s · Duplicados por hash: %s além da 1ª cópia · Somente leitura, nunca apaga</text>`+"\n",
		rel.DiasVelho, FormatarMiB(rel.VelhosBytes), FormatarMiB(rel.DesperdicioBytes))
	b.WriteString("</svg>\n")
	return b.String()
}
