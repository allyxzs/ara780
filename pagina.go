package main

import "strings"

// PaginaHTML é o interior do cofre de banco: porta redonda aberta à
// esquerda, paredes de aço, prateleiras com caixas de arquivo (uma por
// item do manifesto) e luz de status em cada caixa. Sem CDN, offline.
func PaginaHTML() string {
	manifesto := ManifestoDemo
	manifesto = strings.ReplaceAll(manifesto, "&", "&amp;")
	manifesto = strings.ReplaceAll(manifesto, "<", "&lt;")
	manifesto = strings.ReplaceAll(manifesto, ">", "&gt;")
	return strings.Replace(paginaTemplate, "__MANIFESTO_DEMO__", manifesto, 1)
}

const paginaTemplate = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 780 · Restore Testado — o interior do cofre</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, 'Times New Roman', serif; color:#e8e3d5;
         background: linear-gradient(#2b333a, #1c2228); }
  /* ---------- o cofre: parede de aço, porta redonda aberta ---------- */
  .cofre { position:relative; overflow:hidden; padding:30px 24px 26px 300px;
           background:
             radial-gradient(circle at 88% 12%, rgba(232,227,213,.14), transparent 42%),
             repeating-linear-gradient(0deg, #333c44 0 54px, #2b333a 54px 57px),
             linear-gradient(#39434c, #262e35);
           border-bottom:10px solid #14181c; }
  .porta { position:absolute; left:-118px; top:50%; transform:translateY(-50%);
           width:380px; height:380px; border-radius:50%;
           background: radial-gradient(circle at 62% 42%, #5a666f, #39434c 58%, #232a30 78%);
           border:16px solid #14181c;
           box-shadow: inset 0 0 0 10px #4a555f, inset 0 0 60px rgba(0,0,0,.6),
                       14px 0 34px rgba(0,0,0,.55); }
  .porta::before { content:""; position:absolute; inset:56px; border-radius:50%;
                   border:8px solid #14181c;
                   background: radial-gradient(circle at 60% 40%, #46525b, #2b333a 75%); }
  .volante { position:absolute; left:150px; top:50%; width:150px; height:150px;
             transform:translateY(-50%); border-radius:50%;
             border:13px solid #c9a227;
             background:
               linear-gradient(0deg, transparent 46%, #c9a227 46% 54%, transparent 54%),
               linear-gradient(90deg, transparent 46%, #c9a227 46% 54%, transparent 54%),
               linear-gradient(45deg, transparent 46%, #c9a227 46% 54%, transparent 54%),
               linear-gradient(-45deg, transparent 46%, #c9a227 46% 54%, transparent 54%);
             box-shadow:0 4px 14px rgba(0,0,0,.5); }
  .volante::after { content:""; position:absolute; left:50%; top:50%;
                    width:44px; height:44px; transform:translate(-50%,-50%);
                    border-radius:50%; background:#c9a227; border:5px solid #8a6d14; }
  .letreiro { max-width:640px; background:#f4efe0; color:#232a30; border:4px solid #c9a227;
              border-radius:6px; padding:14px 24px 10px; transform:rotate(-.5deg);
              box-shadow:0 8px 18px rgba(0,0,0,.45); }
  .letreiro h1 { margin:0; font-size:29px; }
  .letreiro h1 small { display:block; font-size:13px; letter-spacing:.24em; color:#8a6d14;
                       text-transform:uppercase; }
  .letreiro p { margin:7px 0 2px; font-style:italic; font-size:15.5px; }
  .placa { display:inline-block; margin-top:16px; background:#14181c; border:3px solid #c9a227;
           border-radius:6px; padding:8px 18px; font-size:16px; }
  .placa b { font-size:24px; color:#f2c41c; }
  main { max-width:1020px; margin:0 auto; padding:28px 24px 56px; }
  h2 { font-size:23px; margin:30px 0 12px; color:#f4efe0; }
  /* prateleiras com caixas de arquivo */
  .prateleira { display:grid; grid-template-columns:repeat(auto-fill,minmax(210px,1fr));
                gap:16px 18px; padding-bottom:18px; margin-bottom:22px;
                border-bottom:12px solid #14181c;
                box-shadow:0 10px 0 -4px #39434c; }
  .caixa { position:relative; background:linear-gradient(#46525b,#39434c);
           border:3px solid #14181c; border-radius:5px; padding:26px 14px 12px;
           box-shadow:0 6px 12px rgba(0,0,0,.4); }
  .caixa::before { content:""; position:absolute; top:0; left:0; right:0; height:16px;
                   background:var(--cor); border-bottom:3px solid #14181c; }
  .caixa .luz { position:absolute; top:24px; right:12px; width:14px; height:14px;
                border-radius:50%; background:var(--cor);
                box-shadow:0 0 10px var(--cor); }
  .caixa h3 { margin:0 22px 4px 0; font-family:ui-monospace,Menlo,monospace;
              font-size:14.5px; word-break:break-all; }
  .caixa p { margin:0; font-size:13.5px; color:#a8b0b8; line-height:1.45; }
  .caixa .selo { display:inline-block; margin-top:7px; font-size:11.5px;
                 letter-spacing:.1em; text-transform:uppercase; padding:2px 9px;
                 border-radius:9px; background:var(--cor); color:#14181c;
                 font-weight:bold; }
  .s-ok { --cor:#4c956c; } .s-corrompido { --cor:#e0a458; } .s-ausente { --cor:#e4574e; }
  .lacunas { background:#2b2118; border:2px dashed #e0a458; border-radius:6px;
             padding:12px 22px; color:#f4efe0; }
  .lacunas li { margin:5px 0; font-size:15.5px; }
  /* livro de registro do cofre = formulário */
  .registro { background:linear-gradient(#f6e7c8,#ecd9ae); color:#232a30;
              border:3px solid #8a6d14; border-radius:8px; padding:18px;
              box-shadow:0 8px 18px rgba(0,0,0,.4); }
  .registro label { font-size:14px; letter-spacing:.08em; text-transform:uppercase; }
  .registro textarea { width:100%; height:190px; margin-top:8px;
              font-family:ui-monospace,Menlo,monospace; font-size:12.5px; padding:12px;
              border:2px solid #8a6d14; border-radius:4px;
              background:repeating-linear-gradient(#fdf8ec 0 21px,#e7eef4 21px 22px);
              color:#232a30; }
  .acoes { display:flex; gap:14px; align-items:center; margin-top:14px; flex-wrap:wrap; }
  button { font-family:inherit; font-size:17px; cursor:pointer; border-radius:6px;
           padding:10px 24px; border:2px solid #14181c; background:#c9a227; color:#14181c;
           font-weight:bold; }
  button:hover { background:#e0b62e; }
  footer { text-align:center; padding:0 20px 34px; font-style:italic; color:#a8b0b8; }
  @media (max-width:820px){ .cofre{padding-left:24px} .porta{opacity:.25} .volante{display:none} }
</style>
</head>
<body>
<header class="cofre">
  <div class="porta" aria-hidden="true"></div>
  <div class="volante" aria-hidden="true"></div>
  <div class="letreiro">
    <h1><small>ARA 780 · casa-forte</small>Restore Testado</h1>
    <p>Backup que já foi restaurado: abra o cofre, confira caixa por caixa —
       checksum, ausência e lacuna, antes do dia do desastre.</p>
  </div>
  <p class="placa" id="placa">girando o volante da demonstração…</p>
</header>
<main>
  <h2>Caixas nas prateleiras (uma por arquivo do manifesto)</h2>
  <section class="prateleira" id="prateleira"></section>

  <h2>Lacunas do cofre</h2>
  <div class="lacunas"><ul id="lacunas"></ul></div>

  <h2>Livro de registro — confira outro manifesto</h2>
  <div class="registro">
    <label for="manifesto">Manifesto do backup (JSON com arquivos e SHA-256)</label>
    <textarea id="manifesto" spellcheck="false">__MANIFESTO_DEMO__</textarea>
    <div class="acoes">
      <button id="verificar" type="button">Abrir e conferir</button>
      <span id="aviso" role="status"></span>
    </div>
  </div>
</main>
<footer>ARA 780 roda só na sua máquina (127.0.0.1:7800). Ele confere o manifesto
  do restore de teste — quem restaura de verdade é o seu processo de backup.</footer>
<script>
const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"]/g, c =>
  ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function renderizar(r) {
  $('placa').innerHTML = 'nota <b>' + r.nota + '/100</b> · ' + esc(r.veredito) +
    ' · ' + r.ok + ' ok, ' + r.corrompidos + ' corrompido, ' + r.ausentes +
    ' ausente · cobertura ' + r.cobertura_arquivos_pct.toFixed(1).replace('.', ',') + '%';
  $('prateleira').innerHTML = r.arquivos.map(a =>
    '<article class="caixa s-' + a.status + '"><span class="luz"></span><h3>' +
    esc(a.caminho) + '</h3><p>' + (a.bytes / 1048576).toFixed(1).replace('.', ',') +
    ' MiB · ' + esc(a.detalhe) + '</p><span class="selo">' + a.status +
    (a.critico ? ' · crítico' : '') + '</span></article>').join('');
  $('lacunas').innerHTML = r.lacunas.length
    ? r.lacunas.map(l => '<li>' + esc(l) + '</li>').join('')
    : '<li>Nenhuma lacuna: restore comprovado e recente.</li>';
}
fetch('/api/demo').then(r => r.json()).then(renderizar)
  .catch(() => { $('placa').textContent = 'Não consegui falar com a API local.'; });
$('verificar').addEventListener('click', () => {
  let manifesto;
  try { manifesto = JSON.parse($('manifesto').value); }
  catch (e) { $('aviso').textContent = 'JSON inválido: ' + e.message; return; }
  $('aviso').textContent = 'conferindo as caixas…';
  fetch('/api/verificar', { method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({ manifesto: manifesto }) })
    .then(r => r.json()).then(r => {
      if (r.erro) { $('aviso').textContent = r.erro; return; }
      $('aviso').textContent = 'conferência pronta: nota ' + r.nota + '/100.';
      renderizar(r);
      window.scrollTo({ top: 0, behavior: 'smooth' });
    }).catch(() => { $('aviso').textContent = 'Falha ao chamar a API local.'; });
});
</script>
</body>
</html>
`
