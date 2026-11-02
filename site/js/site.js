(function () {
  'use strict';
  var $ = function (s, r) { return (r || document).querySelector(s); };
  var $$ = function (s, r) { return Array.prototype.slice.call((r || document).querySelectorAll(s)); };
  var core = window.RelayCore;
  var reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var isMac = /Mac|iPhone|iPad|iPod/.test(navigator.platform || navigator.userAgent || '');

  // Nav shrink on scroll + hero parallax
  var nav = $('#nav'), dev = $('[data-parallax]');
  function onScroll() {
    var y = window.scrollY;
    nav.classList.toggle('scrolled', y > 8);
    if (dev && !reduce && y < 900) dev.style.transform = 'translateY(' + (y * -0.06) + 'px)';
  }
  window.addEventListener('scroll', onScroll, { passive: true }); onScroll();

  // Reveals, count-ups, rings
  function countUp(el) {
    var to = parseFloat(el.dataset.count), dec = +el.dataset.dec || 0;
    if (reduce) { el.textContent = to.toFixed(dec); return; }
    var t0 = performance.now();
    (function step(t) {
      var p = Math.min(1, (t - t0) / 1600);
      el.textContent = core.formatCount(to, p, dec);
      if (p < 1) requestAnimationFrame(step);
    })(t0);
  }
  var io = 'IntersectionObserver' in window ? new IntersectionObserver(function (es) {
    es.forEach(function (e) {
      if (!e.isIntersecting) return;
      e.target.classList.add('in');
      $$('[data-count]', e.target).forEach(countUp);
      if (e.target.matches('.rings')) e.target.classList.add('on');
      io.unobserve(e.target);
    });
  }, { threshold: 0.15 }) : null;
  $$('.reveal,.rings').forEach(function (el) { io ? io.observe(el) : el.classList.add('in', 'on'); });

  // Theme toggle (aria-pressed mirrors dark mode)
  var themeBtn = $('#theme-btn');
  function isDark() {
    var t = document.documentElement.dataset.theme;
    return t ? t === 'dark' : window.matchMedia('(prefers-color-scheme: dark)').matches;
  }
  function syncTheme() { themeBtn.setAttribute('aria-pressed', String(isDark())); }
  themeBtn.addEventListener('click', function () {
    document.documentElement.dataset.theme = isDark() ? 'light' : 'dark';
    try { localStorage.setItem('theme', document.documentElement.dataset.theme); } catch (e) {}
    syncTheme();
  });
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', syncTheme);
  syncTheme();

  // Platform-correct shortcut hint
  $('#kbd').textContent = isMac ? '⌘K' : 'Ctrl K';

  // Demo console (all fake, in-browser)
  var state = { acc: 0, ack: 0, ver: 0, dlq: 0 };
  var names = ['irrigation.valve.close', 'soil.alert.moisture', 'pump.restart', 'gateway.heartbeat', 'order.dispatch', 'sensor.battery.low'];
  var seq = 1000;
  function set(id, v) { $(id).textContent = v; }
  function stamp() { return new Date().toLocaleTimeString([], { hour12: false }); }
  function announce(msg) { var s = $('#demo-status'); s.textContent = ''; setTimeout(function () { s.textContent = msg; }, 50); }
  function row(parent, cls, text, max) {
    var li = document.createElement('li');
    li.innerHTML = '<span class="dot ' + cls + '"></span><span></span><span class="t">' + stamp() + '</span>';
    li.children[1].textContent = text;
    parent.insertBefore(li, parent.firstChild);
    while (parent.children.length > (max || 8)) parent.removeChild(parent.lastChild);
    return li;
  }
  function sendEvent(manual) {
    var id = 'evt_' + (++seq), name = names[Math.floor(Math.random() * names.length)];
    var tl = $('#timeline'), ev = $('#list-events');
    var fail = core.eventOutcome(Math.random()) === 'dlq', step = reduce ? 0 : 650;
    state.acc++; set('#k-acc', state.acc);
    row(tl, 'blue', id + ' accepted · durable');
    var li = row(ev, 'blue', id + ' · ' + name + ' · accepted', 20);
    setTimeout(function () {
      row(tl, 'blue', id + ' notified');
      setTimeout(function () {
        state.ack++; set('#k-ack', state.ack);
        row(tl, 'ok', id + ' acknowledged');
        setTimeout(function () {
          if (fail) {
            state.dlq++; set('#k-dlq', state.dlq);
            row(tl, 'warn', id + ' dead-lettered after retries');
            li.querySelector('.dot').className = 'dot warn';
            var d = $('#list-dlq'), e = d.querySelector('.empty'); if (e) d.removeChild(e);
            row(d, 'warn', id + ' · ' + name + ' · needs review', 20);
            if (manual) announce(id + ' was dead-lettered after retries');
          } else {
            state.ver++; set('#k-ver', state.ver);
            row(tl, 'ok', id + ' outcome verified');
            li.querySelector('.dot').className = 'dot ok';
            if (manual) announce(id + ' accepted, acknowledged and verified');
          }
        }, step);
      }, step);
    }, step);
  }
  $('#send').addEventListener('click', function () { sendEvent(true); });

  // Tabs: WAI-ARIA pattern with roving tabindex and arrow/Home/End keys
  var tabs = $$('[role=tab]');
  function selectTab(b, focus) {
    tabs.forEach(function (x) {
      var on = x === b;
      x.setAttribute('aria-selected', String(on));
      x.tabIndex = on ? 0 : -1;
      $('#' + x.getAttribute('aria-controls')).hidden = !on;
    });
    if (focus) b.focus();
  }
  tabs.forEach(function (b, i) {
    b.addEventListener('click', function () { selectTab(b, false); });
    b.addEventListener('keydown', function (e) {
      var n = tabs.length, t = null;
      if (e.key === 'ArrowRight') t = tabs[(i + 1) % n];
      else if (e.key === 'ArrowLeft') t = tabs[(i - 1 + n) % n];
      else if (e.key === 'Home') t = tabs[0];
      else if (e.key === 'End') t = tabs[n - 1];
      if (t) { e.preventDefault(); selectTab(t, true); }
    });
  });

  // Auto-stream only while visible on screen and the tab is in the foreground
  var timer;
  function tick() { if (!document.hidden) sendEvent(false); }
  function start() {
    if (reduce) { if (!state.acc) sendEvent(false); return; }
    if (!timer) { timer = setInterval(tick, 3200); if (!state.acc) sendEvent(false); }
  }
  function stop() { clearInterval(timer); timer = null; }
  if ('IntersectionObserver' in window) {
    new IntersectionObserver(function (es) { es[0].isIntersecting ? start() : stop(); }).observe($('#demo'));
  }

  // Command palette: combobox + listbox, focus trap, inert background
  var pal = $('#palette'), inp = $('#palette-input'), list = $('#palette-list');
  var backdrop = $$('header.nav, main, footer, .skip');
  var cmds = [
    ['Overview', function () { go('#overview'); }], ['Reliability', function () { go('#guarantees'); }],
    ['Console demo', function () { go('#demo'); }], ['Specs', function () { go('#specs'); }],
    ['Send demo event', function () { go('#demo'); sendEvent(true); }],
    ['Toggle theme', function () { themeBtn.click(); }],
    ['GitHub', function () { window.open('https://github.com/zyvorai', '_blank', 'noopener'); }]
  ];
  function go(h) { var t = $(h); if (t) t.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth' }); }
  var sel = 0, shown = [], prev;
  function render() {
    shown = core.filterCommands(cmds, inp.value);
    sel = core.clampSelection(sel, shown.length);
    list.innerHTML = '';
    shown.forEach(function (c, i) {
      var li = document.createElement('li'), b = document.createElement('button');
      li.setAttribute('role', 'presentation');
      b.type = 'button'; b.id = 'opt-' + i; b.tabIndex = -1;
      b.setAttribute('role', 'option');
      b.setAttribute('aria-selected', String(i === sel));
      b.textContent = c[0];
      b.addEventListener('click', function () { run(i); });
      li.appendChild(b); list.appendChild(li);
    });
    if (!shown.length) {
      var e = document.createElement('li'); e.className = 'empty-opt'; e.setAttribute('role', 'presentation');
      e.textContent = 'No matches'; list.appendChild(e);
    }
    inp.setAttribute('aria-activedescendant', shown.length ? 'opt-' + sel : '');
  }
  function run(i) { var c = shown[i]; if (!c) return; close(); c[1](); }
  function setInert(on) { backdrop.forEach(function (el) { if (on) el.setAttribute('inert', ''); else el.removeAttribute('inert'); }); }
  function open() { prev = document.activeElement; setInert(true); pal.hidden = false; inp.value = ''; sel = 0; render(); inp.focus(); }
  function close() { pal.hidden = true; setInert(false); if (prev && prev.focus) prev.focus(); }
  $('#palette-btn').addEventListener('click', open);
  pal.addEventListener('click', function (e) { if (e.target === pal) close(); });
  inp.addEventListener('input', function () { sel = 0; render(); });
  inp.addEventListener('keydown', function (e) {
    if (e.key === 'ArrowDown') { sel = core.moveSelection(sel, shown.length, 1); render(); e.preventDefault(); }
    else if (e.key === 'ArrowUp') { sel = core.moveSelection(sel, shown.length, -1); render(); e.preventDefault(); }
    else if (e.key === 'Enter') { e.preventDefault(); run(sel); }
    else if (e.key === 'Tab') { e.preventDefault(); } // focus trap: the input is the only stop
  });
  document.addEventListener('keydown', function (e) {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); pal.hidden ? open() : close(); }
    else if (e.key === 'Escape' && !pal.hidden) close();
  });
})();
