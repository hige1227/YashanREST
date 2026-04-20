package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterConsoleRoutes serves the developer console UI.
func RegisterConsoleRoutes(r *gin.Engine) {
	r.GET("/console", serveConsole)
	r.GET("/console/*filepath", serveConsole)
}

func serveConsole(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, consoleHTML)
}

const consoleHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>YashanRest Console</title>
<style>
:root {
  --bg-primary:#0a0e17;--bg-secondary:#111827;--bg-tertiary:#1a2332;
  --accent:#00f0ff;--accent-dim:#00a3b0;
  --text-primary:#e2e8f0;--text-secondary:#94a3b8;--border:#1e3a5f;
  --success:#00ff88;--warning:#ffb800;--error:#ff3366;
}
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:'Segoe UI',system-ui,sans-serif;background:var(--bg-primary);color:var(--text-primary);overflow:hidden;height:100vh}
.env-bar{height:4px;background:var(--accent);width:100%}
.header{display:flex;align-items:center;justify-content:space-between;padding:8px 16px;background:var(--bg-secondary);border-bottom:1px solid var(--border)}
.header h1{font-size:16px;font-weight:600;color:var(--accent);letter-spacing:1px}
.header .env-tag{font-size:11px;padding:2px 8px;border-radius:4px;background:rgba(0,240,255,0.1);color:var(--accent);border:1px solid var(--accent-dim)}
.tabs{display:flex;background:var(--bg-secondary);border-bottom:1px solid var(--border)}
.tab{padding:8px 20px;font-size:13px;cursor:pointer;border-bottom:2px solid transparent;color:var(--text-secondary);transition:all 0.15s}
.tab:hover{color:var(--text-primary);background:var(--bg-tertiary)}
.tab.active{color:var(--accent);border-bottom-color:var(--accent)}
.main{height:calc(100vh - 80px);overflow:auto;padding:16px}
.panel{display:none}
.panel.active{display:block}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:12px;margin-bottom:20px}
.stat-card{background:var(--bg-secondary);border:1px solid var(--border);border-radius:8px;padding:16px}
.stat-card .label{font-size:11px;color:var(--text-secondary);text-transform:uppercase;letter-spacing:1px}
.stat-card .value{font-size:28px;font-weight:700;color:var(--accent);margin-top:4px}
.table-grid{display:grid;grid-template-columns:250px 1fr;gap:16px;height:calc(100vh - 160px)}
.table-list{background:var(--bg-secondary);border:1px solid var(--border);border-radius:8px;overflow:auto}
.table-list-item{padding:8px 12px;cursor:pointer;font-size:13px;border-bottom:1px solid var(--border);display:flex;align-items:center;gap:8px}
.table-list-item:hover{background:var(--bg-tertiary)}
.table-list-item.active{background:rgba(0,240,255,0.1);color:var(--accent)}
.table-list-item .badge{font-size:10px;padding:1px 6px;border-radius:3px;background:var(--bg-tertiary);color:var(--text-secondary)}
.table-list-item .badge.view{color:var(--warning)}
.table-detail{background:var(--bg-secondary);border:1px solid var(--border);border-radius:8px;overflow:auto;padding:16px}
.col-table{width:100%;border-collapse:collapse;font-size:13px}
.col-table th{text-align:left;padding:6px 8px;border-bottom:1px solid var(--border);color:var(--text-secondary);font-size:11px;text-transform:uppercase}
.col-table td{padding:6px 8px;border-bottom:1px solid var(--border)}
.col-table .pk{color:var(--warning);font-weight:600}
.sql-area{display:flex;flex-direction:column;height:calc(100vh - 160px)}
.sql-editor{font-family:'JetBrains Mono','Fira Code','Consolas',monospace;background:var(--bg-primary);color:var(--accent);border:1px solid var(--border);border-radius:6px 6px 0 0;padding:12px;font-size:13px;line-height:1.6;resize:none;outline:none;flex:1}
.sql-editor:focus{border-color:var(--accent-dim)}
.sql-actions{display:flex;gap:8px;padding:8px;background:var(--bg-secondary);border:1px solid var(--border);border-top:none;border-radius:0 0 6px 6px}
.result-area{background:var(--bg-secondary);border:1px solid var(--border);border-radius:6px;margin-top:12px;overflow:auto;max-height:40%;font-size:12px}
.result-table{width:100%;border-collapse:collapse}
.result-table th{position:sticky;top:0;background:var(--bg-tertiary);text-align:left;padding:6px 8px;border-bottom:1px solid var(--border);color:var(--text-secondary);font-size:11px}
.result-table td{padding:4px 8px;border-bottom:1px solid var(--border);white-space:nowrap;max-width:300px;overflow:hidden;text-overflow:ellipsis}
.api-explorer{height:calc(100vh - 160px);display:flex;flex-direction:column;gap:12px}
.api-form{background:var(--bg-secondary);border:1px solid var(--border);border-radius:6px;padding:12px}
.api-form select,.api-form input{background:var(--bg-primary);color:var(--text-primary);border:1px solid var(--border);border-radius:4px;padding:6px 8px;font-size:13px;font-family:inherit}
.api-form select:focus,.api-form input:focus{outline:none;border-color:var(--accent-dim)}
.api-form .row{display:flex;gap:8px;margin-bottom:8px;align-items:center}
.api-form label{font-size:12px;color:var(--text-secondary);min-width:60px}
.btn{padding:6px 16px;border-radius:4px;border:1px solid var(--accent-dim);background:rgba(0,240,255,0.1);color:var(--accent);cursor:pointer;font-size:12px;transition:all 0.15s}
.btn:hover{background:rgba(0,240,255,0.2)}
.btn.danger{border-color:var(--error);color:var(--error);background:rgba(255,51,102,0.1)}
.btn.danger:hover{background:rgba(255,51,102,0.2)}
.btn.success{border-color:var(--success);color:var(--success);background:rgba(0,255,136,0.1)}
.response-box{font-family:'JetBrains Mono','Fira Code','Consolas',monospace;background:var(--bg-primary);color:var(--text-primary);border:1px solid var(--border);border-radius:6px;padding:12px;font-size:12px;white-space:pre-wrap;overflow:auto;flex:1}
.empty-state{display:flex;align-items:center;justify-content:center;height:100%;color:var(--text-secondary);font-size:14px}
.data-table{background:var(--bg-secondary);border:1px solid var(--border);border-radius:6px;overflow:auto;margin-top:12px;max-height:50%}
</style>
</head>
<body>
<div class="env-bar"></div>
<div class="header">
  <h1>YashanRest Console</h1>
  <span class="env-tag">DEV</span>
