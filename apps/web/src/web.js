// Skrip kecil website. Harus berupa file, bukan inline: CSP server hanya mengizinkan skrip dari domain sendiri.
(function () {
  // Font dimuat tanpa menahan render (media="print"), lalu diaktifkan di sini.
  document.querySelectorAll('link[data-font]').forEach(function (l) { l.media = 'all'; });

  var el = document.getElementById('nav-user');
  if (!el) return;
  // Nama pengguna diisi lewat textContent/title, bukan innerHTML, karena isinya bebas diketik saat mendaftar.
  fetch('/api/v1/me', { credentials: 'include' }).then(function (r) {
    if (r.ok) return r.json();
    throw new Error('belum masuk');
  }).then(function (d) {
    var u = d.user || {}, nm = u.name || u.email || 'Pengguna', role = u.role || '';
    var a = document.createElement('a');
    a.className = 'user-btn';
    a.href = role === 'superadmin' || role === 'admin' ? '/app/admin' : '/app/undanganku';
    a.setAttribute('aria-label', 'Akun ' + nm);
    a.title = nm + ' (' + role + ')';
    a.textContent = nm.charAt(0).toUpperCase();
    var b = document.createElement('button');
    b.type = 'button';
    b.className = 'logout-btn';
    b.setAttribute('aria-label', 'Keluar');
    b.title = 'Keluar';
    b.innerHTML = '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/></svg>';
    b.addEventListener('click', function () {
      var t = (document.cookie.split('; ').find(function (c) { return c.indexOf('tg_csrf=') === 0; }) || '').slice(8);
      fetch('/api/v1/auth/logout', { method: 'POST', credentials: 'include', headers: { 'X-CSRF-Token': t, 'Content-Type': 'application/json' }, body: '{}' })
        .then(function (r) { if (r.ok) location.reload(); });
    });
    el.replaceChildren(a, b);
  }).catch(function () { /* belum masuk: tautan "Masuk" dari HTML tetap tampil */ });
})();
