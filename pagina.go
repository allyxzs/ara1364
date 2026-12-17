package main

// Trilingual page (EN default, PT, ES) — copper-pot kitchen bench.
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1364 — Regional Cuisine Atelier</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,sans-serif;background:radial-gradient(900px 520px at 10% -10%,#4a2a12,transparent),radial-gradient(820px 520px at 112% 112%,#33200a,transparent),#160f08;color:#fff4e8}
.wrap{max-width:1180px;margin:auto;padding:22px 18px 40px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fff4e8;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#d08a4e,#f0b429);color:#160f02}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;line-height:1.05}.sub{color:#e6c9a8;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;box-shadow:0 18px 44px rgba(0,0,0,.35)}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;margin-top:18px}
.stat{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:22px;padding:16px;backdrop-filter:blur(12px);min-width:0}
.stat small{display:block;color:#d08a4e;font-weight:800;letter-spacing:.06em;text-transform:uppercase;font-size:12px}
.stat b{font-size:clamp(26px,4vw,40px);display:block;margin-top:6px;overflow-wrap:anywhere}
textarea,input,select{width:100%;border-radius:16px;border:1px solid rgba(255,255,255,.22);background:rgba(0,0,0,.35);color:#fff4e8;padding:13px;font:inherit}
textarea{min-height:128px;font-family:ui-monospace,monospace;font-size:14px}
label{display:block;font-weight:700;margin:12px 0 6px;color:#e6c9a8}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;background:linear-gradient(90deg,#d08a4e,#f0b429);color:#160f02;cursor:pointer;margin-top:14px}
.note{color:#e6c9a8;font-size:14px;line-height:1.55;margin-top:16px}
.bar{height:12px;border-radius:99px;background:rgba(255,255,255,.15);overflow:hidden;margin-top:8px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#d08a4e,#f0b429)}
.chip{display:inline-block;padding:5px 12px;border-radius:999px;background:rgba(255,255,255,.1);border:1px solid #d08a4e66;margin:3px 4px 3px 0;font-size:13px;font-weight:650}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px}
a{color:#d08a4e}
@media(max-width:640px){.card{padding:16px}h1{font-size:32px}}

.bench{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:16px}
.dishcard{background:linear-gradient(160deg,rgba(208,138,78,.22),rgba(255,255,255,.05));border:1px solid rgba(208,138,78,.5);border-radius:20px;padding:18px;position:relative}
.dishcard:before{content:"";position:absolute;top:-9px;left:50%;width:18px;height:18px;border-radius:50%;background:radial-gradient(circle at 35% 30%,#ffe2b8,#d08a4e);transform:translateX(-50%);box-shadow:0 3px 8px rgba(0,0,0,.5)}
.dishcard:nth-child(1){transform:rotate(-1.2deg)}.dishcard:nth-child(3){transform:rotate(1.2deg)}
.dishcard b.big{font-size:34px;display:block;color:#f0b429}
.formgrid{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:6px 16px}
.strip{display:flex;flex-wrap:wrap;gap:12px}
.day{flex:1 1 150px;background:rgba(255,255,255,.06);border-top:5px solid #d08a4e;border-radius:16px;padding:14px}
.day b{font-size:26px;color:#f0b429;display:block}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1364</strong><span style="padding:8px 4px" data-i18n="local"></span></div>
<nav class="pill" aria-label="language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>

<div class="stats" id="stats"></div>
<section class="card"><h2 data-i18n="bench"></h2><div class="bench" id="bench"></div>
<div id="recs"></div></section>
<section class="card"><h2 data-i18n="schedule"></h2><div class="strip" id="sched"></div></section>
<section class="card"><h2 data-i18n="shopping"></h2><div id="shop"></div></section>
<section class="card"><h2 data-i18n="form"></h2>
<div class="formgrid">
<div><label data-i18n="theme"></label><input id="f-theme" value="Harvest table"></div>
<div><label data-i18n="region"></label><select id="f-region">
<option>Minas Gerais</option><option>Bahia</option><option>Pará</option><option>Sul</option><option>Nordeste</option><option>Centro-Oeste</option></select></div>
<div><label data-i18n="servings"></label><input id="f-servings" type="number" value="24" min="1" max="500"></div>
<div><label data-i18n="budget"></label><input id="f-budget" type="number" value="900" min="1"></div>
<div><label data-i18n="skill"></label><input id="f-skill" type="number" value="3" min="1" max="5"></div>
<div><label data-i18n="days"></label><input id="f-days" type="number" value="5" min="1" max="30"></div>
</div>
<button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>

<p class="note" data-i18n="limits"></p></div>
<script id="i18n-data" type="application/json">{"en":{"local":"local · private","title":"Regional Cuisine Atelier","subtitle":"A copper-pot workbench: theme, region, servings and budget become three dish cards, a scaled shopping list and a day-by-day schedule — private and offline.","bench":"On the bench","shopping":"Shopping list (scaled)","schedule":"Day-by-day schedule","form":"Design your project","theme":"Theme","region":"Region","servings":"Servings","budget":"Budget (R$)","skill":"Skill (1–5)","days":"Days available","run":"Build project","per_serving":"per serving","minutes":"min","difficulty":"difficulty","total_cost":"Estimated cost","budget_use":"of budget","over":"over budget","within":"within budget","stat_cost":"Estimated cost","stat_dishes":"Dishes","stat_days":"Schedule days","research":"Research the region and dishes","shopping_phase":"Shop and organize the pantry","prep":"Prep bases and marinades","cooking":"Cook the three dishes","presentation":"Plate, present and document","practice":"Practice the hardest technique once before the day","simplify":"Simplify one dish or invite a helper","surplus":"Budget is comfortable: consider better ingredients or a fourth dish","tight":"Budget is tight: shop seasonal and compare prices","ok":"Project updated.","err":"Check the fields: known region, servings 1–500, skill 1–5, days 1–30.","limits":"Honest limits: costs, quantities and times are planning estimates from a small catalog, not market prices or tested recipes. Check real prices and food safety before cooking for a crowd."},"pt":{"local":"local · privado","title":"Ateliê de Culinária Regional","subtitle":"Uma bancada de panela de cobre: tema, região, porções e orçamento viram três cartões de pratos, lista de compras escalada e cronograma dia a dia — privado e offline.","bench":"Na bancada","shopping":"Lista de compras (escalada)","schedule":"Cronograma dia a dia","form":"Desenhe seu projeto","theme":"Tema","region":"Região","servings":"Porções","budget":"Orçamento (R$)","skill":"Nível (1–5)","days":"Dias disponíveis","run":"Montar projeto","per_serving":"por porção","minutes":"min","difficulty":"dificuldade","total_cost":"Custo estimado","budget_use":"do orçamento","over":"acima do orçamento","within":"dentro do orçamento","stat_cost":"Custo estimado","stat_dishes":"Pratos","stat_days":"Dias de cronograma","research":"Pesquisar a região e os pratos","shopping_phase":"Comprar e organizar a despensa","prep":"Preparar bases e marinadas","cooking":"Cozinhar os três pratos","presentation":"Montar, apresentar e registrar","practice":"Praticar a técnica mais difícil uma vez antes do dia","simplify":"Simplificar um prato ou chamar ajuda","surplus":"Orçamento folgado: considere ingredientes melhores ou um quarto prato","tight":"Orçamento apertado: compre da estação e compare preços","ok":"Projeto atualizado.","err":"Confira os campos: região conhecida, porções 1–500, nível 1–5, dias 1–30.","limits":"Limites honestos: custos, quantidades e tempos são estimativas de um pequeno catálogo, não preços de mercado nem receitas testadas. Confira preços reais e segurança alimentar antes de cozinhar para muita gente."},"es":{"local":"local · privado","title":"Atelier de Cocina Regional","subtitle":"Una bancada de olla de cobre: tema, región, porciones y presupuesto se convierten en tres tarjetas de platos, lista de compras escalada y cronograma día a día — privado y sin conexión.","bench":"En la bancada","shopping":"Lista de compras (escalada)","schedule":"Cronograma día a día","form":"Diseña tu proyecto","theme":"Tema","region":"Región","servings":"Porciones","budget":"Presupuesto (R$)","skill":"Nivel (1–5)","days":"Días disponibles","run":"Crear proyecto","per_serving":"por porción","minutes":"min","difficulty":"dificultad","total_cost":"Costo estimado","budget_use":"del presupuesto","over":"sobre el presupuesto","within":"dentro del presupuesto","stat_cost":"Costo estimado","stat_dishes":"Platos","stat_days":"Días de cronograma","research":"Investigar la región y los platos","shopping_phase":"Comprar y organizar la despensa","prep":"Preparar bases y marinadas","cooking":"Cocinar los tres platos","presentation":"Emplatar, presentar y documentar","practice":"Practicar la técnica más difícil una vez antes del día","simplify":"Simplificar un plato o pedir ayuda","surplus":"Presupuesto holgado: considera mejores ingredientes o un cuarto plato","tight":"Presupuesto justo: compra de temporada y compara precios","ok":"Proyecto actualizado.","err":"Revisa los campos: región conocida, porciones 1–500, nivel 1–5, días 1–30.","limits":"Límites honestos: costos, cantidades y tiempos son estimaciones de un pequeño catálogo, no precios de mercado ni recetas probadas. Verifica precios reales y seguridad alimentaria antes de cocinar para mucha gente."}}</script>
<script>
const I18N=JSON.parse(document.getElementById("i18n-data").textContent);
let lang=localStorage.getItem("ara1364-lang") || "en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s==null?"":s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}

function render(d,t){
 document.getElementById("stats").innerHTML=
  '<div class="stat"><small>'+t.stat_cost+'</small><b>R$ '+d.total_cost.toFixed(2)+'</b><span>'+Math.round(d.budget_ratio*100)+'% '+t.budget_use+' · '+(d.over_budget?t.over:t.within)+'</span></div>'+
  '<div class="stat"><small>'+t.stat_dishes+'</small><b>'+d.dishes.length+'</b><span>'+esc(d.region)+'</span></div>'+
  '<div class="stat"><small>'+t.stat_days+'</small><b>'+d.schedule.length+'</b><span>'+esc(d.theme)+'</span></div>';
 document.getElementById("bench").innerHTML=d.dishes.map(x=>
  '<article class="dishcard"><h3>'+esc(x.name)+'</h3><b class="big">R$ '+x.total_cost.toFixed(2)+'</b>'+
  '<span>R$ '+x.cost_per_serving.toFixed(2)+' '+t.per_serving+' · '+x.minutes+' '+t.minutes+' · '+t.difficulty+' '+x.difficulty+'/5</span>'+
  '<div>'+x.ingredients.map(i=>'<span class="chip">'+esc(i)+'</span>').join("")+'</div></article>').join("");
 document.getElementById("recs").innerHTML=d.recommendations.map(r=>'<p class="note">• '+esc(t[r]||r)+'</p>').join("");
 document.getElementById("sched").innerHTML=d.schedule.map(s=>
  '<div class="day"><b>'+s.day+'</b>'+esc(t[s.phase]||s.phase)+'</div>').join("");
 document.getElementById("shop").innerHTML=d.shopping.map(s=>
  '<div class="row"><span>'+esc(s.ingredient)+'</span><strong>'+s.kg.toFixed(2)+' kg</strong></div>').join("");
}

function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||e.dataset.i18n);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render(data,I18N[lang]);}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1364-lang",lang);apply();});

function payload(){return {theme:document.getElementById("f-theme").value,
 region:document.getElementById("f-region").value,
 servings:+document.getElementById("f-servings").value,
 budget:+document.getElementById("f-budget").value,
 skill:+document.getElementById("f-skill").value,
 days:+document.getElementById("f-days").value};}

document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())});
 if(!r.ok)throw 0; data=await r.json(); render(data,I18N[lang]); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>
`