</div>
<div class="tabs">
  <div class="tab active" onclick="switchTab('dashboard')">Dashboard</div>
  <div class="tab" onclick="switchTab('tables')">Tables</div>
  <div class="tab" onclick="switchTab('sql')">SQL Editor</div>
  <div class="tab" onclick="switchTab('api')">API Explorer</div>
</div>
<div class="main">
  <div class="panel active" id="panel-dashboard">
    <div class="stats">
      <div class="stat-card"><div class="label">Database</div><div class="value" id="stat-db">--</div></div>
      <div class="stat-card"><div class="label">Tables</div><div class="value" id="stat-tables">--</div></div>
      <div class="stat-card"><div class="label">Views</div><div class="value" id="stat-views">--</div></div>
      <div class="stat-card"><div class="label">Version</div><div class="value" id="stat-version" style="font-size:16px">--</div></div>
    </div>
    <h3 style="color:var(--text-secondary);font-size:12px;margin-bottom:8px">QUICK ACCESS</h3>
    <div id="quick-tables" style="display:grid;grid-template-columns:repeat(auto-fill,minmax(150px,1fr));gap:8px"></div>
  </div>
  <div class="panel" id="panel-tables">
    <div class="table-grid">
      <div class="table-list" id="table-list"></div>
      <div class="table-detail" id="table-detail"><div class="empty-state">Select a table</div></div>
    </div>
  </div>
  <div class="panel" id="panel-sql">
    <div class="sql-area">
      <textarea class="sql-editor" id="sql-editor" placeholder="-- Enter SQL query (SELECT only)&#10;SELECT * FROM customers LIMIT 10;"></textarea>
      <div class="sql-actions">
        <button class="btn success" onclick="runSQL()">&#9654; Execute</button>
        <button class="btn" onclick="clearSQL()">&#10005; Clear</button>
      </div>
      <div class="result-area" id="sql-result"></div>
    </div>
  </div>
  <div class="panel" id="panel-api">
    <div class="api-explorer">
      <div class="api-form">
        <div class="row">
          <select id="api-method"><option>GET</option><option>POST</option><option>PATCH</option><option>DELETE</option></select>
          <input id="api-path" placeholder="/api/customers" style="flex:1" value="/api/customers">
          <button class="btn success" onclick="sendApi()">Send</button>
        </div>
        <div class="row">
          <label>Body:</label>
          <input id="api-body" placeholder='{"name":"Test"}' style="flex:1">
        </div>
      </div>
      <div class="response-box" id="api-response">Send a request to see the response...</div>
    </div>
  </div>
</div>
<script>
let schemaData=[];
let dbVersion='';

async function init(){
  try{
    const r=await fetch('/health');
    const d=await r.json();
    dbVersion=d.version||'unknown';
    document.getElementById('stat-db').textContent=d.db==='connected'?'Connected':'Offline';
    document.getElementById('stat-version').textContent=dbVersion;
    document.getElementById('stat-db').style.color=d.db==='connected'?'var(--success)':'var(--error)';
  }catch(e){
    document.getElementById('stat-db').textContent='Error';
    document.getElementById('stat-db').style.color='var(--error)';
  }
  loadSchema();
}

