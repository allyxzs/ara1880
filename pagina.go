package main

const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1880 — Public Transit Accessibility Audit</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(1000px 600px at 80% -10%,#2dd4bf33,transparent),#070b14;color:#e5e7eb}
main{max-width:1080px;margin:0 auto;padding:28px 18px 48px}
header{display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap;align-items:flex-start}
h1{font-size:clamp(28px,5vw,46px);margin:4px 0}.kicker{color:#2dd4bf;font-weight:800;letter-spacing:.18em}
.sub{color:#cbd5e1;max-width:640px;line-height:1.5}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button,.btn{background:#ffffff14;color:#fff;border:1px solid #ffffff33;border-radius:999px;padding:9px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#2dd4bf;color:#111827}.btn.primary{background:#2dd4bf;color:#111827;border:0}
.card{background:#ffffff0d;border:1px solid #ffffff1f;border-radius:24px;padding:20px;margin-top:18px;backdrop-filter:blur(10px)}
.chip{background:#0f172acc;border:1px solid #2dd4bf88;border-radius:999px;padding:7px 12px;font-size:13px;font-weight:700}
.hero{position:relative;height:190px}.platform-edge{position:absolute;left:4%;right:4%;top:52px;height:64px;border-radius:14px;background:linear-gradient(180deg,#334155,#1e293b);border:1px solid #475569}
.tactile{position:absolute;left:4%;right:4%;top:66px;height:14px;background-image:radial-gradient(circle,#facc15 4px,transparent 5px);background-size:26px 14px}
.gap-ruler{position:absolute;left:4%;right:4%;top:132px;height:26px;border-top:3px solid #2dd4bf;background:repeating-linear-gradient(90deg,#2dd4bf 0 2px,transparent 2px 34px)}
.gap-marker{position:absolute;top:38px;width:14px;height:110px;border-radius:7px;background:#2dd4bf;box-shadow:0 0 22px #2dd4bf;animation:slide 5s ease-in-out infinite alternate}
@keyframes slide{from{left:8%}to{left:88%}}
.hero-items{position:absolute;left:4%;right:4%;top:8px;display:flex;gap:8px;flex-wrap:wrap}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:14px}
.row{text-align:left;background:#ffffff0d;border:1px solid #ffffff22;border-radius:20px;padding:16px;color:#fff;cursor:pointer;width:100%}
.row b{font-size:17px}.big{font-size:38px;font-weight:900;color:#2dd4bf;line-height:1.1}
.bar{height:10px;background:#ffffff1a;border-radius:99px;overflow:hidden;margin:10px 0}.bar i{display:block;height:100%;background:linear-gradient(90deg,#2dd4bf,#fff)}
.pill{border-radius:999px;padding:3px 10px;font-size:12px;font-weight:800;background:#ffffff1a}
.good{color:#4ade80}.warn{color:#facc15}.bad{color:#f87171}
textarea{width:100%;min-height:130px;background:#020617;color:#e2e8f0;border:1px solid #ffffff2a;border-radius:16px;padding:12px}
footer{color:#94a3b8;margin-top:22px}pre{white-space:pre-wrap;word-break:break-word}
</style></head><body><main>
<header><div><div class="kicker">ARA 1880</div><h1 id="title"></h1><p class="sub" id="subtitle"></p></div>
<div><div id="langLabel" style="margin-bottom:6px;color:#94a3b8"></div><div class="langs">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></div></header>
<section class="card"><h2 id="heroLabel"></h2><div class="hero"><div class="hero-items" id="heroItems"></div><div class="platform-edge"></div><div class="tactile"></div><div class="gap-ruler"></div><div class="gap-marker"></div></div></section>
<section class="card"><div style="display:flex;gap:10px;flex-wrap:wrap">
<button class="btn primary" id="demoBtn"></button><button class="btn" id="analyzeBtn"></button></div>
<h2 id="resultsLabel"></h2><div class="grid" id="rows"></div>
<h3 id="totalLabel"></h3><pre id="summary"></pre>
<h3 id="detailLabel"></h3><p id="detail"></p></section>
<section class="card"><h2 id="inputLabel"></h2><textarea id="input"></textarea></section>
<footer id="footer"></footer></main>
<script>
const I18N = {
en: {title:"Public Transit Accessibility Audit",subtitle:"Measure the gap before someone falls into it — stop-by-stop accessibility scores, locally.",hero:"Platform edge — gap marker",demo:"Run demo",analyze:"Analyze sample",results:"Results",detail:"Detail",pick:"Select an item to see its detail.",total:"Summary",good:"good",warn:"attention",bad:"critical",input:"Sample input (JSON)",footer:"Local only on 127.0.0.1 — no cloud, no telemetry.",langLabel:"Language"},
pt: {title:"Public Transit Accessibility Audit",subtitle:"Meça o vão antes que alguém caia nele — notas de acessibilidade parada a parada, localmente.",hero:"Borda da plataforma — marcador de vão",demo:"Rodar demonstração",analyze:"Analisar exemplo",results:"Resultados",detail:"Detalhe",pick:"Selecione um item para ver o detalhe.",total:"Resumo",good:"bom",warn:"atenção",bad:"crítico",input:"Entrada de exemplo (JSON)",footer:"Só local em 127.0.0.1 — sem nuvem, sem telemetria.",langLabel:"Idioma"},
es: {title:"Public Transit Accessibility Audit",subtitle:"Mide el hueco antes de que alguien caiga en él — notas de accesibilidad parada a parada, localmente.",hero:"Borde del andén — marcador de hueco",demo:"Ejecutar demostración",analyze:"Analizar ejemplo",results:"Resultados",detail:"Detalle",pick:"Selecciona un elemento para ver su detalle.",total:"Resumen",good:"bueno",warn:"atención",bad:"crítico",input:"Entrada de ejemplo (JSON)",footer:"Solo local en 127.0.0.1 — sin nube, sin telemetría.",langLabel:"Idioma"}
};
const SAMPLE = {"stops": [{"name": "Central Platform", "gap_cm": 3, "step_cm": 1, "ramp": true, "tactile": true, "audio": true, "elevator": true, "lighting": 5}, {"name": "Riverside", "gap_cm": 9, "step_cm": 6, "ramp": false, "tactile": true, "audio": false, "elevator": false, "lighting": 3}, {"name": "Old Town", "gap_cm": 14, "step_cm": 12, "ramp": false, "tactile": false, "audio": false, "elevator": false, "lighting": 2}, {"name": "University", "gap_cm": 5, "step_cm": 2, "ramp": true, "tactile": true, "audio": true, "elevator": true, "lighting": 4}, {"name": "Market Square", "gap_cm": 7, "step_cm": 4, "ramp": true, "tactile": false, "audio": true, "elevator": false, "lighting": 4}, {"name": "Airport Link", "gap_cm": 2, "step_cm": 0, "ramp": true, "tactile": true, "audio": true, "elevator": true, "lighting": 5}]};
let lang = localStorage.getItem("ara1880-lang") || "en";
if(!I18N[lang]) lang = "en";
let data = null;
function t(k){return I18N[lang][k];}
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  title.textContent = t("title"); subtitle.textContent = t("subtitle");
  heroLabel.textContent = t("hero"); demoBtn.textContent = t("demo");
  analyzeBtn.textContent = t("analyze"); resultsLabel.textContent = t("results");
  detailLabel.textContent = t("detail"); totalLabel.textContent = t("total");
  inputLabel.textContent = t("input"); footer.textContent = t("footer");
  langLabel.textContent = t("langLabel");
  document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on", b.dataset.lang===lang));
  const jn=document.getElementById("journalNote"); if(jn) jn.textContent=t("subtitle");
  render();
}
function render(){
  const hero=document.getElementById("heroItems"); hero.innerHTML="";
  const rows=document.getElementById("rows"); rows.innerHTML="";
  if(!data){ detail.textContent=t("pick"); return; }
  const max=Math.max(...data.rows.map(r=>Math.abs(r.value)),1);
  data.rows.forEach(r=>{
    const c=document.createElement("span");
    c.className = "chip";
    c.textContent = r.label;
    if("platform"==="gates") c.innerHTML="<b>"+r.label+"</b>";
    hero.appendChild(c);
    const b=document.createElement("button"); b.className="row";
    b.innerHTML="<b>"+r.label+"</b><div class='big'>"+r.value+"</div>"+
      "<div class='bar'><i style='width:"+Math.round(Math.abs(r.value)/max*100)+"%'></i></div>"+
      "<span class='pill "+r.status+"'>"+t(r.status)+"</span><p>"+r.detail+"</p>";
    b.onclick=()=>{detail.textContent=r.label+" — "+r.detail;};
    rows.appendChild(b);
  });
  summary.textContent = data.summary;
}
async function load(url,opts){ const r=await fetch(url,opts); data=await r.json(); render(); }
demoBtn.onclick=()=>load("/api/demo");
analyzeBtn.onclick=()=>load("/api/audit",{method:"POST",headers:{"Content-Type":"application/json"},body:input.value});
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{
  lang=b.dataset.lang; localStorage.setItem("ara1880-lang",lang); applyLang();
});
input.value=JSON.stringify(SAMPLE,null,2);
applyLang(); load("/api/demo");
</script></body></html>
`
