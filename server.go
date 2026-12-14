package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type pedidoScan struct {
	Pastas     []string `json:"pastas"`
	DiasVelho  int64    `json:"diasVelho"`
	GiganteMiB int64    `json:"giganteMiB"`
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]any{"erro": mensagem})
}

func metodoNaoPermitido(w http.ResponseWriter, permitidos string) {
	w.Header().Set("Allow", permitidos)
	erroJSON(w, http.StatusMethodNotAllowed, "método não permitido; use "+permitidos)
}

// NovoHandler monta as rotas da Adega. O servidor só escuta em 127.0.0.1
// (ver main.go): varrer pastas locais é assunto da própria máquina.
func NovoHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			if r.Method != http.MethodGet {
				metodoNaoPermitido(w, "GET")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, PaginaHTML())
		case "/api/health":
			if r.Method != http.MethodGet {
				metodoNaoPermitido(w, "GET")
				return
			}
			escreverJSON(w, http.StatusOK, map[string]any{
				"status": "ok", "projeto": "ARA 419 Adega",
				"somenteLeitura": true, "nuncaApaga": true,
			})
		case "/api/demo":
			if r.Method != http.MethodGet {
				metodoNaoPermitido(w, "GET")
				return
			}
			escreverJSON(w, http.StatusOK, RelatorioDemo())
		case "/api/grafico.svg":
			if r.Method != http.MethodGet {
				metodoNaoPermitido(w, "GET")
				return
			}
			w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
			_, _ = io.WriteString(w, GerarGrafico())
		case "/api/scan":
			if r.Method != http.MethodPost {
				metodoNaoPermitido(w, "POST")
				return
			}
			tratarScan(w, r)
		default:
			erroJSON(w, http.StatusNotFound, fmt.Sprintf("rota %q não existe na adega", r.URL.Path))
		}
	})
}

func tratarScan(w http.ResponseWriter, r *http.Request) {
	corpo := http.MaxBytesReader(w, r.Body, 64*1024)
	dec := json.NewDecoder(corpo)
	dec.DisallowUnknownFields()
	var pedido pedidoScan
	if err := dec.Decode(&pedido); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	pastas := make([]string, 0, len(pedido.Pastas))
	for _, p := range pedido.Pastas {
		p = strings.TrimSpace(p)
		if p != "" {
			if len(p) > 4096 {
				erroJSON(w, http.StatusBadRequest, "caminho longo demais")
				return
			}
			pastas = append(pastas, p)
		}
	}
	if len(pastas) == 0 {
		erroJSON(w, http.StatusBadRequest, "informe ao menos uma pasta em \"pastas\"")
		return
	}
	if len(pastas) > 32 {
		erroJSON(w, http.StatusBadRequest, "no máximo 32 pastas por varredura")
		return
	}
	op := OpcoesPadrao()
	if pedido.DiasVelho != 0 {
		if pedido.DiasVelho < 1 || pedido.DiasVelho > 36500 {
			erroJSON(w, http.StatusBadRequest, "diasVelho deve ficar entre 1 e 36500")
			return
		}
		op.DiasVelho = pedido.DiasVelho
	}
	if pedido.GiganteMiB != 0 {
		if pedido.GiganteMiB < 1 || pedido.GiganteMiB > 1048576 {
			erroJSON(w, http.StatusBadRequest, "giganteMiB deve ficar entre 1 e 1048576")
			return
		}
		op.GiganteMiB = pedido.GiganteMiB
	}
	rel, err := Varrer(pastas, op)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, rel)
}