async function loadSchema(){
  try{
    const r=await fetch('/api/admin/tables');
    schemaData=await r.json();
    let tables=0,views=0;
    const quick=document.getElementById('quick-tables');
    const list=document.getElementById('table-list');
    quick.innerHTML='';list.innerHTML='';
    schemaData.forEach(t=>{
      if(t.type==='table')tables++;else views++;
      quick.innerHTML+='<button class="btn" onclick="quickQuery(\''+t.name+'\')">'+t.name+' <span style="font-size:10px;opacity:0.5">('+t.type+')</span></button>';
      const badge=t.type==='view'?'<span class="badge view">VIEW</span>':'<span class="badge">'+t.type.toUpperCase()+'</span>';
      list.innerHTML+='<div class="table-list-item" onclick="showTable(\''+t.name+'\',this)">'+t.name+' '+badge+'</div>';
    });
    document.getElementById('stat-tables').textContent=tables;
    document.getElementById('stat-views').textContent=views;
  }catch(e){console.error(e)}
}

function switchTab(name){
  document.querySelectorAll('.tab').forEach((t,i)=>{t.classList.toggle('active',['dashboard','tables','sql','api'][i]===name)});
  document.querySelectorAll('.panel').forEach(p=>p.classList.remove('active'));
  document.getElementById('panel-'+name).classList.add('active');
}

function quickQuery(name){
  switchTab('api');
  document.getElementById('api-method').value='GET';
  document.getElementById('api-path').value='/api/'+name+'?limit=20';
  sendApi();
}

function showTable(name,el){
  document.querySelectorAll('.table-list-item').forEach(i=>i.classList.remove('active'));
  el.classList.add('active');
  const t=schemaData.find(x=>x.name===name);
  if(!t)return;
  let html='<h3 style="color:var(--accent);margin-bottom:12px">'+name+' <span style="font-size:12px;color:var(--text-secondary)">('+t.type+')</span></h3>';
  html+='<table class="col-table"><tr><th>Column</th><th>Type</th><th>Nullable</th><th>PK</th></tr>';
  t.columns.sort((a,b)=>a.position-b.position).forEach(c=>{
    html+='<tr><td'+(c.is_pk?' class="pk"':'')+'>'+c.name+'</td><td>'+c.type+'</td><td>'+(c.nullable?'YES':'NO')+'</td><td>'+(c.is_pk?'&#11088;':'')+'</td></tr>';
  });
  html+='</table>';
  html+='<div style="margin-top:12px"><button class="btn" onclick="quickQuery(\''+name+'\')">Query Data</button></div>';
  document.getElementById('table-detail').innerHTML=html;
}

async function runSQL(){
  const sql=document.getElementById('sql-editor').value.trim();
  if(!sql)return;
  const res=document.getElementById('sql-result');
  res.innerHTML='<div style="padding:12px;color:var(--accent)">Executing...</div>';
  try{
    const r=await fetch('/api/admin/query',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({sql})});
    const d=await r.json();
    if(d.message){res.innerHTML='<div style="padding:12px;color:var(--error)">'+d.message+'<br><small>'+((d.hint||''))+'</small></div>';return}
    let html='<table class="result-table"><tr>';
    (d.columns||[]).forEach(c=>{html+='<th>'+c.name+'</th>'});
    html+='</tr>';
    (d.rows||[]).forEach(row=>{html+='<tr>';(d.columns||[]).forEach(c=>{html+='<td>'+(row[c.name]!==null?row[c.name]:'<span style="color:var(--text-secondary)">NULL</span>')+'</td>'});html+='</tr>'});
    html+='</table><div style="padding:6px 8px;font-size:11px;color:var(--text-secondary)">'+d.count+' row(s)</div>';
    res.innerHTML=html;
  }catch(e){res.innerHTML='<div style="padding:12px;color:var(--error)">'+e.message+'</div>'}
}

function clearSQL(){document.getElementById('sql-editor').value='';document.getElementById('sql-result').innerHTML=''}

async function sendApi(){
  const method=document.getElementById('api-method').value;
  const path=document.getElementById('api-path').value;
  const body=document.getElementById('api-body').value;
  const res=document.getElementById('api-response');
  res.textContent='Sending...';
  try{
    const opts={method,headers:{'Content-Type':'application/json'}};
    if(body&&(method==='POST'||method==='PATCH'))opts.body=body;
    const r=await fetch(path,opts);
    const ct=r.headers.get('content-type')||'';
    let data;
    if(ct.includes('json')){data=await r.json()}else{data=await r.text()}
    res.textContent=method+' '+path+'\nStatus: '+r.status+' '+r.statusText+'\n\n'+(typeof data==='string'?data:JSON.stringify(data,null,2));
  }catch(e){res.textContent='Error: '+e.message}
}

init();
</script>
</body>
</html>`
