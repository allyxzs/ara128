package main

// Página do ARA 128: escuro violeta, vidro, neon roxo. Herói: os
// cartões de memória que viram (flip 3D). Interação: revisão
// espaçada simulada — virar o cartão, dar o grau (esqueci/difícil/
// bom/fácil) e ver o próximo intervalo do SM-2 e a curva de
// esquecimento se redesenhar.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 128 · Memorização Inteligente</title>
<style>
*{box-sizing:border-box}body{margin:0;min-height:100vh;color:#ede9fe;
font-family:ui-sans-system,system-ui,'Segoe UI',sans-serif;
background:radial-gradient(900px 540px at 88% -12%,#3b1470 0,transparent 58%),
radial-gradient(740px 520px at -12% 112%,#2e1065 0,transparent 55%),
linear-gradient(165deg,#150826,#0d0518 75%)}
.topo{max-width:1220px;margin:0 auto;padding:26px 20px 6px;display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
h1{margin:0;font-size:34px}h1 .n{color:#a78bfa;text-shadow:0 0 20px #8b5cf699}
.sub{color:#c4b5fd;margin:4px 0 0}
.pilulas{display:flex;gap:8px;flex-wrap:wrap}
.pilulas a{color:#ede9fe;text-decoration:none;font-size:13.5px;padding:9px 18px;
border-radius:999px;border:1px solid #a78bfa55;background:#ffffff10;backdrop-filter:blur(8px)}
main{max-width:1220px;margin:0 auto;padding:16px 20px 44px;display:grid;grid-template-columns:1.25fr .95fr;gap:18px}
@media(max-width:900px){main{grid-template-columns:1fr}}
.vidro{background:linear-gradient(150deg,#ffffff12,#ffffff05);border:1px solid #a78bfa33;
border-radius:22px;padding:22px;backdrop-filter:blur(10px);box-shadow:0 18px 40px #00000077}
.vidro h2{margin:0 0 12px;font-size:14px;letter-spacing:2px;text-transform:uppercase;color:#c4b5fd;font-weight:600}
.cena{perspective:1200px;margin:8px 0 4px}
.cartao{position:relative;height:300px;transform-style:preserve-3d;transition:transform .55s;cursor:pointer}
.cartao.virado{transform:rotateY(180deg)}
.face{position:absolute;inset:0;backface-visibility:hidden;border-radius:24px;padding:28px;
display:flex;flex-direction:column;justify-content:center;align-items:center;text-align:center;
background:linear-gradient(150deg,#2e1065cc,#1e0a45cc);border:1px solid #a78bfa66;
box-shadow:0 22px 44px #00000088,0 0 34px #8b5cf633}
.face.verso{transform:rotateY(180deg);background:linear-gradient(150deg,#4c1d95cc,#2e1065cc)}
.face .tema{font-family:ui-monospace,monospace;font-size:12.5px;letter-spacing:2px;text-transform:uppercase;color:#c4b5fd}
.face .conteudo{font-size:31px;line-height:1.35;margin:16px 0;font-family:Georgia,serif}
.face .dica{color:#c4b5fd;font-size:14px}
.grades{display:grid;grid-template-columns:repeat(4,1fr);gap:10px;margin-top:16px}
button{font:inherit;font-size:14.5px;cursor:pointer;border-radius:16px;padding:13px 8px;
border:1px solid #a78bfa55;background:#1e0a45;color:#ede9fe}
button:hover{box-shadow:0 0 16px #8b5cf666;border-color:#a78bfa}
button small{display:block;color:#c4b5fd;font-size:12px;margin-top:3px}
button.esqueci{border-color:#fb718566}button.facil{background:linear-gradient(120deg,#a78bfa,#7c3aed);font-weight:700;border:none}
.progresso{height:10px;border-radius:999px;background:#ffffff14;margin-top:16px;overflow:hidden}
.progresso div{height:100%;background:linear-gradient(90deg,#8b5cf6,#c4b5fd);border-radius:999px;transition:width .3s}
.retorno{min-height:26px;color:#c4b5fd;margin-top:12px;line-height:1.55}
.numeros{display:grid;grid-template-columns:1fr 1fr 1fr;gap:12px}
.numero{background:#00000055;border:1px solid #a78bfa2a;border-radius:16px;padding:13px;text-align:center}
.numero b{display:block;font-size:40px;line-height:1;color:#a78bfa;font-family:ui-monospace,monospace;text-shadow:0 0 18px #8b5cf666}
.numero span{font-size:11px;letter-spacing:1.4px;text-transform:uppercase;color:#c4b5fd}
ul{margin:8px 0;padding-left:20px;line-height:1.65}
.nota{color:#c4b5fd;font-size:14px;line-height:1.55}
.coluna{display:flex;flex-direction:column;gap:18px}
input{background:#00000066;border:1px solid #a78bfa44;border-radius:12px;color:#ede9fe;
padding:10px 13px;font:inherit;font-size:14.5px;width:100%;margin-bottom:9px}
svg.curva{width:100%;height:auto}
</style></head><body>
<header class="topo">
<div><h1><span class="n">128</span> · Memorização Inteligente</h1>
<p class="sub">Revisar pouco, no dia certo, lembra muito. — 127.0.0.1:1280, nada sai da máquina</p></div>
<nav class="pilulas"><a href="#revisao">Revisão de hoje</a><a href="#curva">Curva</a><a href="#agenda">Agenda</a></nav>
</header>
<main>
<section class="vidro" id="revisao">
<h2 id="titulo-baralho">Cartões de memória · clique para virar</h2>
<div class="cena"><div class="cartao" id="cartao">
<div class="face frente"><span class="tema" id="tema-frente"></span>
<div class="conteudo" id="frente"></div><span class="dica">tente lembrar antes de clicar ↻</span></div>
<div class="face verso"><span class="tema">resposta</span>
<div class="conteudo" id="verso"></div><span class="dica" id="meta-verso"></span></div>
</div></div>
<div class="grades">
<button class="esqueci" data-grau="1">Esqueci<small id="int-1"></small></button>
<button data-grau="3">Difícil<small id="int-3"></small></button>
<button data-grau="4">Bom<small id="int-4"></small></button>
<button class="facil" data-grau="5">Fácil<small id="int-5"></small></button>
</div>
<div class="progresso"><div id="barra" style="width:0%"></div></div>
<p class="retorno" id="retorno">Carregando a fila de hoje…</p>
</section>
<div class="coluna">
<section class="vidro">
<h2>Saúde do baralho</h2>
<div class="numeros">
<div class="numero"><b id="saude">–</b><span>índice de saúde</span></div>
<div class="numero"><b id="fila">–</b><span>na fila de hoje</span></div>
<div class="numero"><b id="retencao">–</b><span>retenção média</span></div>
</div>
<ul id="recomendacoes"></ul>
</section>
<section class="vidro" id="curva">
<h2>Curva de esquecimento · 30 dias</h2>
<svg class="curva" id="svg-curva" viewBox="0 0 560 240" role="img" aria-label="Curva de esquecimento com e sem revisão"></svg>
<p class="nota"><span style="color:#a78bfa">— seguindo o plano</span> ·
<span style="color:#8f7fb8">- - sem revisar</span>. Modelo SM-2 + curva exponencial:
estimativa para planejar, não promessa de memória.</p>
</section>
<section class="vidro" id="agenda">
<h2>Agenda de revisões</h2>
<ul id="lista-agenda"></ul>
<h2 style="margin-top:18px">Novo cartão</h2>
<input id="nova-frente" placeholder="frente (a pergunta)">
<input id="novo-verso" placeholder="verso (a resposta)">
<button id="btn-adicionar">Adicionar à fila</button>
</section>
</div>
</main>
<script>
let plano=null,fila=[],pos=0,virado=false,feitos=0;
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
// SM-2 espelhado do núcleo Go, só para mostrar o próximo intervalo.
function aplicarGrau(c,grau){
 const n={...c};
 if(grau<3){n.repeticoes=0;n.intervalo_dias=1;n.lapsos++;}
 else{n.repeticoes++;
  if(n.repeticoes===1)n.intervalo_dias=1;
  else if(n.repeticoes===2)n.intervalo_dias=6;
  else{n.intervalo_dias=Math.max(c.intervalo_dias+1,Math.round(Math.max(6,c.intervalo_dias)*c.facilidade));}}
 const d=5-grau;
 n.facilidade=Math.max(1.3,Math.round((c.facilidade+(0.1-d*(0.08+d*0.02)))*100)/100);
 n.vence_em_dias=n.intervalo_dias;return n;}
function mostrarCartao(){
 const el=document.getElementById('cartao');
 virado=false;el.classList.remove('virado');
 if(pos>=fila.length){
  document.getElementById('tema-frente').textContent='fila zerada';
  document.getElementById('frente').textContent='🎉 Revisão de hoje concluída!';
  document.getElementById('verso').textContent='Volte amanhã: o espaçamento faz o resto.';
  document.getElementById('meta-verso').textContent='';
  document.getElementById('retorno').textContent=feitos+' cartão(ões) revisados nesta sessão simulada.';
  document.getElementById('barra').style.width='100%';return;}
 const c=fila[pos];
 document.getElementById('tema-frente').textContent=(c.tema||'geral')+' · cartão '+(pos+1)+' de '+fila.length;
 document.getElementById('frente').textContent=c.frente;
 document.getElementById('verso').textContent=c.verso;
 document.getElementById('meta-verso').textContent=c.novo?'cartão novo':
  'retenção estimada '+Math.round(c.retencao_atual*100)+'% · facilidade '+String(c.facilidade).replace('.',',');
 [1,3,4,5].forEach(g=>{document.getElementById('int-'+g).textContent=
  'volta em '+aplicarGrau(c,g).intervalo_dias+'d';});
 document.getElementById('barra').style.width=(fila.length?pos/fila.length*100:100)+'%';
}
document.getElementById('cartao').onclick=()=>{
 virado=!virado;document.getElementById('cartao').classList.toggle('virado',virado);};
document.querySelectorAll('[data-grau]').forEach(btn=>btn.onclick=async()=>{
 if(pos>=fila.length)return;
 const grau=Number(btn.dataset.grau),c=fila[pos];
 const novo=aplicarGrau(c,grau);
 // Atualiza o estado local e replano no servidor local.
 const alvo=plano.cartoes.find(x=>x.indice===c.indice);
 Object.assign(alvo,novo);
 feitos++;pos++;
 document.getElementById('retorno').textContent='“'+c.frente+'” → próximo intervalo de '+
  novo.intervalo_dias+' dia(s), facilidade '+String(novo.facilidade).replace('.',',')+'.';
 mostrarCartao();
 const r=await fetch('/api/planejar',{method:'POST',headers:{'content-type':'application/json'},
  body:JSON.stringify({titulo:plano.titulo,data_referencia:plano.data_referencia,
   cartoes:plano.cartoes})});
 const d=await r.json();if(d.ok)desenharPainel(d.plano);
});
function desenharCurva(){
 const svg=document.getElementById('svg-curva');
 const px=d=>50+d/30*480,py=r=>205-r*175;
 const linha=chave=>plano.curva.map(p=>px(p.dia).toFixed(1)+','+py(p[chave]).toFixed(1)).join(' ');
 let grade='';
 [0,.25,.5,.75,1].forEach(r=>{grade+='<line x1="50" y1="'+py(r)+'" x2="530" y2="'+py(r)+
  '" stroke="#a78bfa33"/><text x="42" y="'+(py(r)+4)+'" text-anchor="end" font-size="11" fill="#c4b5fd">'+
  Math.round(r*100)+'%</text>';});
 [0,7,14,21,30].forEach(d=>{grade+='<text x="'+px(d)+'" y="228" text-anchor="middle" font-size="11" fill="#c4b5fd">dia '+d+'</text>';});
 svg.innerHTML=grade+
  '<polyline points="'+linha('retencao_media')+'" fill="none" stroke="#6d5a8f" stroke-width="2.5" stroke-dasharray="6 5"/>'+
  '<polyline points="'+linha('retencao_com_plano')+'" fill="none" stroke="#a78bfa" stroke-width="3.5"/>'+
  plano.curva.map(p=>'<circle cx="'+px(p.dia)+'" cy="'+py(p.retencao_com_plano)+'" r="3.5" fill="#ede9fe"/>').join('');
}
function desenharPainel(p){
 plano=p;
 document.getElementById('titulo-baralho').textContent=p.titulo;
 document.getElementById('saude').textContent=p.indice_saude;
 document.getElementById('fila').textContent=p.na_fila_hoje;
 document.getElementById('retencao').textContent=Math.round(p.retencao_media_hoje*100)+'%';
 document.getElementById('recomendacoes').innerHTML=p.recomendacoes.map(r=>'<li>'+esc(r)+'</li>').join('');
 document.getElementById('lista-agenda').innerHTML=p.agenda.slice(0,8).map(d=>
  '<li>'+esc(d.data)+' (+'+d.em_dias+'d): '+d.revisoes+' revisão(ões)</li>').join('')+
  '<li class="nota">total no horizonte: '+p.total_revisoes+' revisões em '+p.horizonte_dias+' dias</li>';
 desenharCurva();
}
document.getElementById('btn-adicionar').onclick=async()=>{
 const frente=document.getElementById('nova-frente').value.trim();
 const verso=document.getElementById('novo-verso').value.trim();
 if(!frente||!verso){document.getElementById('retorno').textContent='Preencha frente e verso do novo cartão.';return;}
 plano.cartoes.push({frente,verso,tema:'meu',facilidade:2.5,intervalo_dias:0,
  repeticoes:0,lapsos:0,vence_em_dias:0});
 const r=await fetch('/api/planejar',{method:'POST',headers:{'content-type':'application/json'},
  body:JSON.stringify({titulo:plano.titulo,data_referencia:plano.data_referencia,cartoes:plano.cartoes})});
 const d=await r.json();
 if(d.ok){desenharPainel(d.plano);
  fila=d.plano.fila_hoje;pos=0;feitos=0;mostrarCartao();
  document.getElementById('retorno').textContent='Cartão novo entrou na fila de hoje.';}
};
fetch('/api/demo').then(r=>r.json()).then(d=>{
 desenharPainel(d.plano);fila=d.plano.fila_hoje;pos=0;mostrarCartao();
 document.getElementById('retorno').textContent=
  'Fila de hoje ordenada pelo mais esquecido. Vire o cartão e dê o grau honesto.';
});
</script></body></html>
`
