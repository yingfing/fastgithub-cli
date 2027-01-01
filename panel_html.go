package main

// panelHTML wbspy Fluent 风格管理面板（门户引导/面板双态）
const panelHTML = `<!DOCTYPE html>
<html lang="zh-CN" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>gofastgithub 控制面板</title>
<style>
:root{--bg:#1a1d21;--card:rgba(255,255,255,.055);--card-solid:#22262b;--text:#e8eaed;--dim:#9aa0a6;--line:rgba(255,255,255,.09);--accent:#4cc2ff;--accent-strong:#0078d4;--ok:#6ccb5f;--bad:#f47174;--shadow:0 8px 32px rgba(0,0,0,.45)}
[data-theme=light]{--bg:#f3f3f3;--card:rgba(255,255,255,.75);--card-solid:#ffffff;--text:#1b1b1b;--dim:#616161;--line:rgba(0,0,0,.08);--accent:#0078d4;--accent-strong:#005a9e;--ok:#107c10;--bad:#d13438;--shadow:0 8px 24px rgba(0,0,0,.12)}
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:"Segoe UI",system-ui,-apple-system,sans-serif;background:var(--bg);color:var(--text);min-height:100vh;transition:background .3s,color .3s}
.wrap{max-width:980px;margin:0 auto;padding:28px 20px 60px}
header{display:flex;align-items:center;gap:12px;margin-bottom:6px}
header h1{font-size:21px;font-weight:600}
header .logo{width:34px;height:34px;border-radius:8px;background:linear-gradient(135deg,var(--accent-strong),var(--accent));display:flex;align-items:center;justify-content:center;color:#fff;font-weight:700;font-size:15px}
.sub{color:var(--dim);font-size:12.5px;margin-bottom:22px}
.theme{margin-left:auto;cursor:pointer;border:1px solid var(--line);background:var(--card);color:var(--text);border-radius:6px;padding:6px 12px;font-size:12px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:14px}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:16px 18px;backdrop-filter:blur(18px);-webkit-backdrop-filter:blur(18px);box-shadow:var(--shadow)}
.card h2{font-size:14px;font-weight:600;margin-bottom:12px;color:var(--accent)}
.row{display:flex;align-items:center;gap:10px;margin:8px 0;flex-wrap:wrap}
.kv{display:flex;justify-content:space-between;padding:5px 0;font-size:13px;border-bottom:1px dashed var(--line)}
.kv:last-child{border-bottom:none}
.kv b{font-weight:600}
.dot{width:9px;height:9px;border-radius:50%;display:inline-block;margin-right:6px;vertical-align:middle}
.dot.g{background:var(--ok)}.dot.r{background:var(--bad)}.dot.y{background:#f8c94b}
select,input[type=number]{background:var(--card-solid);border:1px solid var(--line);color:var(--text);border-radius:6px;padding:7px 10px;font-size:13px;font-family:inherit}
input[type=text]{background:var(--card-solid);border:1px solid var(--line);color:var(--text);border-radius:6px;padding:7px 10px;font-size:13px;width:100%}
.btn{background:var(--accent-strong);color:#fff;border:none;border-radius:6px;padding:8px 16px;font-size:13px;cursor:pointer;font-family:inherit;transition:filter .15s}
.btn:hover{filter:brightness(1.12)}
.btn.ghost{background:var(--card);color:var(--text);border:1px solid var(--line)}
.btn.sm{padding:5px 12px;font-size:12px}
.btn:disabled{opacity:.5;cursor:not-allowed}
.chk{display:flex;align-items:center;gap:8px;font-size:13px;padding:4px 0}
.hint{color:var(--dim);font-size:12px;margin-top:10px;line-height:1.7}
.okmsg{color:var(--ok);font-size:12.5px}.badmsg{color:var(--bad);font-size:12.5px}
#portal{display:none;text-align:center;padding:38px 20px}
#portal.on{display:block}
#main.hide{display:none}
#portal .big{font-size:44px;margin-bottom:14px}
#portal h2{font-size:18px;margin-bottom:10px}
#portal p{color:var(--dim);font-size:13.5px;line-height:1.8;margin-bottom:18px}
.state{font-size:12.5px;min-height:16px;margin-top:6px}
table{width:100%;font-size:12.5px;border-collapse:collapse}
td{padding:4px 2px;border-bottom:1px dashed var(--line);word-break:break-all}
td:last-child{text-align:right;color:var(--dim)}
.pill{display:inline-block;background:var(--card-solid);border:1px solid var(--line);border-radius:12px;padding:2px 10px;font-size:11.5px;margin:3px 4px 0 0}
footer{color:var(--dim);font-size:11.5px;margin-top:26px;text-align:center}
</style>
</head>
<body>
<div class="wrap">
<header><div class="logo">FG</div><h1>gofastgithub</h1><button class="theme" onclick="toggleTheme()">主题</button></header>
<div class="sub">低内存 · 全平台 · 优选直连 —— 本机运行 <span id="ver"></span></div>

<div id="portal" class="card">
  <div class="big">🔐</div>
  <h2>需要安装信任证书</h2>
  <p>检测到你的设备尚未信任本服务的 CA 证书。<br>加速域名（GitHub / 微软 / Cloudflare 等）需要通过本机 MITM 完成优选加速。<br>下载证书并安装到「受信任的根证书颁发机构」后点击"我已安装"。</p>
  <div class="row" style="justify-content:center">
    <button class="btn" onclick="location='/panel/cert'">下载证书</button>
    <button class="btn ghost" onclick="selfCheck()">我已安装，重新检测</button>
  </div>
  <div class="state" id="portalState"></div>
  <div class="hint">不想装证书？可关闭强制门户（管理面板 → 安全卡），此时非加速域名走透明隧道无需证书。</div>
</div>

<div id="main">
<div class="grid">

<div class="card">
  <h2>运行状态</h2>
  <div class="kv"><span>版本</span><b id="kvVer">-</b></div>
  <div class="kv"><span>平台</span><b id="kvPlat">-</b></div>
  <div class="kv"><span>代理端口</span><b id="kvProxy">-</b></div>
  <div class="kv"><span>面板端口</span><b id="kvPanel">-</b></div>
  <div class="kv"><span>加速域名</span><b id="kvDom">-</b></div>
  <div class="kv"><span>优选池</span><b id="kvPool">-</b></div>
</div>

<div class="card">
  <h2>CA 证书与 PAC</h2>
  <div class="kv"><span>证书信任</span><b id="kvCert"><span class="dot y"></span>检测中…</b></div>
  <div class="row"><button class="btn sm" onclick="location='/panel/cert'">下载证书</button>
  <button class="btn sm ghost" onclick="selfCheck()">重新自检</button>
  <a class="btn sm ghost" style="text-decoration:none" href="/pac" target="_blank">打开 PAC</a></div>
  <div class="hint">浏览器代理指向 <b id="proxyHint">-</b>，或使用 PAC 自动分流：加速域名走代理，其余直连。</div>
</div>

<div class="card">
  <h2>系统代理（自动接管）</h2>
  <div class="kv"><span>接管状态</span><b id="kvSysProxy"><span class="dot y"></span>检测中…</b></div>
  <div class="kv"><span>PAC 地址</span><b id="kvPacUrl">-</b></div>
  <div class="row"><span style="font-size:13px">启动时自动设置、退出时自动还原</span>
  <select id="spMode"><option value="true">开启</option><option value="false">关闭</option></select>
  <button class="btn sm" onclick="saveSimple('auto_sys_proxy','spMode','spState')">保存</button></div>
  <div class="state" id="spState"></div>
  <div class="hint">开启后系统代理自动指向 PAC：<b>加速域名走代理，其余全部直连</b>，不接管你的全部流量。浏览器无需任何手动配置。</div>
</div>

<div class="card">
  <h2>强制门户</h2>
  <div class="row"><span style="font-size:13px">未装证书的设备访问 https 网站时引导安装</span>
  <select id="captiveMode"><option value="true">开启</option><option value="false">关闭</option></select>
  <button class="btn sm" onclick="saveSimple('captive_portal','captiveMode','captiveState')">保存</button></div>
  <div class="state" id="captiveState"></div>
  <div class="hint">开启后本机代理端口对所有 https 站点做引导（非加速域名装证后正常转发）；关闭后仅加速域名需要证书。</div>
</div>

<div class="card">
  <h2>智能优选</h2>
  <div class="row"><span style="font-size:13px">无法访问的网站自动纳入优选</span>
  <select id="fbMode"><option value="true">开启</option><option value="false">关闭</option></select>
  <span style="font-size:13px">上限</span><input type="number" id="fbMax" style="width:64px">
  <button class="btn sm" onclick="saveFallback()">保存</button></div>
  <div class="state" id="fbState"></div>
  <div class="kv"><span>动态优选域名（<span id="fbCount">0</span>）</span><b></b></div>
  <div id="fbList"></div>
  <div class="hint">连续 3 次转发失败的动态域名自动移除并拉黑 24h，防止流量爆炸。</div>
</div>

<div class="card">
  <h2>DoH 解析节点（多节点冗余）</h2>
  <div id="dohList"></div>
  <div class="row"><button class="btn sm" onclick="saveDoh()">保存节点</button><span class="state" id="dohState"></span></div>
  <div class="hint">全部直连 IP 并行查询聚合，任一节点存活即可解析；上游 DNS：<b id="upDns">-</b></div>
</div>

<div class="card">
  <h2>流量 Top10</h2>
  <table id="flowTable"><tr><td colspan="2">暂无数据</td></tr></table>
</div>

</div>
</div>
<footer>gofastgithub —— fastgithub 的 Go 轻量复刻 · 优选直连 + MITM + DNS 分流</footer>
</div>

<script>
function toggleTheme(){
  var h=document.documentElement;
  var t=h.getAttribute('data-theme')==='dark'?'light':'dark';
  h.setAttribute('data-theme',t);
  try{localStorage.setItem('gfg-theme',t)}catch(e){}
}
try{var t=localStorage.getItem('gfg-theme');if(t)document.documentElement.setAttribute('data-theme',t)}catch(e){}

function enterPanel(ok){
  document.getElementById('main').classList.toggle('hide',!ok);
  document.getElementById('portal').classList.toggle('on',!ok);
  var el=document.getElementById('kvCert');
  if(ok){el.innerHTML='<span class="dot g"></span>已受信任'}else{el.innerHTML='<span class="dot r"></span>未受信任'}
  if(ok)loadStatus();
}
function selfCheck(){
  var st=document.getElementById('portalState');
  st.textContent='正在检测 github.com 的 HTTPS…';
  fetch('https://github.com/favicon.ico',{mode:'no-cors',cache:'no-store'}).then(function(){
    fetch('/panel/api/cert-ok',{method:'POST'}).then(function(){
      st.textContent='✅ 证书受信任，已放行本设备（24 小时）';
      enterPanel(true);
    });
  }).catch(function(){
    fetch('/panel/api/cert-fail',{method:'POST'});
    st.innerHTML='❌ 证书未受信任——请下载证书并安装到"受信任的根证书颁发机构"后重试';
  });
}
function fmtBytes(n){
  if(n>=1073741824)return (n/1073741824).toFixed(2)+' GB';
  if(n>=1048576)return (n/1048576).toFixed(1)+' MB';
  if(n>=1024)return (n/1024).toFixed(1)+' KB';
  return n+' B';
}
function loadStatus(){
  fetch('/panel/api/status').then(function(r){return r.json()}).then(function(s){
    document.getElementById('ver').textContent=s.version||'';
    document.getElementById('kvVer').textContent=s.version||'-';
    document.getElementById('kvPlat').textContent=s.platform||'-';
    document.getElementById('kvProxy').textContent=s.listen.proxy;
    document.getElementById('kvPanel').textContent=s.listen.panel;
    document.getElementById('kvDom').textContent=s.domainCount;
    document.getElementById('kvPool').textContent=s.poolSize+' 域';
    document.getElementById('proxyHint').textContent=location.hostname+':'+s.listen.proxy;
    document.getElementById('upDns').textContent=s.upstreamDNS||'-';
    document.getElementById('captiveMode').value=String(s.captivePortal!==false);
    document.getElementById('spMode').value=String(s.sysProxy===true);
    document.getElementById('kvPacUrl').textContent=s.sysProxyPac||'-';
    var sp=document.getElementById('kvSysProxy');
    if(s.sysProxy===true){sp.innerHTML='<span class="dot g"></span>已接管（退出自动还原）'}
    else{sp.innerHTML='<span class="dot r"></span>未接管（请手动设置 PAC 或开启上面的开关）'}
    document.getElementById('fbMode').value=String(s.autoFallback!==false);
    document.getElementById('fbMax').value=s.autoFbMax||10;
    var dyn=s.dynamicDomains||[];
    document.getElementById('fbCount').textContent=dyn.length;
    var fl=document.getElementById('fbList');
    fl.innerHTML='';
    if(!dyn.length){fl.innerHTML='<span class="pill">暂无</span>';}
    dyn.forEach(function(d){
      var b=document.createElement('span');b.className='pill';b.textContent=d;
      var x=document.createElement('a');x.href='javascript:void(0)';x.textContent=' ✕';
      x.style.color='var(--bad)';x.onclick=function(){
        fetch('/panel/api/fallback-remove',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({host:d})}).then(loadStatus);
      };
      b.appendChild(x);fl.appendChild(b);
    });
    var dl=document.getElementById('dohList');dl.innerHTML='';
    var eps=s.dohEndpoints||[];
    eps.forEach(function(ep){
      var lab=document.createElement('label');lab.className='chk';
      var cb=document.createElement('input');cb.type='checkbox';cb.value=ep;cb.checked=true;
      lab.appendChild(cb);lab.appendChild(document.createTextNode(ep));
      dl.appendChild(lab);
    });
    var ft=document.getElementById('flowTable');
    var top=s.flowTop||[];
    if(!top.length){ft.innerHTML='<tr><td colspan="2">暂无数据（走几笔流量后刷新）</td></tr>';}
    else{
      ft.innerHTML='';
      top.forEach(function(t){
        var tr=document.createElement('tr');
        tr.innerHTML='<td>'+t.H+'</td><td>↑'+fmtBytes(t.U)+' ↓'+fmtBytes(t.D)+'</td>';
        ft.appendChild(tr);
      });
    }
    enterPanel(s.certTrusted===true);
  }).catch(function(e){document.getElementById('kvVer').textContent='读取失败'});
}
function saveSimple(key,selId,stateId){
  var v=document.getElementById(selId).value;
  var el=document.getElementById(stateId);
  el.textContent='保存中…';el.className='';
  fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({key:key,value:v==='true'})})
  .then(function(r){if(!r.ok)throw new Error(r.status);el.textContent='✅ 已保存并即时生效';el.className='okmsg';loadStatus()})
  .catch(function(e){el.textContent='❌ 保存失败 '+e;el.className='badmsg'});
}
function saveFallback(){
  var el=document.getElementById('fbState');
  var max=parseInt(document.getElementById('fbMax').value||'10',10);
  el.textContent='保存中…';el.className='';
  fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({key:'auto_fallback',value:document.getElementById('fbMode').value==='true'})})
  .then(function(){return fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({key:'auto_fallback_max',value:max})})})
  .then(function(r){if(!r.ok)throw new Error(r.status);el.textContent='✅ 已保存';el.className='okmsg';loadStatus()})
  .catch(function(e){el.textContent='❌ 保存失败 '+e;el.className='badmsg'});
}
function saveDoh(){
  var el=document.getElementById('dohState');
  var eps=[].slice.call(document.querySelectorAll('#dohList input:checked')).map(function(c){return c.value});
  el.textContent='保存中…';el.className='';
  if(!eps.length){el.textContent='至少保留一个节点';el.className='badmsg';return}
  fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({key:'doh',value:eps})})
  .then(function(r){if(!r.ok)throw new Error(r.status);el.textContent='✅ 已保存 '+eps.length+' 节点';el.className='okmsg';loadStatus()})
  .catch(function(e){el.textContent='❌ 保存失败 '+e;el.className='badmsg'});
}
loadStatus();
</script>
</body>
</html>`
