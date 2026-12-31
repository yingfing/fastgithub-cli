namespace FastGithub.HttpServer.HttpMiddlewares
{
    /// <summary>
    /// Web 面板页面（Fluent Design 风格，与 wbspy 面板一致）
    /// </summary>
    static class PanelHtml
    {
        public const string Html = @"<!DOCTYPE html>
<html lang=""zh-CN"">
<head>
<meta charset=""utf-8"">
<meta name=""viewport"" content=""width=device-width, initial-scale=1"">
<title>FastGithub 控制面板</title>
<style>
:root{
  --bg:#202020; --card:#2b2b2b;
  --panel:rgba(255,255,255,.045); --panel-2:rgba(255,255,255,.08);
  --line:rgba(255,255,255,.087); --line-soft:rgba(255,255,255,.05);
  --text:#ffffff; --dim:rgba(255,255,255,.603);
  --accent:#4cc2ff; --accent-solid:#0078d4; --btn-fg:#ffffff;
  --ok:#6ccb5f; --warn:#ffd426; --bad:#ff99a4;
  --chip-bg:rgba(255,255,255,.07); --chip-fg:#c8d6e5;
  --input-bg:rgba(255,255,255,.06);
  --hover:rgba(255,255,255,.045); --kv:rgba(255,255,255,.035);
  --shadow:0 4px 14px rgba(0,0,0,.28); --r:8px;
}
:root[data-theme=""light""]{
  --bg:#f3f3f3; --card:#ffffff;
  --panel:rgba(0,0,0,.025); --panel-2:rgba(0,0,0,.05);
  --line:rgba(0,0,0,.08); --line-soft:rgba(0,0,0,.05);
  --text:#1b1b1b; --dim:#616161;
  --accent:#0078d4; --accent-solid:#0078d4; --btn-fg:#ffffff;
  --ok:#0f7b0f; --warn:#e2aa00; --bad:#c50f1f;
  --chip-bg:rgba(0,0,0,.045); --chip-fg:#424242;
  --input-bg:#ffffff;
  --hover:rgba(0,0,0,.035); --kv:rgba(0,0,0,.028);
  --shadow:0 2px 6px rgba(0,0,0,.1);
}
*{box-sizing:border-box;margin:0;padding:0}
body{background:var(--bg);color:var(--text);
  font:14px/1.6 ""Segoe UI Variable Text"",""Segoe UI"",-apple-system,
  ""Microsoft YaHei UI"",""Microsoft YaHei"",""PingFang SC"",sans-serif;
  min-height:100vh;padding:24px}
.wrap{max-width:820px;margin:0 auto}
header{display:flex;align-items:center;gap:14px;margin-bottom:20px}
header .logo{width:44px;height:44px;border-radius:8px;display:grid;place-items:center;font-size:22px;
  background:var(--accent-solid);box-shadow:var(--shadow)}
h1{font-size:19px;font-weight:600}
header .sub{color:var(--dim);font-size:12px}
#themeBtn{background:transparent;border:1px solid var(--line);color:var(--dim);width:34px;height:34px;
  border-radius:6px;cursor:pointer;font-size:15px;margin-left:auto;transition:.15s}
#themeBtn:hover{background:var(--panel-2);color:var(--text)}
.card{background:var(--panel);border:1px solid var(--line);border-radius:var(--r);
  padding:20px;margin-bottom:16px;backdrop-filter:blur(18px)}
.card h2{font-size:14px;font-weight:600;margin-bottom:12px;display:flex;align-items:center;gap:8px}
.card h2 .tag{font-size:11px;color:var(--dim);font-weight:400;margin-left:auto}
.kv{display:flex;justify-content:space-between;padding:7px 10px;border-radius:4px;font-size:12.5px}
.kv:nth-child(odd){background:var(--kv)}
.kv b{font-weight:600}
.dot{width:8px;height:8px;border-radius:50%;display:inline-block;margin-right:6px}
.dot.g{background:var(--ok)} .dot.y{background:var(--warn)} .dot.r{background:var(--bad)}
.btn{background:var(--accent-solid);border:0;color:var(--btn-fg);padding:8px 18px;border-radius:4px;
  cursor:pointer;font-size:12.5px;font-weight:600;transition:.15s}
.btn:hover{filter:brightness(1.1)} .btn:disabled{opacity:.45;cursor:not-allowed}
.btn.ghost{background:var(--panel-2);border:1px solid var(--line);color:var(--text);font-weight:400}
.row{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
.hint{color:var(--dim);font-size:12px;margin-top:8px;line-height:1.7}
.dohitem{display:flex;align-items:center;gap:8px;font-size:13px;padding:6px 10px;margin-bottom:4px;border:1px solid var(--line);border-radius:8px;cursor:pointer;user-select:none}
.dohitem:hover{border-color:var(--accent)}
.dohitem input{accent-color:var(--accent)}
.dohip{margin-left:auto;color:var(--dim);font-family:Consolas,monospace;font-size:12px}
code{background:var(--panel-2);padding:1px 6px;border-radius:5px;font-size:12px}
#portal{display:none}
#portal.on{display:block}
#portal .box{text-align:center;padding:12px 0}
#portal .box .big{font-size:34px;margin-bottom:10px}
#portal .box p{color:var(--dim);font-size:13px;margin:8px 0 16px;line-height:1.8}
#checkState{font-size:12px;color:var(--dim);margin-top:10px}
#checkState.ok{color:var(--ok)} #checkState.bad{color:var(--bad)}
select{background:var(--input-bg);border:1px solid var(--line);border-radius:4px;color:var(--text);
  padding:6px 10px;font-size:13px;outline:none}
#saveState{font-size:12px;margin-left:8px}
#saveState.ok{color:var(--ok)} #saveState.bad{color:var(--bad)}
</style>
</head>
<body>
<div class=""wrap"">
<header>
  <div class=""logo"">⚡</div>
  <div>
    <h1>FastGithub 控制面板</h1>
    <div class=""sub"">GitHub / 微软优选 · 自签证书 · PAC 分流</div>
  </div>
  <button id=""themeBtn"" onclick=""toggleTheme()"" title=""切换主题"">🌓</button>
</header>

<div id=""portal"" class=""card"">
  <div class=""box"">
    <div class=""big"">🔒</div>
    <h2 style=""justify-content:center"">首次连接：请安装本代理的自签证书</h2>
    <p>本代理通过自签 CA 解密 GitHub / 微软的 HTTPS 流量进行加速。<br>
    未安装证书时 HTTPS 网站会打不开（这就是你看到的""强制门户""页面）。<br>
    下载证书并安装到""受信任的根证书颁发机构""后，本门户会自动放行。</p>
    <div class=""row"" style=""justify-content:center"">
      <a href=""/panel/cert""><button class=""btn"">📥 下载证书 (fastgithub.cer)</button></a>
      <button class=""btn ghost"" onclick=""recheck()"">我已安装，重新检测</button>
    </div>
    <div id=""checkState"">正在检测证书信任状态…</div>
    <div class=""hint"">Windows：双击 cer → 安装证书 → 本地计算机 → 受信任的根证书颁发机构<br>
    Android：设置 → 加密与凭据 → 安装证书 → CA 证书<br>
    iOS：下载描述文件 → 设置里安装 → 通用/关于本机 → 证书信任设置里开启</div>
  </div>
</div>

<div id=""main"" style=""display:none"">
<div class=""card"">
  <h2>运行状态 <span class=""tag"" id=""statusTag"">—</span></h2>
  <div class=""kv""><span>HTTPS 解密</span><span id=""kvCert""><span class=""dot y""></span>检测中…</span></div>
  <div class=""kv""><span>HTTP 代理端口</span><span><b id=""kvPort"">—</b></span></div>
  <div class=""kv""><span>监听地址</span><span id=""kvListen"">—</span></div>
  <div class=""kv""><span>DNS 解析模式</span><span id=""kvDns"">—</span></div>
  <div class=""kv""><span>加速域名条数</span><span id=""kvDomains"">—</span></div>
  <div class=""kv""><span>流量（上行 / 下行）</span><span id=""kvFlow"">—</span></div>
</div>

<div class=""card"">
  <h2>证书</h2>
  <div class=""row"">
    <a href=""/panel/cert""><button class=""btn"">📥 下载 CA 证书</button></a>
    <button class=""btn ghost"" onclick=""recheck()"">重新检测信任状态</button>
  </div>
  <div class=""hint"">已安装的设备上 HTTPS 加速自动生效；新设备第一次用代理会看到本门户。</div>
</div>

<div class=""card"">
  <h2>PAC 分流</h2>
  <div class=""kv""><span>PAC 地址（给其它设备的自动代理配置）</span><span><b><code id=""pacUrl"">—</code></b></span></div>
  <div class=""hint"">PAC 按加速域名清单分流：GitHub / 微软等走本代理，其余直连。<br>
  也可以在设备上直接设置手动 HTTP 代理：<code id=""manualProxy"">—</code>（全部流量走代理）。</div>
</div>

<div class=""card"">
  <h2>强制门户</h2>
  <div class=""row"">
    <span style=""color:var(--dim);font-size:12.5px"">未装证书设备的明文网页自动引导到本面板</span>
    <select id=""captiveMode"">
      <option value=""true"">开启（推荐）</option>
      <option value=""false"">关闭</option>
    </select>
    <button class=""btn sm"" onclick=""saveCaptive()"">保存</button>
    <span id=""captiveState""></span>
  </div>
  <div class=""hint"">开启后：设备配了本代理但未装证书时，访问任何 http 网页都会先跳到证书引导页；证书自检通过后按设备记忆放行（24 小时）。https 连接不会被劫持，不影响正常上网。</div>
</div>

<div class=""card"">
  <h2>智能优选</h2>
  <div class=""kv""><span>动态纳入的域名</span><span><b id=""kvAuto"">—</b></span></div>
  <div class=""row"">
    <span style=""color:var(--dim);font-size:12.5px"">无法访问的网站自动纳入优选转发</span>
    <select id=""autoMode"">
      <option value=""true"">开启</option>
      <option value=""false"">关闭</option>
    </select>
    <button class=""btn sm"" onclick=""saveAuto()"">保存</button>
    <span id=""autoState""></span>
  </div>
  <div class=""hint"">网站超时/连接重置等无法访问时，自动将其纳入优选通道（走 DoH 解析 + IP 测速直连）。动态域名上限默认 10 个，连续 3 次失败的域名移除并拉黑 24 小时，防止流量爆炸。关闭后维持原行为。</div>
</div>

<div class=""card"">
  <h2>DNS 解析</h2>
  <div class=""row"">
    <span style=""color:var(--dim);font-size:12.5px"">解析模式</span>
    <select id=""dnsMode"" onchange=""toggleDohList()"">
      <option value=""doh"">多节点 DoH（直连 IP，推荐，解决解析卡死）</option>
      <option value=""dnscrypt"">dnscrypt-proxy（内置，默认）</option>
    </select>
    <button class=""btn sm"" onclick=""saveDns()"">保存</button>
    <span id=""saveState""></span>
  </div>
  <div id=""dohList"" style=""margin-top:10px"">
    <div style=""color:var(--dim);font-size:12.5px;margin-bottom:6px"">DoH 节点（勾选即启用，多选并行查询互为备份，无单点故障）</div>
    <label class=""dohitem""><input type=""checkbox"" class=""dohck"" value=""https://1.1.1.1/dns-query"" checked> Cloudflare 主 <span class=""dohip"">1.1.1.1</span></label>
    <label class=""dohitem""><input type=""checkbox"" class=""dohck"" value=""https://1.0.0.1/dns-query"" checked> Cloudflare 备 <span class=""dohip"">1.0.0.1</span></label>
    <label class=""dohitem""><input type=""checkbox"" class=""dohck"" value=""https://8.8.8.8/dns-query"" checked> Google 主 <span class=""dohip"">8.8.8.8</span></label>
    <label class=""dohitem""><input type=""checkbox"" class=""dohck"" value=""https://8.8.4.4/dns-query"" checked> Google 备 <span class=""dohip"">8.8.4.4</span></label>
    <label class=""dohitem""><input type=""checkbox"" class=""dohck"" value=""https://223.5.5.5/dns-query"" checked> 阿里 AliDNS <span class=""dohip"">223.5.5.5</span></label>
    <label class=""dohitem""><input type=""checkbox"" class=""dohck"" value=""https://120.53.53.53/dns-query"" checked> 腾讯 DNSPod <span class=""dohip"">120.53.53.53</span></label>
  </div>
  <div class=""hint"">DoH 节点全部直连 IP 不依赖域名解析；所有勾选节点并行查询、结果聚合去重，任一节点存活即可解析，全部失败自动回退内置 dnscrypt。切换后立即生效，无需重启。</div>
</div>
</div>

</div>
<script>
function toggleTheme(){
  const r=document.documentElement;
  const next=r.getAttribute('data-theme')==='light'?'dark':'light';
  r.setAttribute('data-theme',next);
  try{localStorage.setItem('fg-theme',next)}catch(e){}
}
try{const t=localStorage.getItem('fg-theme');if(t)document.documentElement.setAttribute('data-theme',t)}catch(e){}

function fmt(n){if(n>=1073741824)return (n/1073741824).toFixed(2)+' GB';if(n>=1048576)return (n/1048576).toFixed(1)+' MB';if(n>=1024)return (n/1024).toFixed(1)+' KB';return n+' B'}

async function loadStatus(){
  try{
    const r=await fetch('/panel/api/status');const s=await r.json();
    document.getElementById('kvPort').textContent=s.port;
    document.getElementById('kvListen').textContent=s.listen+(s.listen==='localhost'?'（仅本机）':'（局域网）');
    document.getElementById('kvDns').textContent=s.dnsMode==='doh'?'多节点 DoH':'dnscrypt-proxy';
    document.getElementById('dnsMode').value=s.dnsMode;
    document.getElementById('captiveMode').value=String(s.captivePortal!==false);
    document.getElementById('autoMode').value=String(s.autoFallback!==false);
    document.getElementById('kvAuto').textContent=s.autoFallbackCount+' / '+s.autoFallbackMax;
    if(Array.isArray(s.dohEndpoints)&&s.dohEndpoints.length){
      document.querySelectorAll('.dohck').forEach(c=>{c.checked=s.dohEndpoints.includes(c.value)});
    }
    toggleDohList();
    document.getElementById('kvDomains').textContent=s.domains;
    document.getElementById('kvFlow').textContent=fmt(s.upBytes)+' / '+fmt(s.downBytes);
    document.getElementById('statusTag').textContent='运行中';
    document.getElementById('pacUrl').textContent=location.protocol+'//'+location.host+'/pac';
    document.getElementById('manualProxy').textContent=location.hostname+':'+s.port;
  }catch(e){document.getElementById('statusTag').textContent='不可用'}
}

// 证书信任自检：向 github.com 发一个 no-cors 请求，
// resolve = 设备信任了自签 CA（或拦截模式生效）；reject = 未信任 → 显示门户
async function checkCert(){
  const el=document.getElementById('checkState');
  el.textContent='正在检测证书信任状态…';el.className='';
  try{
    await fetch('https://github.com/favicon.ico?_='+Date.now(),{mode:'no-cors',cache:'no-store'});
    el.textContent='✅ 检测通过：证书已受信任，加速已生效';el.className='ok';
    enterPanel(true);
  }catch(e){
    el.textContent='❌ 检测失败：证书未安装或不受信任，请先下载安装';el.className='bad';
    enterPanel(false);
  }
}
function recheck(){
  try{localStorage.removeItem('fg-cert-ok')}catch(e){}
  checkCert();
}
function enterPanel(ok){
  try{localStorage.setItem('fg-cert-ok', ok?'1':'0')}catch(e){}
  document.getElementById('main').style.display=ok?'block':'none';
  document.getElementById('portal').classList.toggle('on', !ok);
  document.getElementById('kvCert').innerHTML=ok?'<span class=""dot g""></span>已受信任':'<span class=""dot r""></span>未受信任';
  // 上报自检结果：服务端按客户端 IP 记忆，决定是否继续强制门户引导
  fetch('/panel/api/cert-'+(ok?'ok':'fail'),{method:'POST'}).catch(()=>{});
  if(ok)loadStatus();
}
// 页面加载：若此前检测通过则直接进面板，否则走门户检测
(async function(){
  try{if(localStorage.getItem('fg-cert-ok')==='1'){enterPanel(true);return}}catch(e){}
  checkCert();
})();

async function saveDns(){
  const v=document.getElementById('dnsMode').value;
  const el=document.getElementById('saveState');
  el.textContent='保存中…';el.className='';
  try{
    const r=await fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
      body:JSON.stringify({key:'FastGithub:DnsMode',value:v})});
    if(!r.ok)throw new Error(await r.text());
    if(v==='doh'){
      const eps=[...document.querySelectorAll('.dohck:checked')].map(c=>c.value);
      if(!eps.length)throw new Error('至少勾选一个 DoH 节点');
      const r2=await fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
        body:JSON.stringify({key:'FastGithub:DohEndpoints',value:eps})});
      if(!r2.ok)throw new Error(await r2.text());
    }
    el.textContent='✅ 已保存并即时生效';el.className='ok';
    loadStatus();
  }catch(e){el.textContent='❌ 保存失败：'+e.message;el.className='bad'}
}
function toggleDohList(){
  const show=document.getElementById('dnsMode').value==='doh';
  document.getElementById('dohList').style.display=show?'block':'none';
}
async function saveCaptive(){
  const v=document.getElementById('captiveMode').value;
  const el=document.getElementById('captiveState');
  el.textContent='保存中…';el.className='';
  try{
    const r=await fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
      body:JSON.stringify({key:'FastGithub:CaptivePortal',value:v})});
    if(!r.ok)throw new Error(await r.text());
    el.textContent='✅ 已保存并即时生效';el.className='ok';
    loadStatus();
  }catch(e){el.textContent='❌ 保存失败：'+e.message;el.className='bad'}
}
async function saveAuto(){
  const v=document.getElementById('autoMode').value;
  const el=document.getElementById('autoState');
  el.textContent='保存中…';el.className='';
  try{
    const r=await fetch('/panel/api/config',{method:'POST',headers:{'Content-Type':'application/json'},
      body:JSON.stringify({key:'FastGithub:AutoFallback',value:v})});
    if(!r.ok)throw new Error(await r.text());
    el.textContent='✅ 已保存并即时生效';el.className='ok';
    loadStatus();
  }catch(e){el.textContent='❌ 保存失败：'+e.message;el.className='bad'}
}
</script>
</body>
</html>";
    }
}
