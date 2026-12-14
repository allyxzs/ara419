package main

// PaginaHTML é a adega: parede de tijolos, nichos em arco com garrafas
// deitadas, etiquetas de safra, termômetro de poeira e luz de lampião.
// Sem CDN, sem fonte externa — só pilhas do sistema.
func PaginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 419 · Adega — auditor local de cache</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; color: #f0e2c8;
    font-family: Georgia, "Times New Roman", serif;
    background:
      radial-gradient(ellipse 720px 460px at 82% 6%, rgba(255,176,72,.34), rgba(255,176,72,0) 62%),
      radial-gradient(ellipse 900px 700px at 12% 110%, rgba(120,52,28,.35), rgba(0,0,0,0) 60%),
      #241610;
    min-height: 100vh;
  }
  /* Parede de tijolos */
  .parede {
    max-width: 1180px; margin: 0 auto; padding: 26px 22px 54px;
    background:
      linear-gradient(rgba(36,20,12,.30), rgba(36,20,12,.55)),
      repeating-linear-gradient(0deg, transparent 0 34px, rgba(18,9,5,.85) 34px 38px),
      repeating-linear-gradient(90deg, transparent 0 86px, rgba(18,9,5,.7) 86px 90px),
      repeating-linear-gradient(90deg, #5d3423 0 44px, #6b3d27 44px 88px, #53301f 88px 132px);
    background-color: #4c2b1b;
    border-left: 14px solid #2e1a0f; border-right: 14px solid #2e1a0f;
    box-shadow: inset 0 0 120px rgba(0,0,0,.75);
    min-height: 100vh;
  }
  .viga {
    height: 26px; margin: 0 -22px 18px;
    background: repeating-linear-gradient(90deg, #3d2513 0 130px, #452a16 130px 260px);
    border-top: 3px solid #201206; border-bottom: 5px solid #201206;
    box-shadow: 0 8px 14px rgba(0,0,0,.55);
  }
  .topo { display: flex; gap: 22px; align-items: flex-start; flex-wrap: wrap; }
  .placa {
    background: linear-gradient(180deg, #6e4525, #57351b);
    border: 3px solid #2e1a0c; border-radius: 6px;
    padding: 14px 22px 12px; box-shadow: 0 10px 22px rgba(0,0,0,.6), inset 0 1px 0 rgba(255,220,160,.35);
    transform: rotate(-.6deg);
  }
  .placa h1 { margin: 0; font-size: 34px; letter-spacing: .04em; color: #ffe9bd; text-shadow: 0 2px 0 #2e1a0c; }
  .placa p { margin: 4px 0 0; font-style: italic; color: #f3d9a4; font-size: 16px; }
  .placa .selo { font-family: "Courier New", monospace; font-size: 12px; color: #d9b878; margin-top: 7px; }

  /* Lampião */
  .lampiao { margin-left: auto; text-align: center; width: 92px; }
  .lampiao .corda { width: 3px; height: 34px; background: #17100a; margin: 0 auto; }
  .lampiao .vidro {
    width: 58px; height: 76px; margin: 0 auto; position: relative;
    background: radial-gradient(ellipse at 50% 62%, #fff3c4 0 18%, #ffc95e 42%, #b85f16 78%, #6e3408 100%);
    border: 4px solid #1c1108; border-radius: 18px 18px 12px 12px;
    box-shadow: 0 0 54px 20px rgba(255,170,60,.42);
    animation: tremular 3.4s ease-in-out infinite;
  }
  .lampiao .chama {
    position: absolute; left: 50%; bottom: 16px; width: 13px; height: 26px;
    transform: translateX(-50%); border-radius: 50% 50% 50% 50% / 62% 62% 38% 38%;
    background: radial-gradient(ellipse at 50% 78%, #fffbe8, #ffd35e 55%, #e07b12);
  }
  .lampiao .base { width: 70px; height: 12px; margin: -2px auto 0; background: #1c1108; border-radius: 4px; }
  @keyframes tremular { 0%,100% { filter: brightness(1); } 38% { filter: brightness(1.09); } 57% { filter: brightness(.94); } 76% { filter: brightness(1.05); } }

  /* Termômetro de parede */
  .termometro {
    width: 118px; background: linear-gradient(180deg, #e8d9b8, #d8c49a);
    border: 4px solid #3a2412; border-radius: 10px; padding: 10px 8px 8px;
    color: #432a14; text-align: center; box-shadow: 0 10px 20px rgba(0,0,0,.55);
    transform: rotate(.8deg);
  }
  .termometro .rotulo { font-size: 11px; letter-spacing: .14em; text-transform: uppercase; font-weight: bold; }
  .termometro .tubo {
    width: 20px; height: 168px; margin: 8px auto 2px; position: relative;
    background: #fbf4df; border: 2px solid #7a5a33; border-radius: 12px; overflow: hidden;
  }
  .termometro .mercurio {
    position: absolute; left: 0; right: 0; bottom: 0; height: 0%;
    background: linear-gradient(180deg, #c9402e, #8e1f14);
    transition: height .9s ease;
  }
  .termometro .bulbo {
    width: 38px; height: 38px; margin: -4px auto 4px; border-radius: 50%;
    background: radial-gradient(circle at 36% 32%, #e88a72, #a52a18 68%);
    border: 2px solid #7a5a33;
  }
  .termometro .valor { font-family: "Courier New", monospace; font-weight: bold; font-size: 17px; }
  .termometro .nota { font-size: 11px; font-style: italic; }

  /* Quadro de giz */
  .quadro {
    flex: 1 1 430px; min-width: 300px;
    background: linear-gradient(160deg, #26332b, #1c2821);
    border: 10px solid #4a2f17; border-radius: 4px;
    padding: 14px 20px 12px; color: #e9f0e2;
    box-shadow: 0 12px 24px rgba(0,0,0,.6), inset 0 0 46px rgba(0,0,0,.5);
    font-family: "Segoe Print", "Bradley Hand", Georgia, serif;
  }
  .quadro h2 { margin: 0 0 6px; font-size: 19px; font-weight: normal; border-bottom: 1px dashed rgba(233,240,226,.5); padding-bottom: 5px; }
  .quadro .linha { display: flex; justify-content: space-between; gap: 14px; font-size: 15.5px; padding: 2.5px 0; }
  .quadro .linha b { font-family: "Courier New", monospace; font-weight: bold; }
  .quadro ul { margin: 8px 0 2px; padding-left: 18px; font-size: 13.5px; line-height: 1.45; color: #f5e9b8; }
  .quadro .fonte { font-size: 12.5px; color: #b9cdb2; font-style: italic; margin-top: 7px; word-break: break-all; }

  /* Caixa de madeira com os controles */
  .caixa {
    margin: 22px 0 6px; padding: 16px 20px;
    background:
      repeating-linear-gradient(0deg, rgba(0,0,0,.16) 0 3px, transparent 3px 46px),
      linear-gradient(180deg, #7a5228, #65421e);
    border: 4px solid #38220e; border-radius: 6px;
    box-shadow: 0 14px 26px rgba(0,0,0,.6);
  }
  .caixa label { display: block; font-size: 15px; color: #ffe9bd; margin-bottom: 7px; }
  .caixa textarea {
    width: 100%; min-height: 58px; resize: vertical;
    background: #f6ecd2; color: #3a2410; border: 2px inset #8a683c; border-radius: 3px;
    font-family: "Courier New", monospace; font-size: 14px; padding: 9px 11px;
  }
  .caixa .controles { display: flex; gap: 12px; flex-wrap: wrap; align-items: end; margin-top: 11px; }
  .caixa .campo label { font-size: 13px; margin-bottom: 4px; }
  .caixa input[type=number] {
    width: 104px; background: #f6ecd2; color: #3a2410; border: 2px inset #8a683c;
    border-radius: 3px; font-family: "Courier New", monospace; font-size: 14px; padding: 7px 9px;
  }
  .caixa button {
    font-family: Georgia, serif; font-size: 15.5px; cursor: pointer;
    background: linear-gradient(180deg, #8e2f24, #6d2016); color: #ffe9bd;
    border: 2px solid #38120b; border-radius: 5px; padding: 9px 18px;
    box-shadow: 0 4px 0 #38120b, 0 8px 14px rgba(0,0,0,.45);
  }
  .caixa button:active { transform: translateY(3px); box-shadow: 0 1px 0 #38120b; }
  .caixa button.secundario { background: linear-gradient(180deg, #4c5d3a, #39482a); border-color: #1d2812; box-shadow: 0 4px 0 #1d2812, 0 8px 14px rgba(0,0,0,.45); }
  .caixa .aviso { font-size: 13px; font-style: italic; color: #f3d9a4; margin: 10px 0 0; }
  .caixa .estado { font-family: "Courier New", monospace; font-size: 13px; color: #ffe9bd; min-height: 17px; margin-top: 6px; }

  /* Prateleiras e nichos */
  .prateleira { margin-top: 30px; }
  .prateleira .tabuleta {
    display: inline-block; transform: rotate(-.5deg);
    background: linear-gradient(180deg, #7c5527, #5f3f1a);
    border: 3px solid #2e1a0c; border-radius: 4px; padding: 6px 16px;
    color: #ffe9bd; font-size: 19px; box-shadow: 0 7px 14px rgba(0,0,0,.55);
  }
  .prateleira .tabuleta small { font-family: "Courier New", monospace; font-size: 13px; color: #f3d9a4; margin-left: 10px; }
  .nichos {
    display: grid; grid-template-columns: repeat(auto-fill, minmax(252px, 1fr)); gap: 16px;
    margin-top: 14px; padding: 18px 16px 12px;
    background: rgba(20,11,6,.42); border-radius: 8px;
    box-shadow: inset 0 10px 28px rgba(0,0,0,.65);
  }
  .nicho {
    position: relative; min-height: 118px; padding: 26px 12px 10px;
    background:
      radial-gradient(ellipse 130% 92% at 50% 8%, rgba(255,190,100,.13), rgba(0,0,0,0) 55%),
      linear-gradient(180deg, #1d1109, #2b190d 78%);
    border: 5px solid #6b3d27; border-bottom-width: 9px;
    border-radius: 118px 118px 8px 8px;
    box-shadow: inset 0 16px 26px rgba(0,0,0,.85), 0 6px 12px rgba(0,0,0,.5);
  }
  .nicho .vazio { text-align: center; font-style: italic; color: #c8a878; padding-top: 30px; font-size: 14px; }

  /* Garrafa deitada */
  .garrafa { display: flex; align-items: center; margin-top: 26px; filter: drop-shadow(0 7px 5px rgba(0,0,0,.65)); }
  .garrafa .rolha { width: 13px; height: 17px; background: linear-gradient(180deg, #d8b078, #b98d4e); border-radius: 3px 0 0 3px; border: 1px solid #7a5a2c; flex: none; }
  .garrafa .gargalo { width: 34px; height: 19px; flex: none; clip-path: polygon(0 22%, 100% 0, 100% 100%, 0 78%); }
  .garrafa .corpo {
    flex: 1; height: 52px; position: relative; border-radius: 9px 14px 14px 9px;
    box-shadow: inset 0 9px 11px rgba(255,240,200,.28), inset 0 -13px 15px rgba(0,0,0,.55);
    overflow: hidden;
  }
  .garrafa .poeira {
    position: absolute; inset: 0; pointer-events: none;
    background:
      radial-gradient(ellipse 70% 46% at 30% 8%, rgba(232,220,196,.95), rgba(232,220,196,0) 70%),
      radial-gradient(ellipse 52% 40% at 74% 4%, rgba(232,220,196,.9), rgba(232,220,196,0) 70%),
      linear-gradient(180deg, rgba(232,220,196,.85), rgba(232,220,196,0) 52%);
  }
  .garrafa .etiqueta {
    position: absolute; left: 16px; top: 7px; right: 12px; height: 38px;
    background: linear-gradient(180deg, #f7efdb, #ead9b4);
    border: 1px solid #b3945c; border-radius: 2px; color: #4a2f14;
    padding: 3px 8px; overflow: hidden; transform: rotate(-.7deg);
  }
  .garrafa .etiqueta .safra { font-family: "Courier New", monospace; font-weight: bold; font-size: 13.5px; white-space: nowrap; }
  .garrafa .etiqueta .tipo { font-size: 11.5px; font-style: italic; white-space: nowrap; text-overflow: ellipsis; overflow: hidden; }
  .nicho .caminho {
    margin-top: 9px; font-family: "Courier New", monospace; font-size: 11px;
    color: #d9bd8a; word-break: break-all; line-height: 1.35;
  }
  .nicho .selo-dup {
    position: absolute; top: 12px; right: 16px; transform: rotate(9deg);
    border: 2px solid #d96a4a; color: #ffb59d; border-radius: 3px;
    font-family: "Courier New", monospace; font-size: 10.5px; padding: 1px 6px;
    background: rgba(60,16,8,.55); letter-spacing: .08em;
  }
  .vidro-verde .corpo, .vidro-verde .gargalo { background: linear-gradient(180deg, #3d6b45, #1e3d26 58%, #12261a); }
  .vidro-ambar .corpo, .vidro-ambar .gargalo { background: linear-gradient(180deg, #a96a24, #6e3f0e 58%, #452607); }
  .vidro-rubi .corpo, .vidro-rubi .gargalo { background: linear-gradient(180deg, #7e2c33, #4c161d 58%, #2c0c11); }
  .vidro-palha .corpo, .vidro-palha .gargalo { background: linear-gradient(180deg, #b8a24e, #7d6c26 58%, #4f4313); }
  .vidro-ardosia .corpo, .vidro-ardosia .gargalo { background: linear-gradient(180deg, #4c5d66, #2c3a41 58%, #182227); }

  .rodape {
    margin-top: 38px; padding-top: 14px; border-top: 2px dashed rgba(240,226,200,.35);
    font-size: 13.5px; font-style: italic; color: #d9bd8a; line-height: 1.55;
  }
  .rodape code { font-family: "Courier New", monospace; font-style: normal; }
  @media (max-width: 640px) {
    .placa h1 { font-size: 26px; }
    .lampiao { display: none; }
  }
</style>
</head>
<body>
<div class="parede">
  <div class="viga"></div>
  <div class="topo">
    <div class="placa">
      <h1>ARA 419 · Adega</h1>
      <p>O que envelhece na adega, pesado sem abrir a garrafa</p>
      <div class="selo">AUDITOR LOCAL DE CACHE · SOMENTE LEITURA · NUNCA APAGA</div>
    </div>
    <div class="lampiao" aria-hidden="true">
      <div class="corda"></div>
      <div class="vidro"><div class="chama"></div></div>
      <div class="base"></div>
    </div>
    <div class="termometro" title="Fração do peso total com idade acima do limite de velho">
      <div class="rotulo">Poeira</div>
      <div class="tubo"><div class="mercurio" id="mercurio"></div></div>
      <div class="bulbo"></div>
      <div class="valor" id="poeira-valor">–</div>
      <div class="nota">índice de poeira</div>
    </div>
  </div>

  <div class="topo" style="margin-top:20px">
    <section class="quadro" aria-label="Totais escritos a giz">
      <h2>Livro da adega, a giz</h2>
      <div id="totais"></div>
      <ul id="sugestoes"></ul>
      <div class="fonte" id="fonte"></div>
    </section>
  </div>

  <section class="caixa" aria-label="Pastas para inspecionar">
    <label for="pastas">Pastas de cache/build para inspecionar (uma por linha, caminhos desta máquina):</label>
    <textarea id="pastas" placeholder="/home/voce/projetos&#10;/home/voce/.cache"></textarea>
    <div class="controles">
      <div class="campo">
        <label for="dias">Velho após (dias)</label>
        <input type="number" id="dias" value="180" min="1" max="36500">
      </div>
      <div class="campo">
        <label for="gigante">Gigante a partir de (MiB)</label>
        <input type="number" id="gigante" value="50" min="1" max="1048576">
      </div>
      <button id="inspecionar" type="button">Inspecionar a adega</button>
      <button id="demo" type="button" class="secundario">Ver a safra de exemplo</button>
    </div>
    <p class="aviso">A inspeção só lê metadados e, para confirmar duplicados, o hash SHA-256 de arquivos de mesmo tamanho. Nada é apagado, movido ou alterado — retenção aqui é só sugestão escrita a giz.</p>
    <div class="estado" id="estado"></div>
  </section>

  <main id="prateleiras"></main>

  <footer class="rodape">
    Cada garrafa deitada é um dos itens mais pesados da varredura; a etiqueta de safra traz idade e tamanho,
    e a poeira sobre o vidro cresce com a idade. Carimbo <b>DUPLICADA</b> marca itens cujo hash se repete.
    API local: <code>GET /api/demo</code>, <code>POST /api/scan</code>, <code>GET /api/health</code> — tudo em 127.0.0.1, sem rede externa.
  </footer>
</div>

<script>
"use strict";
var CORES = {
  "cache": "vidro-verde", "cache Python": "vidro-verde",
  "artefato de build": "vidro-ambar", "dependências JS": "vidro-rubi",
  "ambiente virtual": "vidro-palha", "vendor": "vidro-ardosia"
};
function el(tag, classe, texto) {
  var e = document.createElement(tag);
  if (classe) e.className = classe;
  if (texto !== undefined) e.textContent = texto;
  return e;
}
function linhaGiz(rotulo, valor) {
  var l = el("div", "linha");
  l.appendChild(el("span", "", rotulo));
  l.appendChild(el("b", "", valor));
  return l;
}
function formatarMiB(bytes) {
  var mib = bytes / 1048576;
  return mib.toFixed(1).replace(".", ",") + " MiB";
}
function desenhar(rel) {
  document.getElementById("mercurio").style.height = rel.indicePoeira + "%";
  document.getElementById("poeira-valor").textContent = rel.indicePoeira + "/100";

  var totais = document.getElementById("totais");
  totais.textContent = "";
  totais.appendChild(linhaGiz("Garrafas na adega", rel.totalArquivos + " arquivos · " + rel.totalMiB));
  totais.appendChild(linhaGiz("Velhas (> " + rel.diasVelho + " dias)", rel.velhosQuantidade + " itens · " + formatarMiB(rel.velhosBytes)));
  totais.appendChild(linhaGiz("Gigantes (≥ " + rel.giganteMiB + " MiB)", rel.gigantesQuantidade + " itens · " + formatarMiB(rel.gigantesBytes)));
  totais.appendChild(linhaGiz("Duplicadas por hash", rel.gruposDuplicados + " grupo(s) · " + formatarMiB(rel.desperdicioBytes) + " além da 1ª cópia"));
  if (rel.maisVelhos.length) {
    var v = rel.maisVelhos[0];
    totais.appendChild(linhaGiz("Safra mais velha", v.idadeDias + " dias · " + v.tamanhoFormatado));
  }
  if (rel.ignorados) {
    totais.appendChild(linhaGiz("Ignorados (links/sem permissão)", String(rel.ignorados)));
  }

  var sugestoes = document.getElementById("sugestoes");
  sugestoes.textContent = "";
  rel.sugestoesRetencao.forEach(function (s) { sugestoes.appendChild(el("li", "", s)); });
  document.getElementById("fonte").textContent = "Fonte: " + rel.fonte +
    (rel.itensTruncados ? " · nichos mostram os " + rel.itensExibidos + " itens mais pesados" : "");

  var hashesDup = {};
  rel.duplicados.forEach(function (d) { hashesDup[d.hash] = true; });

  var main = document.getElementById("prateleiras");
  main.textContent = "";
  rel.porProjeto.forEach(function (proj) {
    var secao = el("section", "prateleira");
    var tabuleta = el("div", "tabuleta", proj.nome);
    tabuleta.appendChild(el("small", "", proj.quantidade + " itens · " + formatarMiB(proj.bytes) +
      " · velhos " + formatarMiB(proj.bytesVelhos) + " · maior idade " + proj.maiorIdadeDias + " dias"));
    secao.appendChild(tabuleta);
    var nichos = el("div", "nichos");
    var itens = rel.itens.filter(function (it) { return it.projeto === proj.nome; });
    if (!itens.length) {
      var nichoVazio = el("div", "nicho");
      nichoVazio.appendChild(el("div", "vazio", "nicho vazio nos itens mais pesados"));
      nichos.appendChild(nichoVazio);
    }
    itens.forEach(function (it) {
      var nicho = el("div", "nicho");
      if (it.hash && hashesDup[it.hash]) nicho.appendChild(el("span", "selo-dup", "DUPLICADA"));
      var garrafa = el("div", "garrafa " + (CORES[it.tipo] || "vidro-ardosia"));
      garrafa.title = it.caminho;
      garrafa.appendChild(el("div", "rolha"));
      garrafa.appendChild(el("div", "gargalo"));
      var corpo = el("div", "corpo");
      var poeira = el("div", "poeira");
      poeira.style.opacity = String(Math.min(it.idadeDias / 720, 0.92).toFixed(2));
      corpo.appendChild(poeira);
      var etiqueta = el("div", "etiqueta");
      etiqueta.appendChild(el("div", "safra", "safra de " + it.idadeDias + " dias · " + it.tamanhoFormatado));
      etiqueta.appendChild(el("div", "tipo", it.tipo + " · " + it.projeto));
      corpo.appendChild(etiqueta);
      garrafa.appendChild(corpo);
      nicho.appendChild(garrafa);
      nicho.appendChild(el("div", "caminho", it.caminho));
      nichos.appendChild(nicho);
    });
    secao.appendChild(nichos);
    main.appendChild(secao);
  });
}
function estado(texto) { document.getElementById("estado").textContent = texto; }
function carregarDemo() {
  estado("Descendo à adega de exemplo…");
  fetch("/api/demo").then(function (r) { return r.json(); }).then(function (rel) {
    desenhar(rel);
    estado("Safra de exemplo na parede: árvore sintética, datas fixas, nenhum disco lido.");
  }).catch(function (e) { estado("Não consegui abrir a adega: " + e.message); });
}
document.getElementById("demo").addEventListener("click", carregarDemo);
document.getElementById("inspecionar").addEventListener("click", function () {
  var pastas = document.getElementById("pastas").value.split("\n")
    .map(function (p) { return p.trim(); }).filter(function (p) { return p.length > 0; });
  if (!pastas.length) { estado("Escreva ao menos uma pasta na caixa de madeira."); return; }
  estado("Inspecionando nicho por nicho (somente leitura)…");
  fetch("/api/scan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      pastas: pastas,
      diasVelho: Number(document.getElementById("dias").value) || 180,
      giganteMiB: Number(document.getElementById("gigante").value) || 50
    })
  }).then(function (r) {
    return r.json().then(function (dados) {
      if (!r.ok) throw new Error(dados.erro || ("HTTP " + r.status));
      return dados;
    });
  }).then(function (rel) {
    desenhar(rel);
    estado("Inspeção pronta: " + rel.totalArquivos + " arquivos pesados, nada foi tocado.");
  }).catch(function (e) { estado("A inspeção tropeçou: " + e.message); });
});
carregarDemo();
</script>
</body>
</html>
`
}
