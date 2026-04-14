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
    --bg-primary: #0a0e17;
    --bg-secondary: #111827;
    --bg-tertiary: #1a2332;
    --accent: #00f0ff;
    --accent-dim: #00a3b0;
    --text-primary: #e2e8f0;
    --text-secondary: #94a3b8;
    --border: #1e3a5f;
    --success: #00ff88;
    --warning: #ffb800;
    --error: #ff3366;
    --env-dev: #00f0ff;
    --env-staging: #ffb800;
    --env-prod: #ff3366;
  }
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body {
    font-family: 'Segoe UI', system-ui, sans-serif;
    background: var(--bg-primary);
    color: var(--text-primary);
    overflow: hidden;
    height: 100vh;
  }
  .env-bar {
    height: 4px;
    background: var(--env-dev);
    width: 100%;
  }
  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 16px;
    background: var(--bg-secondary);
    border-bottom: 1px solid var(--border);
  }
  .header h1 {
    font-size: 16px;
    font-weight: 600;
    color: var(--accent);
    letter-spacing: 1px;
  }
  .header .env-tag {
    font-size: 11px;
    padding: 2px 8px;
    border-radius: 4px;
    background: rgba(0, 240, 255, 0.1);
    color: var(--accent);
    border: 1px solid var(--accent-dim);
  }
  .main-container {
    display: flex;
    height: calc(100vh - 44px);
  }
  .sidebar {
    width: 240px;
    background: var(--bg-secondary);
    border-right: 1px solid var(--border);
    overflow-y: auto;
    padding: 8px;
  }
  .sidebar h3 {
    font-size: 11px;
    text-transform: uppercase;
    color: var(--text-secondary);
    padding: 8px 8px 4px;
    letter-spacing: 1px;
  }
  .sidebar-item {
    padding: 6px 12px;
    font-size: 13px;
    cursor: pointer;
    border-radius: 4px;
    transition: background 0.15s;
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .sidebar-item:hover { background: var(--bg-tertiary); }
  .sidebar-item.active { background: rgba(0, 240, 255, 0.1); color: var(--accent); }
  .sidebar-item .icon { font-size: 12px; color: var(--accent-dim); }
  .content-area {
    flex: 1;
    display: flex;
    flex-direction: column;
  }
  .split-pane {
    flex: 1;
    display: flex;
    overflow: hidden;
  }
  .pane {
    overflow: auto;
    padding: 16px;
  }
  .pane-left {
    flex: 6;
    border-right: 1px solid var(--border);
  }
  .pane-right {
    flex: 4;
    background: var(--bg-secondary);
  }
  .pane h2 {
    font-size: 14px;
    font-weight: 600;
    color: var(--text-secondary);
    margin-bottom: 12px;
  }
  .sql-editor {
    font-family: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;
    background: var(--bg-primary);
    color: var(--accent);
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 12px;
    font-size: 13px;
    line-height: 1.6;
    width: 100%;
    min-height: 200px;
    resize: vertical;
    outline: none;
  }
  .sql-editor:focus { border-color: var(--accent-dim); }
  .api-url {
    font-family: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;
    background: var(--bg-primary);
    color: var(--success);
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 10px 12px;
    font-size: 13px;
    width: 100%;
    margin-bottom: 12px;
  }
  .response-box {
    font-family: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;
    background: var(--bg-primary);
    color: var(--text-primary);
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 12px;
    font-size: 12px;
    min-height: 150px;
    white-space: pre-wrap;
    overflow: auto;
  }
  .btn {
    padding: 6px 16px;
    border-radius: 4px;
    border: 1px solid var(--accent-dim);
    background: rgba(0, 240, 255, 0.1);
    color: var(--accent);
    cursor: pointer;
    font-size: 12px;
    transition: all 0.15s;
  }
  .btn:hover { background: rgba(0, 240, 255, 0.2); }
  .actions {
    display: flex;
    gap: 8px;
    margin: 12px 0;
  }
  .loading { color: var(--accent); animation: pulse 1s infinite; }
  @keyframes pulse { 0%,100% { opacity: 1; } 50% { opacity: 0.5; } }
  .status-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 4px 16px;
    background: var(--bg-secondary);
    border-top: 1px solid var(--border);
    font-size: 11px;
    color: var(--text-secondary);
  }
  .status-dot {
    width: 8px; height: 8px; border-radius: 50%;
    display: inline-block;
    margin-right: 6px;
  }
  .status-dot.connected { background: var(--success); }
  .status-dot.disconnected { background: var(--error); }
