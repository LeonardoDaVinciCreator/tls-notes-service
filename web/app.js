(function() {
  var mode = 'login';
  var notes = [];
  var selectedNoteId = null;
  var previewVisible = false;
  var graphNodes = [];

  var emailInput = document.getElementById('email');
  var phoneInput = document.getElementById('phone');
  var passwordInput = document.getElementById('password');
  var otpInput = document.getElementById('otp-code');
  var authError = document.getElementById('auth-error');
  var otpError = document.getElementById('otp-error');

  var notesListEl = document.getElementById('notes-list');
  var searchInput = document.getElementById('notes-search');
  var titleInput = document.getElementById('note-title');
  var contentInput = document.getElementById('note-content');
  var previewEl = document.getElementById('note-preview');
  var metaEl = document.getElementById('note-meta');
  var linksBar = document.getElementById('note-links-bar');
  var btnDeleteNote = document.getElementById('btn-delete-note');
  var btnTogglePreview = document.getElementById('btn-toggle-preview');

  function toast(msg, type) {
    var box = document.getElementById('toast-container');
    var el = document.createElement('div');
    el.className = 'toast' + (type === 'error' ? ' toast-error' : type === 'success' ? ' toast-success' : '');
    el.textContent = msg;
    box.appendChild(el);
    setTimeout(function() { el.remove(); }, 4000);
  }

  function onlyDigits(str) {
    var out = '';
    for (var i = 0; i < str.length; i++) if (str[i] >= '0' && str[i] <= '9') out += str[i];
    return out;
  }

  function isValidEmail(val) {
    var at = val.indexOf('@'), dot = val.lastIndexOf('.');
    return at > 0 && dot > at + 1 && dot < val.length - 1 && val.indexOf(' ') === -1;
  }

  // Маска телефона
  phoneInput.addEventListener('input', function() {
    var d = onlyDigits(phoneInput.value);
    if (!d) { phoneInput.value = ''; return; }
    d = (d[0] === '8' || d[0] === '7') ? '7' + d.slice(1) : '7' + d;
    d = d.slice(0, 11);
    var res = '+7';
    if (d.length > 1) res += ' (' + d.slice(1, 4);
    if (d.length >= 5) res += ') ' + d.slice(4, 7);
    if (d.length >= 8) res += '-' + d.slice(7, 9);
    if (d.length >= 10) res += '-' + d.slice(9, 11);
    phoneInput.value = res;
  });

  emailInput.addEventListener('input', function() {
    emailInput.value = emailInput.value.trim().toLowerCase();
    emailInput.classList.toggle('invalid', emailInput.value.length > 0 && !isValidEmail(emailInput.value));
  });

  otpInput.addEventListener('input', function() { otpInput.value = onlyDigits(otpInput.value); });

  // Навигация между разделами
  document.querySelectorAll('.nav-btn').forEach(function(btn) {
    btn.addEventListener('click', function() {
      var target = btn.getAttribute('data-sec');
      document.querySelectorAll('.nav-btn').forEach(function(b) { b.classList.remove('active'); });
      btn.classList.add('active');
      document.getElementById('sec-notes').classList.toggle('hidden', target !== 'notes');
      document.getElementById('sec-graph').classList.toggle('hidden', target !== 'graph');
      document.getElementById('sec-settings').classList.toggle('hidden', target !== 'settings');
      if (target === 'graph') drawGraph();
      if (target === 'settings') loadSettings();
    });
  });

  // Выбор шрифта и размера
  document.getElementById('font-family').addEventListener('change', function(e) {
    document.documentElement.style.setProperty('--editor-font', e.target.value);
  });
  document.getElementById('font-size').addEventListener('change', function(e) {
    document.documentElement.style.setProperty('--editor-size', e.target.value);
  });

  // Вход и регистрация
  function switchTab(newMode) {
    mode = newMode;
    document.getElementById('tab-login').classList.toggle('active', mode === 'login');
    document.getElementById('tab-register').classList.toggle('active', mode === 'register');
    document.getElementById('step-credentials').classList.remove('hidden');
    document.getElementById('step-otp').classList.add('hidden');
    authError.textContent = '';
  }
  document.getElementById('tab-login').addEventListener('click', function() { switchTab('login'); });
  document.getElementById('tab-register').addEventListener('click', function() { switchTab('register'); });
  document.getElementById('btn-back').addEventListener('click', function() {
    document.getElementById('step-otp').classList.add('hidden');
    document.getElementById('step-credentials').classList.remove('hidden');
  });

  document.getElementById('btn-submit-creds').addEventListener('click', async function() {
    var email = emailInput.value, phone = phoneInput.value, password = passwordInput.value;
    authError.textContent = '';
    if (!isValidEmail(email)) { authError.textContent = 'Введите корректный Email'; return; }
    if (onlyDigits(phone).length !== 11) { authError.textContent = 'Введите полный номер телефона'; return; }
    if (password.length < 8) { authError.textContent = 'Пароль минимум 8 символов'; return; }

    this.disabled = true;
    try {
      var res = await fetch(mode === 'login' ? '/auth/login' : '/auth/register', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: email, phone: phone, password: password })
      });
      var data = await res.json();
      if (!res.ok) { authError.textContent = data.error || 'Ошибка'; return; }
      toast(data.message || 'Код отправлен', 'success');
      document.getElementById('step-credentials').classList.add('hidden');
      document.getElementById('step-otp').classList.remove('hidden');
      otpInput.value = ''; otpInput.focus();
    } finally { this.disabled = false; }
  });

  document.getElementById('btn-submit-otp').addEventListener('click', async function() {
    var email = emailInput.value, code = otpInput.value;
    otpError.textContent = '';
    if (code.length !== 6) { otpError.textContent = 'Введите 6 цифр кода'; return; }

    this.disabled = true;
    try {
      var res = await fetch(mode === 'login' ? '/auth/login/confirm' : '/auth/register/verify', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: email, code: code })
      });
      var data = await res.json();
      if (!res.ok) { otpError.textContent = data.error || 'Неверный код'; return; }
      if (data.access_token) {
        localStorage.setItem('access_token', data.access_token);
        localStorage.setItem('user_email', email);
        openApp();
      }
    } finally { this.disabled = false; }
  });

  function openApp() {
    document.getElementById('auth-view').classList.add('hidden');
    document.getElementById('app-view').classList.remove('hidden');
    document.getElementById('user-email-display').textContent = localStorage.getItem('user_email') || 'Аккаунт';
    resetEditor();
    loadNotes();
  }

  function logout() {
    localStorage.removeItem('access_token');
    localStorage.removeItem('user_email');
    document.getElementById('app-view').classList.add('hidden');
    document.getElementById('auth-view').classList.remove('hidden');
    switchTab('login');
  }
  document.getElementById('btn-logout').addEventListener('click', logout);

  // Редактор заметок
  function resetEditor() {
    selectedNoteId = null;
    titleInput.value = '';
    contentInput.value = '';
    metaEl.textContent = 'Новая заметка';
    btnDeleteNote.classList.add('hidden');
    setPreview(false);
    updateLinksBar();
    renderNotesList();
  }

  document.getElementById('btn-new-note').addEventListener('click', function() {
    resetEditor();
    titleInput.focus();
  });

  document.getElementById('md-file').addEventListener('change', function(e) {
    var file = e.target.files[0];
    if (!file) return;
    var reader = new FileReader();
    reader.onload = function(ev) {
      resetEditor();
      titleInput.value = file.name.replace(/\.[^/.]+$/, "");
      contentInput.value = ev.target.result;
      metaEl.textContent = 'Импорт: ' + file.name;
      updateLinksBar();
      toast('Файл прочитан. Нажмите «Сохранить».', 'success');
    };
    reader.readAsText(file, 'UTF-8');
    e.target.value = '';
  });

  // Расширенный тулбар
  document.querySelectorAll('[data-md]').forEach(function(btn) {
    btn.addEventListener('click', function() {
      var cmd = btn.getAttribute('data-md');
      var start = contentInput.selectionStart, end = contentInput.selectionEnd;
      var sel = contentInput.value.slice(start, end);
      var ins = '';

      if (cmd === 'bold') ins = '**' + (sel || 'жирный') + '**';
      if (cmd === 'italic') ins = '*' + (sel || 'курсив') + '*';
      if (cmd === 'strike') ins = '~~' + (sel || 'зачеркнутый') + '~~';
      if (cmd === 'h1') ins = '# ' + (sel || 'Заголовок 1');
      if (cmd === 'h2') ins = '## ' + (sel || 'Заголовок 2');
      if (cmd === 'h3') ins = '### ' + (sel || 'Заголовок 3');
      if (cmd === 'ul') ins = '- ' + (sel || 'Пункт списка');
      if (cmd === 'ol') ins = '1. ' + (sel || 'Первый пункт');
      if (cmd === 'task') ins = '- [ ] ' + (sel || 'Задача');
      if (cmd === 'quote') ins = '> ' + (sel || 'Цитата');
      if (cmd === 'inlinecode') ins = '`' + (sel || 'код') + '`';
      if (cmd === 'code') ins = '```\n' + (sel || 'блок кода') + '\n```';
      if (cmd === 'link') ins = '[' + (sel || 'Текст ссылки') + '](https://example.com)';
      if (cmd === 'wikilink') ins = '[[' + (sel || 'Название заметки') + ']]';
      if (cmd === 'hr') ins = '\n---\n';
      if (cmd === 'table') ins = '\n| Столбец 1 | Столбец 2 |\n| --- | --- |\n| Значение 1 | Значение 2 |\n';

      contentInput.value = contentInput.value.slice(0, start) + ins + contentInput.value.slice(end);
      contentInput.focus();
      updateLinksBar();
      if (previewVisible) renderMarkdownPreview();
    });
  });

  contentInput.addEventListener('input', updateLinksBar);

  // Поиск [[Связей]] в тексте заметки

