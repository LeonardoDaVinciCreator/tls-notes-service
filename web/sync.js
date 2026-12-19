(function() {
  function renderWordTokens(container, tokens, fallbackText) {
    if (!tokens || !tokens.length) {
      container.textContent = fallbackText || ' ';
      return;
    }
    tokens.forEach(function(t, idx) {
      if (idx > 0) container.appendChild(document.createTextNode(' '));
      if (t.type === 'del') {
        var s = document.createElement('span'); s.className = 'word-del'; s.textContent = t.text;
        container.appendChild(s);
      } else if (t.type === 'add') {
        var s = document.createElement('span'); s.className = 'word-add'; s.textContent = t.text;
        container.appendChild(s);
      } else {
        container.appendChild(document.createTextNode(t.text));
      }
    });
  }

  function renderSideBySideFromRows(rows) {
    var leftCol = document.createElement('div'); leftCol.className = 'sbs-col';
    leftCol.innerHTML = '<div class="sbs-col-head"><span>Удалённая версия (Git / Облако)</span></div>';
    var leftBody = document.createElement('div'); leftBody.className = 'sbs-lines';

    var rightCol = document.createElement('div'); rightCol.className = 'sbs-col';
    rightCol.innerHTML = '<div class="sbs-col-head"><span>Локальная версия (База данных)</span></div>';
    var rightBody = document.createElement('div'); rightBody.className = 'sbs-lines';

    (rows || []).forEach(function(r) {
      var lRow = document.createElement('div'); lRow.className = 'sbs-row';
      var rRow = document.createElement('div'); rRow.className = 'sbs-row';

      if (r.type === 'same') {
        lRow.innerHTML = '<span class="sbs-num">' + r.old_num + '</span><span></span>';
        lRow.children[1].textContent = r.old_text || ' ';
        rRow.innerHTML = '<span class="sbs-num">' + r.new_num + '</span><span></span>';
        rRow.children[1].textContent = r.new_text || ' ';
      } else if (r.type === 'mod') {
        lRow.classList.add('diff-line-mod-row');
        lRow.innerHTML = '<span class="sbs-num">' + r.old_num + '~</span><span></span>';
        rRow.classList.add('diff-line-mod-row');
        rRow.innerHTML = '<span class="sbs-num">' + r.new_num + '~</span><span></span>';
        renderWordTokens(lRow.children[1], r.old_words, r.old_text);
        renderWordTokens(rRow.children[1], r.new_words, r.new_text);
      } else if (r.type === 'add') {
        lRow.classList.add('sbs-empty');
        lRow.innerHTML = '<span class="sbs-num"></span><span> </span>';
        rRow.classList.add('diff-line-add');
        rRow.innerHTML = '<span class="sbs-num">' + r.new_num + '+</span><span></span>';
        rRow.children[1].textContent = r.new_text || ' ';
      } else if (r.type === 'del') {
        lRow.classList.add('diff-line-del');
        lRow.innerHTML = '<span class="sbs-num">' + r.old_num + '-</span><span></span>';
        lRow.children[1].textContent = r.old_text || ' ';
        rRow.classList.add('sbs-empty');
        rRow.innerHTML = '<span class="sbs-num"></span><span> </span>';
      }

      leftBody.appendChild(lRow);
      rightBody.appendChild(rRow);
    });

    leftCol.appendChild(leftBody);
    rightCol.appendChild(rightBody);

    var grid = document.createElement('div'); grid.className = 'sbs-grid';
    grid.appendChild(leftCol); grid.appendChild(rightCol);
    return grid;
  }

    function renderDiffList(containerId, badgeId, items, target) {
    var box = document.getElementById(containerId);
    var badge = document.getElementById(badgeId);
    box.innerHTML = '';

    var list = items || [];
    var changedCount = list.filter(function(it) { return it.status !== 'same'; }).length;
    badge.textContent = changedCount === 0 ? '· Всё актуально' : ('· Отличий: ' + changedCount);

    if (!list.length) {
      box.innerHTML = '<div class="muted tiny" style="padding:12px 0;">Заметок пока нет.</div>';
      return;
    }

    list.forEach(function(it) {
      var details = document.createElement('details');
      details.className = 'diff-item';

      var summary = document.createElement('summary');
      var titleSpan = document.createElement('span');
      titleSpan.textContent = '▸ ' + it.filename;

      var statusSpan = document.createElement('span');
      if (it.status === 'new') { statusSpan.className = 'diff-badge diff-new'; statusSpan.textContent = 'Новый'; }
      else if (it.status === 'modified') { statusSpan.className = 'diff-badge diff-mod'; statusSpan.textContent = 'Изменён'; }
      else if (it.status === 'remote_only') { statusSpan.className = 'diff-badge diff-rem'; statusSpan.textContent = 'Только в облаке'; }
      else { statusSpan.className = 'muted tiny'; statusSpan.textContent = 'Без изменений'; }

      summary.appendChild(titleSpan); summary.appendChild(statusSpan);
      details.appendChild(summary);
      details.addEventListener('toggle', function() { titleSpan.textContent = (details.open ? '▾ ' : '▸ ') + it.filename; });

      var bodyWrap = document.createElement('div');
      bodyWrap.appendChild(renderSideBySideFromRows(it.rows));

    if (it.status !== 'same') {
        var actionsBar = document.createElement('div');
        actionsBar.style.cssText = 'display:flex;gap:8px;margin-top:10px;flex-wrap:wrap;';

        // Кнопка 1: Принять версию из облака/Git в локальную БД
        if (it.remote_md) {
          var pullBtn = document.createElement('button');
          pullBtn.type = 'button';
          pullBtn.className = 'button ghost small';
          pullBtn.textContent = '↓ Принять';
          pullBtn.onclick = async function() {
            var token = localStorage.getItem('access_token');
            var cleanBody = it.remote_md.replace(/^#\s+.*\n+/, '');
            var res = await fetch('/notes/sync/pull', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
              body: JSON.stringify({ title: it.title, content: cleanBody })
            });
            if (!res.ok) { Vault.toast('Ошибка принятия файла', 'error'); return; }
            Vault.toast('Принято в БД: ' + it.title, 'success');
            await Vault.loadNotes();
            checkSyncDiff();
          };
          actionsBar.appendChild(pullBtn);
        }

        // Кнопка 2: Отправить локальную версию на сервер (в Git или Яндекс Диск)
        var pushBtn = document.createElement('button');
        pushBtn.type = 'button';
        pushBtn.className = 'button primary small';
        pushBtn.textContent = '↑ Отправить на сервер';
        pushBtn.onclick = async function() {
          var token = localStorage.getItem('access_token');
          pushBtn.disabled = true;
          try {
            var res = await fetch('/notes/sync/push-file', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
              body: JSON.stringify({
                target: target,
                filename: it.filename,
                content: it.local_md || '',
                delete_remote: !it.local_md
              })
            });
            var data = await res.json();
            if (!res.ok) { Vault.toast(data.error || 'Ошибка отправки', 'error'); return; }
            Vault.toast(data.message, 'success');
            checkSyncDiff();
          } finally { pushBtn.disabled = false; }
        };
        actionsBar.appendChild(pushBtn);

        bodyWrap.appendChild(actionsBar);
      }


      details.appendChild(bodyWrap);
      box.appendChild(details);
    });
  }


  async function checkSyncDiff() {
    var token = localStorage.getItem('access_token');
    document.getElementById('git-diff-badge').textContent = '· Сравнение...';
    document.getElementById('yd-diff-badge').textContent = '· Сравнение...';

    var res = await fetch('/notes/sync/diff', { headers: { 'Authorization': 'Bearer ' + token } });
    if (res.status === 401) { Vault.logout(); return; }
    if (!res.ok) return;
    var data = await res.json();
    renderDiffList('git-diff-list', 'git-diff-badge', data.git, 'git');
    renderDiffList('yd-diff-list', 'yd-diff-badge', data.yadisk, 'yadisk');
  }

  async function runSyncPush(target, btn) {
    var token = localStorage.getItem('access_token');
    btn.disabled = true;
    Vault.toast('Синхронизация запущена...', 'success');
    try {
      var res = await fetch('/notes/sync', {
        method: 'POST', headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
        body: JSON.stringify({ target: target })
      });
      if (res.status === 401) { Vault.logout(); return; }
      var data = await res.json();
      if (!res.ok) { Vault.toast(data.error || 'Ошибка синхронизации', 'error'); return; }
      Vault.toast(data.message || 'Синхронизация завершена', 'success');
      checkSyncDiff();
    } finally { btn.disabled = false; }
  }

  document.querySelectorAll('.btn-refresh-diff').forEach(function(b) { b.addEventListener('click', checkSyncDiff); });
  document.querySelectorAll('.btn-sync-everything').forEach(function(b) { b.addEventListener('click', function() { runSyncPush('all', b); }); });
  document.getElementById('btn-push-git').addEventListener('click', function() { runSyncPush('git', this); });
  document.getElementById('btn-push-yd').addEventListener('click', function() { runSyncPush('yadisk', this); });

  // Настройки .env
  async function loadSettings() {
    var token = localStorage.getItem('access_token');
    var res = await fetch('/settings', { headers: { 'Authorization': 'Bearer ' + token } });
    if (!res.ok) return;
    var data = await res.json();
    document.getElementById('set-smtp-host').value = data.smtp_host || '';
    document.getElementById('set-smtp-port').value = data.smtp_port || '587';
    document.getElementById('set-smtp-user').value = data.smtp_user || '';
    document.getElementById('set-smtp-pass').value = '';
    document.getElementById('set-pass-hint').textContent = data.password_set ? '(пароль задан)' : '(не задан)';
    document.getElementById('set-git-url').value = data.git_url || '';
    document.getElementById('set-git-token').value = '';
    document.getElementById('set-git-hint').textContent = data.git_token_set ? '(токен задан)' : '(не задан)';
    document.getElementById('set-yd-token').value = '';
    document.getElementById('set-yd-hint').textContent = data.yadisk_token_set ? '(токен задан)' : '(не задан)';
    document.getElementById('set-yd-folder').value = data.yadisk_folder || 'VaultNotes';
  }

  document.getElementById('btn-save-settings').addEventListener('click', async function() {
    var token = localStorage.getItem('access_token');
    this.disabled = true;
    try {
      var res = await fetch('/settings', {
        method: 'PUT', headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
        body: JSON.stringify({
          smtp_host: document.getElementById('set-smtp-host').value,
          smtp_port: document.getElementById('set-smtp-port').value,
          smtp_user: document.getElementById('set-smtp-user').value,
          smtp_pass: document.getElementById('set-smtp-pass').value,
          git_url: document.getElementById('set-git-url').value,
          git_token: document.getElementById('set-git-token').value,
          yadisk_token: document.getElementById('set-yd-token').value,
          yadisk_folder: document.getElementById('set-yd-folder').value
        })
      });
      var data = await res.json();
      if (!res.ok) { Vault.toast(data.error || 'Ошибка сохранения', 'error'); return; }
      Vault.toast(data.message || 'Настройки сохранены в .env', 'success');
      loadSettings();
    } finally { this.disabled = false; }
  });

  // Навигация и шрифты
  document.querySelectorAll('.nav-btn').forEach(function(btn) {
    btn.addEventListener('click', function() {
      var target = btn.getAttribute('data-sec');
      document.querySelectorAll('.nav-btn').forEach(function(b) { b.classList.remove('active'); });
      btn.classList.add('active');
      ['notes', 'graph', 'git', 'yadisk', 'settings'].forEach(function(sec) {
        document.getElementById('sec-' + sec).classList.toggle('hidden', target !== sec);
      });
      if (target === 'graph') Vault.drawGraph();
      if (target === 'git' || target === 'yadisk') checkSyncDiff();
      if (target === 'settings') loadSettings();
    });
  });

  document.getElementById('font-family').addEventListener('change', function(e) { document.documentElement.style.setProperty('--editor-font', e.target.value); });
  document.getElementById('font-size').addEventListener('change', function(e) { document.documentElement.style.setProperty('--editor-size', e.target.value); });

  if (localStorage.getItem('access_token')) Vault.openApp();
})();
