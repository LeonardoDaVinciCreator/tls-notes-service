(function() {
  var previewVisible = false;
  var notesListEl = document.getElementById('notes-list');
  var searchInput = document.getElementById('notes-search');
  var titleInput = document.getElementById('note-title');
  var contentInput = document.getElementById('note-content');
  var previewEl = document.getElementById('note-preview');
  var metaEl = document.getElementById('note-meta');
  var linksBar = document.getElementById('note-links-bar');
  var btnDeleteNote = document.getElementById('btn-delete-note');
  var btnTogglePreview = document.getElementById('btn-toggle-preview');

  Vault.extractWikiLinks = function(text) {
    var found = [], idx = 0;
    while ((idx = text.indexOf('[[', idx)) !== -1) {
      var end = text.indexOf(']]', idx + 2);
      if (end === -1) break;
      var target = text.slice(idx + 2, end).trim();
      if (target && found.indexOf(target) === -1) found.push(target);
      idx = end + 2;
    }
    return found;
  };

  function updateLinksBar() {
    var outgoing = Vault.extractWikiLinks(contentInput.value);
    var currentTitle = titleInput.value.trim().toLowerCase();
    var incoming = Vault.notes.filter(function(n) {
      if (!currentTitle || n.id === Vault.selectedNoteId) return false;
      return Vault.extractWikiLinks(n.content).some(function(t) { return t.toLowerCase() === currentTitle; });
    });
    linksBar.innerHTML = '';
    if (!outgoing.length && !incoming.length) {
      linksBar.innerHTML = '<span class="muted tiny">Связи: добавьте [[Название заметки]] в текст</span>';
      return;
    }
    outgoing.forEach(function(target) {
      var pill = document.createElement('span');
      pill.className = 'link-pill'; pill.textContent = '→ ' + target;
      pill.onclick = function() { openOrCreateByTitle(target); };
      linksBar.appendChild(pill);
    });
    incoming.forEach(function(src) {
      var pill = document.createElement('span');
      pill.className = 'link-pill'; pill.textContent = '← ' + src.title;
      pill.onclick = function() { Vault.selectNote(src); };
      linksBar.appendChild(pill);
    });
  }

  function openOrCreateByTitle(targetTitle) {
    var found = Vault.notes.find(function(n) { return n.title.toLowerCase() === targetTitle.toLowerCase(); });
    if (found) {
      Vault.selectNote(found);
      Vault.toast('Открыта связанная заметка: ' + found.title, 'success');
    } else {
      Vault.resetEditor();
      titleInput.value = targetTitle;
      contentInput.value = '# ' + targetTitle + '\n\n';
      Vault.toast('Создана заготовка: ' + targetTitle, 'success');
    }
  }

  async function renderMarkdownPreview() {
    var token = localStorage.getItem('access_token');
    previewEl.innerHTML = '<p class="muted">Рендеринг на сервере...</p>';
    var res = await fetch('/notes/preview', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
      body: JSON.stringify({ content: contentInput.value })
    });
    if (!res.ok) return;
    var data = await res.json();
    previewEl.innerHTML = data.html || '';
    previewEl.querySelectorAll('.wiki-link').forEach(function(a) {
      a.addEventListener('click', function() { openOrCreateByTitle(a.getAttribute('data-wiki')); });
    });
  }

  function setPreview(show) {
    previewVisible = show;
    contentInput.classList.toggle('hidden', previewVisible);
    previewEl.classList.toggle('hidden', !previewVisible);
    btnTogglePreview.classList.toggle('active', previewVisible);
    btnTogglePreview.textContent = previewVisible ? 'Редактор' : 'Предпросмотр';
    if (previewVisible) renderMarkdownPreview();
  }

  btnTogglePreview.addEventListener('click', function() { setPreview(!previewVisible); });

  Vault.resetEditor = function() {
    Vault.selectedNoteId = null;
    titleInput.value = '';
    contentInput.value = '';
    metaEl.textContent = 'Новая заметка';
    btnDeleteNote.classList.add('hidden');
    setPreview(false);
    updateLinksBar();
    renderNotesList();
  };

  Vault.selectNote = function(n) {
    Vault.selectedNoteId = n.id;
    titleInput.value = n.title;
    contentInput.value = n.content;
    metaEl.textContent = 'Сохранено';
    btnDeleteNote.classList.remove('hidden');
    if (previewVisible) renderMarkdownPreview();
    updateLinksBar();
    renderNotesList();
  };

  Vault.loadNotes = async function() {
    var token = localStorage.getItem('access_token');
    if (!token) return;
    var res = await fetch('/notes', { headers: { 'Authorization': 'Bearer ' + token } });
    if (res.status === 401) { Vault.logout(); return; }
    Vault.notes = await res.json() || [];
    renderNotesList();
    updateLinksBar();
  };

  function renderNotesList() {
    var q = searchInput.value.trim().toLowerCase();
    var filtered = Vault.notes.filter(function(n) {
      return !q || n.title.toLowerCase().includes(q) || n.content.toLowerCase().includes(q);
    });
    notesListEl.innerHTML = '';
    if (!filtered.length) {
      notesListEl.innerHTML = '<div class="muted tiny" style="padding:12px;">Заметок пока нет</div>';
      return;
    }
    filtered.forEach(function(n) {
      var btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'note-item' + (n.id === Vault.selectedNoteId ? ' active' : '');
      var t = document.createElement('span'); t.className = 'note-item-title'; t.textContent = n.title;
      var s = document.createElement('span'); s.className = 'note-item-snippet'; s.textContent = n.content.slice(0, 60);
      btn.appendChild(t); btn.appendChild(s);
      btn.onclick = function() { Vault.selectNote(n); };
      notesListEl.appendChild(btn);
    });
  }

  searchInput.addEventListener('input', renderNotesList);
  contentInput.addEventListener('input', updateLinksBar);
  document.getElementById('btn-new-note').addEventListener('click', function() { Vault.resetEditor(); titleInput.focus(); });

  document.getElementById('md-file').addEventListener('change', function(e) {
    var file = e.target.files[0];
    if (!file) return;
    var reader = new FileReader();
    reader.onload = function(ev) {
      Vault.resetEditor();
      titleInput.value = file.name.replace(/\.[^/.]+$/, "");
      contentInput.value = ev.target.result;
      metaEl.textContent = 'Импорт: ' + file.name;
      updateLinksBar();
      Vault.toast('Файл прочитан. Нажмите «Сохранить».', 'success');
    };
    reader.readAsText(file, 'UTF-8');
    e.target.value = '';
  });

  document.querySelectorAll('[data-md]').forEach(function(btn) {
    btn.addEventListener('click', function() {
      var cmd = btn.getAttribute('data-md');
      var start = contentInput.selectionStart, end = contentInput.selectionEnd;
      var sel = contentInput.value.slice(start, end);
      var map = {
        bold: '**' + (sel || 'жирный') + '**', italic: '*' + (sel || 'курсив') + '*',
        strike: '~~' + (sel || 'зачеркнутый') + '~~', h1: '# ' + (sel || 'Заголовок 1'),
        h2: '## ' + (sel || 'Заголовок 2'), h3: '### ' + (sel || 'Заголовок 3'),
        ul: '- ' + (sel || 'Пункт списка'), ol: '1. ' + (sel || 'Первый пункт'),
        task: '- [ ] ' + (sel || 'Задача'), quote: '> ' + (sel || 'Цитата'),
        inlinecode: '`' + (sel || 'код') + '`', code: '```\n' + (sel || 'блок кода') + '\n```',
        link: '[' + (sel || 'Текст ссылки') + '](https://example.com)',
        wikilink: '[[' + (sel || 'Название заметки') + ']]', hr: '\n---\n',
        table: '\n| Столбец 1 | Столбец 2 |\n| --- | --- |\n| Значение 1 | Значение 2 |\n'
      };
      contentInput.value = contentInput.value.slice(0, start) + (map[cmd] || '') + contentInput.value.slice(end);
      contentInput.focus(); updateLinksBar();
      if (previewVisible) renderMarkdownPreview();
    });
  });

  // Загрузка картинок (кнопка, Drag & Drop, Ctrl+V)
  async function uploadAndInsertImage(file) {
    if (!file || !file.type.startsWith('image/')) { Vault.toast('Можно загружать только изображения', 'error'); return; }
    var token = localStorage.getItem('access_token');
    var formData = new FormData();
    formData.append('image', file);
    Vault.toast('Загрузка картинки в БД...', 'success');
    var res = await fetch('/images', { method: 'POST', headers: { 'Authorization': 'Bearer ' + token }, body: formData });
    var data = await res.json();
    if (!res.ok) { Vault.toast(data.error || 'Ошибка загрузки', 'error'); return; }

    var start = contentInput.selectionStart, end = contentInput.selectionEnd;
    var mdImg = '![' + (file.name || 'image.png') + '](attachment:' + data.id + ')';
    contentInput.value = contentInput.value.slice(0, start) + mdImg + contentInput.value.slice(end);
    contentInput.selectionStart = contentInput.selectionEnd = start + mdImg.length;
    contentInput.focus();
    Vault.toast('Картинка добавлена', 'success');
    if (previewVisible) renderMarkdownPreview();
  }

  document.getElementById('btn-pick-image').addEventListener('click', function() { document.getElementById('img-file').click(); });
  document.getElementById('img-file').addEventListener('change', function(e) { if (e.target.files[0]) uploadAndInsertImage(e.target.files[0]); e.target.value = ''; });
  contentInput.addEventListener('dragover', function(e) { e.preventDefault(); contentInput.classList.add('drag-over'); });
  contentInput.addEventListener('dragleave', function() { contentInput.classList.remove('drag-over'); });
  contentInput.addEventListener('drop', function(e) {
    e.preventDefault(); contentInput.classList.remove('drag-over');
    if (e.dataTransfer && e.dataTransfer.files.length) uploadAndInsertImage(e.dataTransfer.files[0]);
  });
  contentInput.addEventListener('paste', function(e) {
    if (!e.clipboardData || !e.clipboardData.items) return;
    for (var i = 0; i < e.clipboardData.items.length; i++) {
      if (e.clipboardData.items[i].type.indexOf('image/') === 0) {
        e.preventDefault(); uploadAndInsertImage(e.clipboardData.items[i].getAsFile()); break;
      }
    }
  });

  // Сохранение, удаление и отправка на почту
  document.getElementById('btn-save-note').addEventListener('click', async function() {
    var token = localStorage.getItem('access_token');
    var title = titleInput.value.trim() || 'Без названия';
    var content = contentInput.value;
    if (!content.trim()) { Vault.toast('Введите текст заметки', 'error'); return; }
    this.disabled = true;
    try {
      if (Vault.selectedNoteId) await fetch('/notes/' + Vault.selectedNoteId, { method: 'DELETE', headers: { 'Authorization': 'Bearer ' + token } });
      var res = await fetch('/notes', {
        method: 'POST', headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
        body: JSON.stringify({ title: title, content: content })
      });
      var saved = await res.json();
      if (!res.ok) { Vault.toast(saved.error || 'Ошибка', 'error'); return; }
      Vault.selectedNoteId = saved.id;
      metaEl.textContent = 'Сохранено';
      btnDeleteNote.classList.remove('hidden');
      Vault.toast('Заметка сохранена', 'success');
      await Vault.loadNotes();
    } finally { this.disabled = false; }
  });

  btnDeleteNote.addEventListener('click', async function() {
    if (!Vault.selectedNoteId) return;
    var token = localStorage.getItem('access_token');
    var res = await fetch('/notes/' + Vault.selectedNoteId, { method: 'DELETE', headers: { 'Authorization': 'Bearer ' + token } });
    if (res.ok) { Vault.toast('Заметка удалена', 'success'); Vault.resetEditor(); await Vault.loadNotes(); }
  });

  document.getElementById('btn-open-share').addEventListener('click', function() {
    document.getElementById('share-bar').classList.toggle('hidden');
    document.getElementById('share-email').focus();
  });
  document.getElementById('btn-cancel-share').addEventListener('click', function() { document.getElementById('share-bar').classList.add('hidden'); });
  document.getElementById('btn-send-share').addEventListener('click', async function() {
    var toEmail = document.getElementById('share-email').value.trim();
    if (!Vault.isValidEmail(toEmail)) { Vault.toast('Введите корректный Email получателя', 'error'); return; }
    var token = localStorage.getItem('access_token');
    this.disabled = true;
    try {
      var res = await fetch('/notes/share', {
        method: 'POST', headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
        body: JSON.stringify({ to_email: toEmail, title: titleInput.value.trim() || 'Без названия', content: contentInput.value })
      });
      var data = await res.json();
      if (!res.ok) { Vault.toast(data.error || 'Ошибка отправки', 'error'); return; }
      Vault.toast(data.message || 'Письмо отправлено', 'success');
      document.getElementById('share-bar').classList.add('hidden');
      document.getElementById('share-email').value = '';
    } finally { this.disabled = false; }
  });
})();