function extractWikiLinks(text) {
var found = [];
var idx = 0;
while ((idx = text.indexOf('[[', idx)) !== -1) {
var end = text.indexOf(']]', idx + 2);
if (end === -1) break;
var target = text.slice(idx + 2, end).trim();
if (target && found.indexOf(target) === -1) found.push(target);
idx = end + 2;
}
return found;
}
function updateLinksBar() {
var outgoing = extractWikiLinks(contentInput.value);
var currentTitle = titleInput.value.trim().toLowerCase();
var incoming = notes.filter(function(n) {
if (!currentTitle || n.id === selectedNoteId) return false;
return extractWikiLinks(n.content).some(function(t) { return t.toLowerCase() === currentTitle; });
});
linksBar.innerHTML = '';
if (outgoing.length === 0 && incoming.length === 0) {
linksBar.innerHTML = 'Связи: добавьте [[Название заметки]] в текст';
return;
}
outgoing.forEach(function(target) {
var pill = document.createElement('span');
pill.className = 'link-pill';
pill.textContent = '→ ' + target;
pill.onclick = function() { openOrCreateByTitle(target); };
linksBar.appendChild(pill);
});
incoming.forEach(function(src) {
var pill = document.createElement('span');
pill.className = 'link-pill';
pill.textContent = '← ' + src.title;
pill.onclick = function() { selectNote(src); };
linksBar.appendChild(pill);
});
}
function openOrCreateByTitle(targetTitle) {
var found = notes.find(function(n) { return n.title.toLowerCase() === targetTitle.toLowerCase(); });
if (found) {
selectNote(found);
toast('Открыта связанная заметка: ' + found.title, 'success');
} else {
resetEditor();
titleInput.value = targetTitle;
contentInput.value = '# ' + targetTitle + '\n\n';
toast('Создана заготовка для новой заметки: ' + targetTitle, 'success');
}
} 
 
    async function uploadAndInsertImage(file) {
    if (!file || !file.type.startsWith('image/')) {
      toast('Можно загружать только изображения', 'error');
      return;
    }

    var token = localStorage.getItem('access_token');
    var formData = new FormData();
    formData.append('image', file);

    toast('Загрузка картинки в БД...', 'success');
    try {
      var res = await fetch('/images', {
        method: 'POST',
        headers: { 'Authorization': 'Bearer ' + token },
        body: formData
      });
      var data = await res.json();
      if (!res.ok) {
        toast(data.error || 'Ошибка загрузки', 'error');
        return;
      }

      var start = contentInput.selectionStart;
      var end = contentInput.selectionEnd;
      var imgId = data.id || (data.url ? data.url.replace('/images/', '') : '');
      var mdImg = '![' + (file.name || 'image.png') + '](attachment:' + imgId + ')';
      contentInput.value = contentInput.value.slice(0, start) + mdImg + contentInput.value.slice(end);
      contentInput.selectionStart = contentInput.selectionEnd = start + mdImg.length;
      contentInput.focus();

      toast('Картинка добавлена', 'success');
      if (previewVisible) renderMarkdownPreview();
    } catch (err) {
      toast('Ошибка сети: ' + err.message, 'error');
    }
  }

  document.getElementById('btn-pick-image').addEventListener('click', function() {
    document.getElementById('img-file').click();
  });

  document.getElementById('img-file').addEventListener('change', function(e) {
    if (e.target.files[0]) uploadAndInsertImage(e.target.files[0]);
    e.target.value = '';
  });

  // Перетаскивание картинки (Drag & Drop) прямо в текстовое поле
  contentInput.addEventListener('dragover', function(e) {
    e.preventDefault();
    contentInput.classList.add('drag-over');
  });

  contentInput.addEventListener('dragleave', function() {
    contentInput.classList.remove('drag-over');
  });

  contentInput.addEventListener('drop', function(e) {
    e.preventDefault();
    contentInput.classList.remove('drag-over');
    if (e.dataTransfer && e.dataTransfer.files.length > 0) {
      uploadAndInsertImage(e.dataTransfer.files[0]);
    }
  });

  // Вставка скриншота из буфера обмена (Ctrl + V)
  contentInput.addEventListener('paste', function(e) {
    if (!e.clipboardData || !e.clipboardData.items) return;
    for (var i = 0; i < e.clipboardData.items.length; i++) {
      if (e.clipboardData.items[i].type.indexOf('image/') === 0) {
        e.preventDefault();
        uploadAndInsertImage(e.clipboardData.items[i].getAsFile());
        break;
      }
    }
  });


  // Серверный рендер Markdown через Go (goldmark + bluemonday)
  async function renderMarkdownPreview() {
    var token = localStorage.getItem('access_token');
    previewEl.innerHTML = '<p class="muted">Рендеринг на сервере...</p>';
    var res = await fetch('/notes/preview', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer ' + token
      },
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

function selectNote(n) {
selectedNoteId = n.id;
titleInput.value = n.title;
contentInput.value = n.content;
metaEl.textContent = 'Сохранено';
btnDeleteNote.classList.remove('hidden');
if (previewVisible) renderMarkdownPreview();
updateLinksBar();
renderNotesList();
}
async function loadNotes() {
var token = localStorage.getItem('access_token');
if (!token) return;
var res = await fetch('/notes', { headers: { 'Authorization': 'Bearer ' + token } });
if (res.status === 401) { logout(); return; }
notes = await res.json() || [];
renderNotesList();
updateLinksBar();
}
function renderNotesList() {
var q = searchInput.value.trim().toLowerCase();
var filtered = notes.filter(function(n) {
return !q || n.title.toLowerCase().includes(q) || n.content.toLowerCase().includes(q);
});
notesListEl.innerHTML = '';
if (filtered.length === 0) {
notesListEl.innerHTML = 'Заметок пока нет';
return;
}
filtered.forEach(function(n) {
var btn = document.createElement('button');
btn.type = 'button';
btn.className = 'note-item' + (n.id === selectedNoteId ? ' active' : '');
var t = document.createElement('span'); t.className = 'note-item-title'; t.textContent = n.title;
var s = document.createElement('span'); s.className = 'note-item-snippet'; s.textContent = n.content.slice(0, 60);
btn.appendChild(t); btn.appendChild(s);
btn.onclick = function() { selectNote(n); };
notesListEl.appendChild(btn);
});
}
searchInput.addEventListener('input', renderNotesList);
document.getElementById('btn-save-note').addEventListener('click', async function() {
var token = localStorage.getItem('access_token');
var title = titleInput.value.trim() || 'Без названия';
var content = contentInput.value;
if (!content.trim()) { toast('Введите текст заметки', 'error'); return; }
this.disabled = true;
try {
if (selectedNoteId) {
await fetch('/notes/' + selectedNoteId, { method: 'DELETE', headers: { 'Authorization': 'Bearer ' + token } });
}
var res = await fetch('/notes', {
method: 'POST',
headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
body: JSON.stringify({ title: title, content: content })
});
var saved = await res.json();
if (!res.ok) { toast(saved.error || 'Ошибка', 'error'); return; }
selectedNoteId = saved.id;
metaEl.textContent = 'Сохранено';
btnDeleteNote.classList.remove('hidden');
toast('Заметка сохранена', 'success');
await loadNotes();
} finally { this.disabled = false; }
});
btnDeleteNote.addEventListener('click', async function() {
if (!selectedNoteId) return;
var token = localStorage.getItem('access_token');
var res = await fetch('/notes/' + selectedNoteId, { method: 'DELETE', headers: { 'Authorization': 'Bearer ' + token } });
if (res.ok) { toast('Заметка удалена', 'success'); resetEditor(); await loadNotes(); }
});

// Интерактивный физический граф связей (Canvas)
  var graphState = {
    nodes: [],
    edges: [],
    view: { x: 0, y: 0, scale: 1 },
    dragNode: null,
    pan: null,
    hoverId: null,
    moved: false,
    alpha: 0,
    raf: 0
  };

  function worldToScreen(x, y, w, h) {
    return {
      x: w / 2 + x * graphState.view.scale + graphState.view.x,
      y: h / 2 + y * graphState.view.scale + graphState.view.y
    };
  }

  function screenToWorld(x, y, w, h) {
    return {
      x: (x - w / 2 - graphState.view.x) / graphState.view.scale,
      y: (y - h / 2 - graphState.view.y) / graphState.view.scale
    };
  }

  function getNodeRadius(node) {
    var base = 8 + Math.min(node.linksCount || 0, 12) * 1.4;
    return Math.max(5, Math.min(28, base * graphState.view.scale));
  }

  function drawGraph() {
    var canvas = document.getElementById('graph-canvas');
    var rect = canvas.parentElement.getBoundingClientRect();
    canvas.width = rect.width;
    canvas.height = rect.height;

    var prevMap = {};
    graphState.nodes.forEach(function(n) { prevMap[n.id] = n; });

    var count = Math.max(1, notes.length);
    graphState.nodes = notes.map(function(n, idx) {
      var old = prevMap[n.id];
      var angle = idx * Math.PI * (3 - Math.sqrt(5));
      var rad = Math.min(canvas.width, canvas.height) * 0.28 * Math.sqrt((idx + 1) / count);
      return {
        id: n.id,
        note: n,
        title: n.title,
        linksCount: 0,
        x: old ? old.x : Math.cos(angle) * rad,
        y: old ? old.y : Math.sin(angle) * rad,
        vx: 0,
        vy: 0
      };
    });

    graphState.edges = [];
    graphState.nodes.forEach(function(src) {
      var targets = extractWikiLinks(src.note.content);
      targets.forEach(function(tTitle) {
        var dst = graphState.nodes.find(function(g) { return g.title.toLowerCase() === tTitle.toLowerCase(); });
        if (dst && dst.id !== src.id) {
          var exists = graphState.edges.some(function(e) {
            return (e.source === src.id && e.target === dst.id) || (e.source === dst.id && e.target === src.id);
          });
          if (!exists) {
            graphState.edges.push({ source: src.id, target: dst.id });
            src.linksCount++;
            dst.linksCount++;
          }
        }
      });
    });

    graphState.alpha = 1;
    startGraphLoop();
  }

    function stepGraphPhysics() {
    var nodes = graphState.nodes;
    if (!nodes.length) return;

    var springLen = 150;

    for (var i = 0; i < nodes.length; i++) {
      nodes[i].fx = 0;
      nodes[i].fy = 0;
    }

    // Мягкое отталкивание, чтобы узлы не слипались в кучу
    for (var i = 0; i < nodes.length; i++) {
      for (var j = i + 1; j < nodes.length; j++) {
        var a = nodes[i], b = nodes[j];
        var dx = b.x - a.x, dy = b.y - a.y;
        var distSq = dx * dx + dy * dy;
        if (distSq < 1) { dx = (Math.random() - 0.5) * 2; dy = (Math.random() - 0.5) * 2; distSq = 4; }
        var dist = Math.sqrt(distSq);
        if (dist < 260) {
          var force = 1800 / distSq;
          var fx = (dx / dist) * force, fy = (dy / dist) * force;
          a.fx -= fx; a.fy -= fy;
          b.fx += fx; b.fy += fy;
        }
      }
    }

    // Мягкие пружины между связанными заметками (натягиваются и тянут соседей)
    graphState.edges.forEach(function(e) {
      var a = nodes.find(function(n) { return n.id === e.source; });
      var b = nodes.find(function(n) { return n.id === e.target; });
      if (!a || !b) return;
      var dx = b.x - a.x, dy = b.y - a.y;
      var dist = Math.sqrt(dx * dx + dy * dy) || 1;
      var force = (dist - springLen) * 0.004;
      var fx = (dx / dist) * force, fy = (dy / dist) * force;
      a.fx += fx; a.fy += fy;
      b.fx -= fx; b.fy -= fy;
    });

    // Вязкое торможение (плавное затухание скорости без отскоков назад)
    for (var k = 0; k < nodes.length; k++) {
      var n = nodes[k];
      if (graphState.dragNode && graphState.dragNode.id === n.id) {
        n.vx = 0; n.vy = 0;
        continue;
      }
      n.vx = (n.vx + n.fx) * 0.88;
      n.vy = (n.vy + n.fy) * 0.88;
      n.x += n.vx;
      n.y += n.vy;
    }

    graphState.alpha *= 0.992;
  }


  function renderGraphCanvas() {
    var canvas = document.getElementById('graph-canvas');
    if (!canvas) return;
    var ctx = canvas.getContext('2d');
    var w = canvas.width, h = canvas.height;
    ctx.clearRect(0, 0, w, h);

    if (!graphState.nodes.length) {
      ctx.fillStyle = '#93a1ba';
      ctx.font = '14px sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText('Создайте заметки со ссылками [[Название]], чтобы увидеть граф', w / 2, h / 2);
      return;
    }

    var hover = graphState.hoverId;

    // Отрисовка связей
    graphState.edges.forEach(function(e) {
      var a = graphState.nodes.find(function(n) { return n.id === e.source; });
      var b = graphState.nodes.find(function(n) { return n.id === e.target; });
      if (!a || !b) return;
      var p1 = worldToScreen(a.x, a.y, w, h);
      var p2 = worldToScreen(b.x, b.y, w, h);
      var active = hover && (e.source === hover || e.target === hover);

      ctx.strokeStyle = active ? '#7c9cff' : '#26334d';
      ctx.globalAlpha = hover ? (active ? 0.95 : 0.2) : 0.65;
      ctx.lineWidth = active ? 2.2 : 1.3;
      ctx.beginPath();
      ctx.moveTo(p1.x, p1.y);
      ctx.lineTo(p2.x, p2.y);
      ctx.stroke();
    });
    ctx.globalAlpha = 1;

    // Отрисовка узлов
    graphState.nodes.forEach(function(n) {
      var p = worldToScreen(n.x, n.y, w, h);
      var r = getNodeRadius(n);
      var isHover = n.id === hover;

      var grad = ctx.createRadialGradient(p.x - r * 0.3, p.y - r * 0.3, 1, p.x, p.y, r);
      grad.addColorStop(0, isHover ? '#a78bfa' : '#7c9cff');
      grad.addColorStop(1, isHover ? '#7c9cff' : '#a78bfa');

      ctx.beginPath();
      ctx.arc(p.x, p.y, r, 0, Math.PI * 2);
      ctx.fillStyle = grad;
      ctx.fill();
      ctx.strokeStyle = isHover ? '#ffffff' : 'rgba(255,255,255,0.2)';
      ctx.lineWidth = isHover ? 2 : 1;
      ctx.stroke();

      var fontSize = Math.max(10, Math.min(15, 12 * graphState.view.scale));
      ctx.font = '600 ' + fontSize + 'px Inter, sans-serif';
      ctx.fillStyle = isHover ? '#ffffff' : '#e8edf7';
      ctx.textAlign = 'center';
      ctx.fillText(n.title, p.x, p.y + r + 15);
    });
  }

  function startGraphLoop() {
    if (graphState.raf) return;
    function tick() {
      graphState.raf = 0;
      if (document.getElementById('sec-graph').classList.contains('hidden')) return;
      stepGraphPhysics();
      renderGraphCanvas();
      if (graphState.alpha > 0.02 || graphState.dragNode) {
        graphState.raf = requestAnimationFrame(tick);
      }
    }
    graphState.raf = requestAnimationFrame(tick);
  }

  function hitTestNode(mx, my, w, h) {
    for (var i = graphState.nodes.length - 1; i >= 0; i--) {
      var n = graphState.nodes[i];
      var p = worldToScreen(n.x, n.y, w, h);
      var r = getNodeRadius(n) + 5;
      if (Math.hypot(mx - p.x, my - p.y) <= r) return n;
    }
    return null;
  }

    var gCanvas = document.getElementById('graph-canvas');

  gCanvas.addEventListener('pointerdown', function(e) {
    var rect = gCanvas.getBoundingClientRect();
    var mx = e.clientX - rect.left, my = e.clientY - rect.top;
    var hit = hitTestNode(mx, my, gCanvas.width, gCanvas.height);
    gCanvas.setPointerCapture(e.pointerId);
    graphState.moved = false;

    if (hit) {
      var world = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
      graphState.dragNode = { id: hit.id, ox: hit.x - world.x, oy: hit.y - world.y };
      graphState.alpha = Math.max(graphState.alpha, 0.5);
    } else {
      graphState.pan = { sx: mx, sy: my, vx: graphState.view.x, vy: graphState.view.y };
    }
    gCanvas.classList.add('is-grabbing');
    startGraphLoop();
  });

  gCanvas.addEventListener('pointermove', function(e) {
    var rect = gCanvas.getBoundingClientRect();
    var mx = e.clientX - rect.left, my = e.clientY - rect.top;

    if (graphState.dragNode) {
      var world = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
      var node = graphState.nodes.find(function(n) { return n.id === graphState.dragNode.id; });
      if (node) {
        node.x = world.x + graphState.dragNode.ox;
        node.y = world.y + graphState.dragNode.oy;
      }
      graphState.moved = true;
      graphState.alpha = Math.max(graphState.alpha, 0.35);
      startGraphLoop();
      return;
    }

    if (graphState.pan) {
      var dx = mx - graphState.pan.sx, dy = my - graphState.pan.sy;
      if (Math.abs(dx) + Math.abs(dy) > 3) graphState.moved = true;
      graphState.view.x = graphState.pan.vx + dx;
      graphState.view.y = graphState.pan.vy + dy;
      renderGraphCanvas();
      return;
    }

    var hit = hitTestNode(mx, my, gCanvas.width, gCanvas.height);
    var nextHover = hit ? hit.id : null;
    if (nextHover !== graphState.hoverId) {
      graphState.hoverId = nextHover;
      renderGraphCanvas();
    }
    gCanvas.style.cursor = hit ? 'pointer' : 'grab';
  });

  gCanvas.addEventListener('pointerup', function(e) {
    var dragged = graphState.dragNode;
    var wasMoved = graphState.moved;
    graphState.dragNode = null;
    graphState.pan = null;
    gCanvas.classList.remove('is-grabbing');
    if (gCanvas.hasPointerCapture(e.pointerId)) gCanvas.releasePointerCapture(e.pointerId);

    if (dragged && !wasMoved) {
      var node = graphState.nodes.find(function(n) { return n.id === dragged.id; });
      if (node) {
        document.querySelector('[data-sec="notes"]').click();
        selectNote(node.note);
      }
    }
  });

  gCanvas.addEventListener('wheel', function(e) {
    e.preventDefault();
    var rect = gCanvas.getBoundingClientRect();
    var mx = e.clientX - rect.left, my = e.clientY - rect.top;
    var before = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
    var factor = Math.exp(-e.deltaY * 0.0015);
    graphState.view.scale = Math.min(3.2, Math.max(0.3, graphState.view.scale * factor));
    var after = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
    graphState.view.x += (after.x - before.x) * graphState.view.scale;
    graphState.view.y += (after.y - before.y) * graphState.view.scale;
    renderGraphCanvas();
  }, { passive: false });

  function zoomGraphBy(factor) {
    var cx = gCanvas.width / 2, cy = gCanvas.height / 2;
    var before = screenToWorld(cx, cy, gCanvas.width, gCanvas.height);
    graphState.view.scale = Math.min(3.2, Math.max(0.3, graphState.view.scale * factor));
    var after = screenToWorld(cx, cy, gCanvas.width, gCanvas.height);
    graphState.view.x += (after.x - before.x) * graphState.view.scale;
    graphState.view.y += (after.y - before.y) * graphState.view.scale;
    renderGraphCanvas();
  }

  document.getElementById('graph-zoom-in').addEventListener('click', function() { zoomGraphBy(1.25); });
  document.getElementById('graph-zoom-out').addEventListener('click', function() { zoomGraphBy(0.8); });
  document.getElementById('graph-reset').addEventListener('click', function() {
    graphState.view = { x: 0, y: 0, scale: 1 };
    graphState.alpha = 0.5;
    startGraphLoop();
  });
  document.getElementById('btn-redraw-graph').addEventListener('click', drawGraph);


// Настройки .env (SMTP)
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
}
document.getElementById('btn-save-settings').addEventListener('click', async function() {
var token = localStorage.getItem('access_token');
var payload = {
smtp_host: document.getElementById('set-smtp-host').value,
smtp_port: document.getElementById('set-smtp-port').value,
smtp_user: document.getElementById('set-smtp-user').value,
smtp_pass: document.getElementById('set-smtp-pass').value
};
this.disabled = true;
try {
var res = await fetch('/settings', {
method: 'PUT',
headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
body: JSON.stringify(payload)
});
var data = await res.json();
if (!res.ok) { toast(data.error || 'Ошибка сохранения', 'error'); return; }
toast(data.message || 'Настройки сохранены в .env', 'success');
loadSettings();
} finally { this.disabled = false; }
});
if (localStorage.getItem('access_token')) openApp();

  document.getElementById('btn-open-share').addEventListener('click', function() {
    document.getElementById('share-bar').classList.toggle('hidden');
    document.getElementById('share-email').focus();
  });

  document.getElementById('btn-cancel-share').addEventListener('click', function() {
    document.getElementById('share-bar').classList.add('hidden');
  });

  document.getElementById('btn-send-share').addEventListener('click', async function() {
    var toEmail = document.getElementById('share-email').value.trim();
    if (!isValidEmail(toEmail)) {
      toast('Введите корректный Email получателя', 'error');
      return;
    }
    var token = localStorage.getItem('access_token');
    this.disabled = true;
    try {
      var res = await fetch('/notes/share', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token },
        body: JSON.stringify({
          to_email: toEmail,
          title: titleInput.value.trim() || 'Без названия',
          content: contentInput.value
        })
      });
      var data = await res.json();
      if (!res.ok) {
        toast(data.error || 'Ошибка отправки', 'error');
        return;
      }
      toast(data.message || 'Письмо отправлено', 'success');
      document.getElementById('share-bar').classList.add('hidden');
      document.getElementById('share-email').value = '';
    } finally {
      this.disabled = false;
    }
  });

  if (localStorage.getItem('access_token')) openApp();
})();