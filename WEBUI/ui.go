package webui

const IndexHTML = `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Light NAS</title>
  <style>
    :root {
      color-scheme: light;
      --bg: #f6f7f9;
      --panel: #ffffff;
      --text: #18202a;
      --muted: #697586;
      --line: #d9dee7;
      --accent: #176b87;
      --accent-2: #0f766e;
      --danger: #b42318;
      --shadow: 0 8px 24px rgba(17, 24, 39, .08);
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      background: var(--bg);
      color: var(--text);
      font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    }
    button, input {
      font: inherit;
    }
    button {
      border: 1px solid var(--line);
      background: #fff;
      color: var(--text);
      border-radius: 6px;
      padding: 8px 11px;
      cursor: pointer;
      min-height: 36px;
    }
    button.primary {
      background: var(--accent);
      border-color: var(--accent);
      color: white;
    }
    button.danger {
      color: var(--danger);
    }
    button:disabled {
      opacity: .6;
      cursor: not-allowed;
    }
    input {
      border: 1px solid var(--line);
      border-radius: 6px;
      padding: 9px 10px;
      min-height: 38px;
      width: 100%;
      background: white;
    }
    .shell {
      min-height: 100vh;
      display: grid;
      grid-template-rows: auto 1fr;
    }
    header {
      background: #fff;
      border-bottom: 1px solid var(--line);
      padding: 12px 20px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      position: sticky;
      top: 0;
      z-index: 10;
    }
    .brand {
      display: flex;
      align-items: center;
      gap: 10px;
      min-width: 0;
    }
    .mark {
      width: 32px;
      height: 32px;
      border-radius: 7px;
      background: linear-gradient(135deg, var(--accent), var(--accent-2));
    }
    h1 {
      font-size: 18px;
      margin: 0;
      line-height: 1.2;
    }
    .subtitle {
      color: var(--muted);
      font-size: 12px;
      margin-top: 2px;
    }
    main {
      width: min(1180px, calc(100vw - 28px));
      margin: 18px auto;
      display: grid;
      gap: 14px;
    }
    .login {
      max-width: 360px;
      margin: 15vh auto 0;
      background: var(--panel);
      border: 1px solid var(--line);
      box-shadow: var(--shadow);
      border-radius: 8px;
      padding: 22px;
    }
    .login h2 {
      margin: 0 0 16px;
      font-size: 20px;
    }
    .field {
      display: grid;
      gap: 7px;
      margin-bottom: 12px;
    }
    label {
      font-size: 13px;
      color: var(--muted);
    }
    .grid {
      display: grid;
      grid-template-columns: 1fr 320px;
      gap: 14px;
      align-items: start;
    }
    .panel {
      background: var(--panel);
      border: 1px solid var(--line);
      border-radius: 8px;
      box-shadow: var(--shadow);
      min-width: 0;
    }
    .toolbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      padding: 12px;
      border-bottom: 1px solid var(--line);
    }
    .toolbar-left, .toolbar-right {
      display: flex;
      align-items: center;
      gap: 8px;
      min-width: 0;
      flex-wrap: wrap;
    }
    .path {
      color: var(--muted);
      font-size: 13px;
      overflow-wrap: anywhere;
    }
    table {
      width: 100%;
      border-collapse: collapse;
    }
    th, td {
      padding: 10px 12px;
      border-bottom: 1px solid #edf0f4;
      text-align: left;
      font-size: 14px;
      vertical-align: middle;
    }
    th {
      color: var(--muted);
      font-weight: 600;
      font-size: 12px;
      background: #fafbfc;
    }
    tr:hover td {
      background: #f8fafc;
    }
    .name {
      display: flex;
      align-items: center;
      gap: 9px;
      min-width: 0;
    }
    .icon {
      width: 24px;
      height: 24px;
      display: grid;
      place-items: center;
      flex: 0 0 24px;
    }
    .link {
      color: var(--text);
      text-decoration: none;
      background: none;
      border: 0;
      padding: 0;
      min-height: auto;
      text-align: left;
    }
    .link:hover {
      color: var(--accent);
    }
    .actions {
      display: flex;
      gap: 6px;
      justify-content: flex-end;
    }
    .side {
      display: grid;
      gap: 14px;
    }
    .side .panel {
      padding: 14px;
    }
    .side h2 {
      font-size: 14px;
      margin: 0 0 10px;
    }
    .kv {
      display: grid;
      gap: 8px;
      color: var(--muted);
      font-size: 13px;
    }
    .kv strong {
      color: var(--text);
      font-weight: 600;
    }
    .urls {
      display: grid;
      gap: 6px;
    }
    .url {
      padding: 8px;
      border: 1px solid var(--line);
      border-radius: 6px;
      background: #fafafa;
      overflow-wrap: anywhere;
      font-size: 13px;
    }
    .notice {
      color: var(--muted);
      font-size: 13px;
      line-height: 1.5;
    }
    .error {
      color: var(--danger);
      font-size: 13px;
      min-height: 18px;
    }
    .empty {
      padding: 34px;
      text-align: center;
      color: var(--muted);
    }
    @media (max-width: 860px) {
      .grid {
        grid-template-columns: 1fr;
      }
      header {
        padding: 10px 14px;
      }
      main {
        width: min(100vw - 18px, 1180px);
        margin-top: 10px;
      }
      th:nth-child(2), td:nth-child(2), th:nth-child(3), td:nth-child(3) {
        display: none;
      }
      .toolbar {
        align-items: stretch;
        flex-direction: column;
      }
      .toolbar-left, .toolbar-right {
        width: 100%;
      }
      .toolbar-right button, .toolbar-right input {
        flex: 1 1 auto;
      }
    }
  </style>
</head>
<body>
  <div id="app"></div>
  <script>
    const state = {
      initialized: true,
      bootstrap: null,
      authed: false,
      path: '/',
      items: [],
      status: null,
      settings: null,
      logs: [],
      user: null,
      error: '',
      busy: false
    };

    const app = document.getElementById('app');

    function fmtBytes(bytes) {
      if (!bytes) return '0 B';
      const units = ['B', 'KB', 'MB', 'GB', 'TB'];
      let value = bytes;
      let i = 0;
      while (value >= 1024 && i < units.length - 1) {
        value /= 1024;
        i++;
      }
      return value.toFixed(value >= 10 || i === 0 ? 0 : 1) + ' ' + units[i];
    }

    function fmtTime(value) {
      if (!value) return '';
      return new Date(value).toLocaleString();
    }

    async function api(path, options = {}) {
      const res = await fetch(path, {
        credentials: 'same-origin',
        headers: options.body instanceof FormData ? {} : {'Content-Type': 'application/json'},
        ...options
      });
      if (!res.ok) {
        const text = await res.text();
        throw new Error(text || res.statusText);
      }
      const type = res.headers.get('content-type') || '';
      return type.includes('application/json') ? res.json() : res.text();
    }

    async function boot() {
      try {
        state.bootstrap = await api('/api/bootstrap');
        state.initialized = !!state.bootstrap.initialized;
        if (!state.initialized) {
          render();
          return;
        }
        state.user = await api('/api/me');
        state.authed = true;
        await Promise.all([loadFiles('/'), loadStatus(), loadSettings(), loadLogs()]);
      } catch (err) {
        state.authed = false;
      }
      render();
    }

    async function setup(event) {
      event.preventDefault();
      state.error = '';
      const form = new FormData(event.currentTarget);
      try {
        await api('/api/setup', {
          method: 'POST',
          body: JSON.stringify({
            username: form.get('username'),
            password: form.get('password'),
            root: form.get('root')
          })
        });
        state.initialized = true;
        await api('/api/login', {
          method: 'POST',
          body: JSON.stringify({
            username: form.get('username'),
            password: form.get('password')
          })
        });
        state.authed = true;
        await Promise.all([loadFiles('/'), loadStatus(), loadSettings(), loadLogs()]);
      } catch (err) {
        state.error = '初始化失败：' + err.message;
      }
      render();
    }

    async function login(event) {
      event.preventDefault();
      state.error = '';
      const form = new FormData(event.currentTarget);
      try {
        await api('/api/login', {
          method: 'POST',
          body: JSON.stringify({
            username: form.get('username'),
            password: form.get('password')
          })
        });
        state.authed = true;
        await Promise.all([loadFiles('/'), loadStatus(), loadSettings(), loadLogs()]);
      } catch (err) {
        state.error = '登录失败：' + err.message;
      }
      render();
    }

    async function logout() {
      await api('/api/logout', {method: 'POST', body: '{}'}).catch(() => {});
      state.authed = false;
      render();
    }

    async function loadFiles(path) {
      const data = await api('/api/files?path=' + encodeURIComponent(path));
      state.path = data.path;
      state.items = data.items;
    }

    async function loadStatus() {
      state.status = await api('/api/status');
    }

    async function loadSettings() {
      state.settings = await api('/api/settings');
    }

    async function loadLogs() {
      const data = await api('/api/logs');
      state.logs = data.items || [];
    }

    async function openDir(path) {
      try {
        await loadFiles(path);
      } catch (err) {
        alert(err.message);
      }
      render();
    }

    function parentPath(path) {
      if (!path || path === '/') return '/';
      const parts = path.split('/').filter(Boolean);
      parts.pop();
      return parts.length ? '/' + parts.join('/') : '/';
    }

    async function uploadFiles(input) {
      if (!input.files.length) return;
      state.busy = true;
      render();
      const form = new FormData();
      for (const file of input.files) form.append('files', file);
      try {
        await api('/api/upload?path=' + encodeURIComponent(state.path), {method: 'POST', body: form});
        await loadFiles(state.path);
        await loadStatus();
        await loadSettings();
        await loadLogs();
      } catch (err) {
        alert(err.message);
      }
      state.busy = false;
      render();
    }

    async function makeFolder() {
      const name = prompt('文件夹名称');
      if (!name) return;
      try {
        await api('/api/mkdir', {method: 'POST', body: JSON.stringify({path: state.path, name})});
        await loadFiles(state.path);
        await loadSettings();
        await loadLogs();
      } catch (err) {
        alert(err.message);
      }
      render();
    }

    async function removeItem(item) {
      if (!confirm('删除 ' + item.name + '？')) return;
      try {
        await api('/api/files?path=' + encodeURIComponent(item.path), {method: 'DELETE'});
        await loadFiles(state.path);
        await loadStatus();
        await loadSettings();
        await loadLogs();
      } catch (err) {
        alert(err.message);
      }
      render();
    }

    async function saveSettings(event) {
      event.preventDefault();
      const form = new FormData(event.currentTarget);
      const current = state.settings || {};
      const currentEasyTier = current.easytier || {};
      const isEasyTierForm = event.currentTarget.id === 'easytierForm';
      const pick = (name, fallback) => form.has(name) ? form.get(name) : fallback;
      try {
        await api('/api/settings', {
          method: 'POST',
          body: JSON.stringify({
            root: pick('root', current.root || 'storage'),
            maxUploadBytes: Number(pick('maxUploadBytes', current.maxUploadBytes || 0) || 0),
            easytierEnabled: isEasyTierForm ? form.get('easytierEnabled') === 'on' : !!currentEasyTier.enabled,
            easytierBinary: pick('easytierBinary', currentEasyTier.binary || 'easytier-core'),
            easytierCli: pick('easytierCli', currentEasyTier.cli || 'easytier-cli'),
            easytierNetworkName: pick('easytierNetworkName', currentEasyTier.networkName || ''),
            easytierNetworkSecret: pick('easytierNetworkSecret', ''),
            easytierVirtualIP: pick('easytierVirtualIP', currentEasyTier.virtualIP || ''),
            easytierPeer: pick('easytierPeer', currentEasyTier.peer || ''),
            easytierAutoStart: isEasyTierForm ? form.get('easytierAutoStart') === 'on' : !!currentEasyTier.autoStart
          })
        });
        await Promise.all([loadFiles('/'), loadStatus(), loadSettings(), loadLogs()]);
        alert('设置已保存');
      } catch (err) {
        alert(err.message);
      }
      render();
    }

    async function startEasyTier() {
      try {
        await api('/api/easytier?action=start', {method: 'POST', body: '{}'});
        await Promise.all([loadStatus(), loadSettings(), loadLogs()]);
        render();
      } catch (err) {
        alert(err.message);
      }
    }

    async function stopEasyTier() {
      try {
        await api('/api/easytier?action=stop', {method: 'POST', body: '{}'});
        await Promise.all([loadStatus(), loadSettings(), loadLogs()]);
        render();
      } catch (err) {
        alert(err.message);
      }
    }

    function renderSetup() {
      const root = state.bootstrap && state.bootstrap.defaultRoot ? state.bootstrap.defaultRoot : 'storage';
      app.innerHTML = '<div class="login">' +
        '<h2>初始化 Light NAS</h2>' +
        '<form id="setupForm">' +
        '<div class="field"><label>管理员用户名</label><input name="username" value="admin" autocomplete="username"></div>' +
        '<div class="field"><label>管理员密码</label><input name="password" type="password" autocomplete="new-password" placeholder="至少 8 位"></div>' +
        '<div class="field"><label>存储目录</label><input name="root" value="' + escapeAttr(root) + '"></div>' +
        '<button class="primary" type="submit" style="width:100%">完成初始化</button>' +
        '<div class="error">' + escapeHTML(state.error) + '</div>' +
        '<p class="notice">Light NAS 会直接读取这个本地目录，不会把文件导入专有格式。</p>' +
        '</form>' +
        '</div>';
      document.getElementById('setupForm').addEventListener('submit', setup);
    }

    function renderLogin() {
      app.innerHTML = '<div class="login">' +
        '<h2>Light NAS</h2>' +
        '<form id="loginForm">' +
        '<div class="field"><label>用户名</label><input name="username" value="admin" autocomplete="username"></div>' +
        '<div class="field"><label>密码</label><input name="password" type="password" autocomplete="current-password"></div>' +
        '<button class="primary" type="submit" style="width:100%">登录</button>' +
        '<div class="error">' + escapeHTML(state.error) + '</div>' +
        '<p class="notice">账号在首次初始化时创建，配置保存在本机。</p>' +
        '</form>' +
        '</div>';
      document.getElementById('loginForm').addEventListener('submit', login);
    }

    function renderApp() {
      app.innerHTML = '<div class="shell">' +
        '<header>' +
        '<div class="brand"><div class="mark"></div><div><h1>Light NAS</h1><div class="subtitle">本地目录直出 · 轻量文件网关</div></div></div>' +
        '<button id="logoutBtn">退出</button>' +
        '</header>' +
        '<main><div class="grid">' +
        '<section class="panel">' +
        '<div class="toolbar">' +
        '<div class="toolbar-left">' +
        '<button id="upBtn">上级</button>' +
        '<span class="path">' + escapeHTML(state.path) + '</span>' +
        '</div>' +
        '<div class="toolbar-right">' +
        '<button id="refreshBtn">刷新</button>' +
        '<button id="mkdirBtn">新建文件夹</button>' +
        '<input id="uploadInput" type="file" multiple ' + (state.busy ? 'disabled' : '') + ' />' +
        '</div>' +
        '</div>' +
        renderTable() +
        '</section>' +
        '<aside class="side">' + renderStatus() + '</aside>' +
        '</div></main></div>';

      document.getElementById('logoutBtn').addEventListener('click', logout);
      document.getElementById('upBtn').addEventListener('click', () => openDir(parentPath(state.path)));
      document.getElementById('refreshBtn').addEventListener('click', async () => { await loadFiles(state.path); await loadStatus(); await loadSettings(); await loadLogs(); render(); });
      document.getElementById('mkdirBtn').addEventListener('click', makeFolder);
      document.getElementById('uploadInput').addEventListener('change', event => uploadFiles(event.currentTarget));
      const settingsForm = document.getElementById('settingsForm');
      if (settingsForm) settingsForm.addEventListener('submit', saveSettings);
      const easytierForm = document.getElementById('easytierForm');
      if (easytierForm) easytierForm.addEventListener('submit', saveSettings);
      const easytierStartBtn = document.getElementById('easytierStartBtn');
      if (easytierStartBtn) easytierStartBtn.addEventListener('click', startEasyTier);
      const easytierStopBtn = document.getElementById('easytierStopBtn');
      if (easytierStopBtn) easytierStopBtn.addEventListener('click', stopEasyTier);
      document.querySelectorAll('[data-open]').forEach(btn => btn.addEventListener('click', () => openDir(btn.dataset.open)));
      document.querySelectorAll('[data-delete]').forEach(btn => {
        const item = state.items.find(i => i.path === btn.dataset.delete);
        btn.addEventListener('click', () => removeItem(item));
      });
    }

    function renderTable() {
      if (!state.items.length) {
        return '<div class="empty">这个目录还是空的</div>';
      }
      const rows = state.items.map(item => {
        const icon = item.isDir ? '📁' : '📄';
        const name = item.isDir
          ? '<button class="link" data-open="' + escapeAttr(item.path) + '">' + escapeHTML(item.name) + '</button>'
          : '<a class="link" href="/api/download?path=' + encodeURIComponent(item.path) + '">' + escapeHTML(item.name) + '</a>';
        return '<tr>' +
          '<td><div class="name"><span class="icon">' + icon + '</span>' + name + '</div></td>' +
          '<td>' + (item.isDir ? '-' : fmtBytes(item.size)) + '</td>' +
          '<td>' + fmtTime(item.modTime) + '</td>' +
          '<td><div class="actions"><button class="danger" data-delete="' + escapeAttr(item.path) + '">删除</button></div></td>' +
          '</tr>';
      }).join('');
      return '<table><thead><tr><th>名称</th><th>大小</th><th>修改时间</th><th></th></tr></thead><tbody>' + rows + '</tbody></table>';
    }

    function renderStatus() {
      const s = state.status;
      const settings = state.settings || {};
      if (!s) return '';
      const disk = s.diskTotal ? Math.round((s.diskUsed / s.diskTotal) * 100) : 0;
      return '<section class="panel">' +
        '<h2>系统状态</h2>' +
        '<div class="kv">' +
        '<div><strong>存储目录</strong><br>' + escapeHTML(s.root) + '</div>' +
        '<div><strong>平台</strong><br>' + escapeHTML(s.os + ' / ' + s.arch) + '</div>' +
        '<div><strong>磁盘</strong><br>' + fmtBytes(s.diskUsed) + ' / ' + fmtBytes(s.diskTotal) + ' (' + disk + '%)</div>' +
        '</div></section>' +
        '<section class="panel"><h2>访问地址</h2><div class="urls">' +
        s.addresses.map(url => '<div class="url">' + escapeHTML(url) + '</div>').join('') +
        '</div></section>' +
        '<section class="panel"><h2>EasyTier</h2><p class="notice">' +
        escapeHTML(s.easytier.message || '') +
        '</p></section>' +
        renderSettings(s, settings) +
        renderLogs();
    }

    function renderSettings(s, settings) {
      const easyTier = (settings && settings.easytier) || {};
      return '<section class="panel"><h2>存储设置</h2>' +
        '<form id="settingsForm">' +
        '<div class="field"><label>本地目录</label><input name="root" value="' + escapeAttr(s.root || '') + '"></div>' +
        '<div class="field"><label>单文件上传上限 Bytes</label><input name="maxUploadBytes" type="number" min="1" value="' + escapeAttr(s.maxUploadBytes || 10737418240) + '"></div>' +
        '<button class="primary" type="submit" style="width:100%">保存存储设置</button>' +
        '</form>' +
        '<p class="notice">修改目录后会直接切换到新的本地目录。</p>' +
        '</section>' +
        '<section class="panel"><h2>EasyTier 组网</h2>' +
        '<form id="easytierForm">' +
        '<div class="field"><label><input type="checkbox" name="easytierEnabled" ' + (easyTier.enabled ? 'checked' : '') + '> 启用 EasyTier</label></div>' +
        '<div class="field"><label>核心二进制</label><input name="easytierBinary" value="' + escapeAttr(easyTier.binary || 'easytier-core') + '"></div>' +
        '<div class="field"><label>CLI 二进制</label><input name="easytierCli" value="' + escapeAttr(easyTier.cli || 'easytier-cli') + '"></div>' +
        '<div class="field"><label>网络名</label><input name="easytierNetworkName" value="' + escapeAttr(easyTier.networkName || '') + '"></div>' +
        '<div class="field"><label>网络密钥</label><input name="easytierNetworkSecret" type="password" placeholder="' + (easyTier.networkSecretSet ? '留空则保持不变' : '输入密钥') + '"></div>' +
        '<div class="field"><label>虚拟 IP</label><input name="easytierVirtualIP" value="' + escapeAttr(easyTier.virtualIP || '') + '" placeholder="例如 10.144.144.1"></div>' +
        '<div class="field"><label>共享节点 / Peer</label><input name="easytierPeer" value="' + escapeAttr(easyTier.peer || '') + '" placeholder="例如 tcp://public.easytier.cn:11010"></div>' +
        '<div class="field"><label><input type="checkbox" name="easytierAutoStart" ' + (easyTier.autoStart ? 'checked' : '') + '> 保存后自动尝试启动</label></div>' +
        '<div class="toolbar" style="padding:0;border:0;margin:8px 0 10px;justify-content:flex-start;">' +
        '<button class="primary" type="submit">保存组网设置</button>' +
        '<button id="easytierStartBtn" type="button">启动</button>' +
        '<button id="easytierStopBtn" type="button">停止</button>' +
        '</div>' +
        '</form>' +
        '<div class="notice">' +
        '状态：' + escapeHTML((s.easytier && s.easytier.message) || '') + '<br>' +
        '二进制：' + escapeHTML((s.easytier && s.easytier.binaryPath) || '未找到') + '<br>' +
        'CLI：' + escapeHTML((s.easytier && s.easytier.cliPath) || '未找到') + '<br>' +
        '运行中：' + escapeHTML(String(!!(s.easytier && s.easytier.running))) +
        '</div>' +
        '</section>';
    }

    function renderLogs() {
      const rows = (state.logs || []).slice(0, 8).map(item => {
        return '<div class="url"><strong>' + escapeHTML(item.action) + '</strong><br>' +
          escapeHTML(fmtTime(item.time)) + '<br>' +
          escapeHTML(item.path || item.detail || item.ip || '') + '</div>';
      }).join('');
      return '<section class="panel"><h2>最近操作</h2><div class="urls">' +
        (rows || '<p class="notice">暂无操作记录</p>') +
        '</div></section>';
    }

    function render() {
      if (!state.initialized) renderSetup();
      else if (!state.authed) renderLogin();
      else renderApp();
    }

    function escapeHTML(value) {
      return String(value).replace(/[&<>"']/g, ch => ({
        '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
      }[ch]));
    }

    function escapeAttr(value) {
      return escapeHTML(value).replace(/"/g, '&quot;');
    }

    boot();
  </script>
</body>
</html>`