</style>
</head>
<body>
<div class="env-bar"></div>
<div class="header">
  <h1>YashanRest Console</h1>
  <span class="env-tag">DEV</span>
</div>
<div class="main-container">
  <div class="sidebar" id="sidebar">
    <h3>Schema Explorer</h3>
    <div id="schema-list">
      <div class="sidebar-item"><span class="icon">&#9654;</span> Loading...</div>
    </div>
  </div>
  <div class="content-area">
    <div class="split-pane">
      <div class="pane pane-left">
        <h2>SQL Definition</h2>
        <div class="api-url" id="api-url">GET /api/</div>
        <textarea class="sql-editor" id="sql-editor" placeholder="-- Select a table from the sidebar
-- to view its DDL and generate API endpoint"></textarea>
        <div class="actions">
          <button class="btn" onclick="copyAsFetch()">&#128203; Copy as Fetch</button>
          <button class="btn" onclick="executeApi()">&#9654; Execute</button>
        </div>
      </div>
      <div class="pane pane-right">
        <h2>API Response</h2>
        <div class="response-box" id="response">Select a table to begin...</div>
      </div>
    </div>
  </div>
</div>
<div class="status-bar">
  <span><span class="status-dot" id="status-dot"></span><span id="db-status">Checking...</span></span>
  <span id="version-info"></span>
</div>
<script>
async function init() {
  try {
    const res = await fetch('/health');
    const data = await res.json();
    const dot = document.getElementById('status-dot');
    const status = document.getElementById('db-status');
    const ver = document.getElementById('version-info');
    if (data.db === 'connected') {
      dot.className = 'status-dot connected';
      status.textContent = 'Connected';
      ver.textContent = 'YashanDB ' + (data.version || '');
    } else {
      dot.className = 'status-dot disconnected';
      status.textContent = 'Disconnected';
    }
    loadSchema();
  } catch(e) {
    document.getElementById('status-dot').className = 'status-dot disconnected';
    document.getElementById('db-status').textContent = 'Connection Error';
  }
}

async function loadSchema() {
  try {
    const res = await fetch('/api/docs');
    const spec = await res.json();
    const list = document.getElementById('schema-list');
    list.innerHTML = '';
    const paths = Object.keys(spec.paths || {});
    if (paths.length === 0) {
      list.innerHTML = '<div class="sidebar-item" style="color:var(--text-secondary)">No tables found</div>';
      return;
    }
    paths.forEach(path => {
      const name = path.replace('/api/', '');
      const div = document.createElement('div');
      div.className = 'sidebar-item';
      div.innerHTML = '<span class="icon">&#9654;</span> ' + name;
      div.onclick = () => selectTable(name, div);
      list.appendChild(div);
    });
  } catch(e) {
    document.getElementById('schema-list').innerHTML =
      '<div class="sidebar-item" style="color:var(--error)">Failed to load schema</div>';
  }
}

function selectTable(name, el) {
  document.querySelectorAll('.sidebar-item').forEach(i => i.classList.remove('active'));
  el.classList.add('active');
  document.getElementById('api-url').textContent = 'GET /api/' + name;
  document.getElementById('sql-editor').value = '-- Table: ' + name + '\nSELECT * FROM "' + name + '" LIMIT 100;';
  executeApi();
}

async function executeApi() {
  const urlEl = document.getElementById('api-url');
  const respEl = document.getElementById('response');
  respEl.textContent = 'Loading...';
  try {
    const url = urlEl.textContent.replace('GET ', '');
    const res = await fetch(url);
    const data = await res.json();
    respEl.textContent = JSON.stringify(data, null, 2);
  } catch(e) {
    respEl.textContent = 'Error: ' + e.message;
  }
}

function copyAsFetch() {
  const urlEl = document.getElementById('api-url');
  const url = urlEl.textContent.replace('GET ', '');
  const code = 'fetch("' + url + '")\n  .then(r => r.json())\n  .then(data => console.log(data));';
  navigator.clipboard.writeText(code).then(() => {
    alert('Copied to clipboard!');
  });
}

init();
</script>
</body>
</html>`
