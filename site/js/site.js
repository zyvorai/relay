(function () {
  'use strict';
  var core = window.RevatiCore;
  var doc = document.documentElement;
  var media = window.matchMedia('(prefers-color-scheme: dark)');
  var btn = document.getElementById('theme-btn');

  function current() { return core.effectiveTheme(doc.dataset.theme, media.matches); }
  function sync() {
    var dark = current() === 'dark';
    btn.setAttribute('aria-pressed', String(dark));
    btn.title = dark ? 'Switch to light' : 'Switch to dark';
  }
  btn.hidden = false;
  btn.addEventListener('click', function () {
    var next = core.nextTheme(current());
    doc.dataset.theme = next;
    try { localStorage.setItem('theme', next); } catch (e) { /* private mode */ }
    sync();
  });
  if (media.addEventListener) media.addEventListener('change', sync);
  sync();

  var items = Array.prototype.slice.call(document.querySelectorAll('.reveal'));
  if (!('IntersectionObserver' in window)) return;
  var io = new IntersectionObserver(function (entries) {
    entries.forEach(function (e) {
      if (!e.isIntersecting) return;
      e.target.classList.remove('wait');
      io.unobserve(e.target);
    });
  }, { rootMargin: '0px 0px -8% 0px' });
  items.forEach(function (el) {
    if (el.getBoundingClientRect().top > window.innerHeight) { el.classList.add('wait'); io.observe(el); }
  });
})();
