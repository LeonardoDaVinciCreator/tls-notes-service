window.Vault = {
  notes: [],
  selectedNoteId: null,

  toast: function(msg, type) {
    var box = document.getElementById('toast-container');
    var el = document.createElement('div');
    el.className = 'toast' + (type === 'error' ? ' toast-error' : type === 'success' ? ' toast-success' : '');
    el.textContent = msg;
    box.appendChild(el);
    setTimeout(function() { el.remove(); }, 4000);
  },

  onlyDigits: function(str) {
    var out = '';
    for (var i = 0; i < str.length; i++) if (str[i] >= '0' && str[i] <= '9') out += str[i];
    return out;
  },

  isValidEmail: function(val) {
    var at = val.indexOf('@'), dot = val.lastIndexOf('.');
    return at > 0 && dot > at + 1 && dot < val.length - 1 && val.indexOf(' ') === -1;
  },

  logout: function() {
    localStorage.removeItem('access_token');
    localStorage.removeItem('user_email');
    document.getElementById('app-view').classList.add('hidden');
    document.getElementById('auth-view').classList.remove('hidden');
  }
};

(function() {
  var mode = 'login';
  var emailInput = document.getElementById('email');
  var phoneInput = document.getElementById('phone');
  var passwordInput = document.getElementById('password');
  var otpInput = document.getElementById('otp-code');
  var authError = document.getElementById('auth-error');
  var otpError = document.getElementById('otp-error');

  phoneInput.addEventListener('input', function() {
    var d = Vault.onlyDigits(phoneInput.value);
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
    emailInput.classList.toggle('invalid', emailInput.value.length > 0 && !Vault.isValidEmail(emailInput.value));
  });

  otpInput.addEventListener('input', function() { otpInput.value = Vault.onlyDigits(otpInput.value); });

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
    if (!Vault.isValidEmail(email)) { authError.textContent = 'Введите корректный Email'; return; }
    if (Vault.onlyDigits(phone).length !== 11) { authError.textContent = 'Введите полный номер телефона'; return; }
    if (password.length < 8) { authError.textContent = 'Пароль минимум 8 символов'; return; }

    this.disabled = true;
    try {
      var res = await fetch(mode === 'login' ? '/auth/login' : '/auth/register', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: email, phone: phone, password: password })
      });
      var data = await res.json();
      if (!res.ok) { authError.textContent = data.error || 'Ошибка'; return; }
      Vault.toast(data.message || 'Код отправлен', 'success');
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
        Vault.openApp();
      }
    } finally { this.disabled = false; }
  });

  document.getElementById('btn-logout').addEventListener('click', Vault.logout);

  Vault.openApp = function() {
    document.getElementById('auth-view').classList.add('hidden');
    document.getElementById('app-view').classList.remove('hidden');
    document.getElementById('user-email-display').textContent = localStorage.getItem('user_email') || 'Аккаунт';
    Vault.resetEditor();
    Vault.loadNotes();
  };
})();
