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

  // Pinned storytelling: scroll position picks the active loop stage
  var story = $('#how'), steps = $$('#steps li'), rings = $$('#rings .r'), lastStage = -1, ticking = false;
  function paintStage(n) {
    if (n === lastStage) return;
    lastStage = n;
    steps.forEach(function (li, i) { li.classList.toggle('on', i === n); });
    rings.forEach(function (r, i) { r.classList.toggle('on', i <= n); });
  }
  function updateStory() {
    ticking = false;
    if (!story || reduce) return;
    var r = story.getBoundingClientRect();
    paintStage(core.stageForProgress(core.sectionProgress(r.top, r.height, window.innerHeight), steps.length));
  }
  window.addEventListener('scroll', function () {
    if (!ticking) { ticking = true; requestAnimationFrame(updateStory); }
  }, { passive: true });
  window.addEventListener('resize', updateStory);
  if (reduce) rings.forEach(function (r) { r.classList.add('on'); }); else updateStory();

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
      io.unobserve(e.target);
    });
  }, { threshold: 0.15 }) : null;
  $$('.reveal').forEach(function (el) { io ? io.observe(el) : el.classList.add('in', 'on'); });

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
  var seq = 1000, evs = {}, selectedId = null;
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
  // Clickable event rows that open the detail panel
  function evRow(rec) {
    var list = $('#list-events'), li = document.createElement('li'), b = document.createElement('button');
    b.type = 'button'; b.className = 'rowbtn';
    b.innerHTML = '<span class="dot blue"></span><span></span><span class="t"></span>';
    b.children[2].textContent = stamp();
    b.addEventListener('click', function () { selectEvent(rec.id); });
    li.appendChild(b); list.insertBefore(li, list.firstChild);
    while (list.children.length > 20) { var old = list.lastChild; delete evs[old.dataset.id]; list.removeChild(old); }
    li.dataset.id = rec.id; rec.li = li; rec.btn = b;
    paintRec(rec);
  }
  function paintRec(rec) {
    rec.btn.children[0].className = 'dot ' + rec.cls;
    rec.btn.children[1].textContent = rec.id + ' · ' + rec.name + ' · ' + rec.state;
  }
  function renderDetail() {
    var rec = evs[selectedId], box = $('#detail');
    if (!rec) { box.hidden = true; return; }
    box.hidden = false;
    $('#detail-title').textContent = rec.id;
    $('#detail-meta').textContent = rec.name + ' · ' + rec.state;
    var ol = $('#detail-steps'); ol.innerHTML = '';
    rec.steps.slice().reverse().forEach(function (st) {
      var li = document.createElement('li');
      li.innerHTML = '<span class="dot ' + st.cls + '"></span><span></span><span class="t"></span>';
      li.children[1].textContent = st.text; li.children[2].textContent = st.t; ol.appendChild(li);
    });
  }
  function selectEvent(id) {
    selectedId = id;
    $$('#list-events li').forEach(function (li) { li.classList.toggle('selected', li.dataset.id === id); });
    renderDetail();
  }
  function step(rec, cls, text, state) {
    rec.steps.push({ cls: cls, text: text, t: stamp() });
    if (state) { rec.state = state; rec.cls = cls; paintRec(rec); }
    if (selectedId === rec.id) renderDetail();
  }
  function sendEvent(manual) {
    var id = 'evt_' + (++seq), name = names[Math.floor(Math.random() * names.length)];
    var tl = $('#timeline');
    var fail = core.eventOutcome(Math.random(), core.failRateFor($('#fail').value)) === 'dlq';
    var ms = core.stepMsFor($('#speed').value, reduce);
    var rec = { id: id, name: name, state: 'accepted', cls: 'blue', steps: [] };
    evs[id] = rec;
    state.acc++; set('#k-acc', state.acc);
    row(tl, 'blue', id + ' accepted · durable'); evRow(rec); step(rec, 'blue', 'Accepted · durable');
    setTimeout(function () {
      row(tl, 'blue', id + ' notified'); step(rec, 'blue', 'Notified', 'notified');
      setTimeout(function () {
        state.ack++; set('#k-ack', state.ack);
        row(tl, 'ok', id + ' acknowledged'); step(rec, 'ok', 'Acknowledged', 'acknowledged');
        setTimeout(function () {
          if (fail) {
            state.dlq++; set('#k-dlq', state.dlq);
            row(tl, 'warn', id + ' dead-lettered after retries');
            step(rec, 'warn', 'Dead-lettered after retries', 'dead-lettered');
            var d = $('#list-dlq'), e = d.querySelector('.empty'); if (e) d.removeChild(e);
            row(d, 'warn', id + ' · ' + name + ' · needs review', 20);
            if (manual) announce(id + ' was dead-lettered after retries');
          } else {
            state.ver++; set('#k-ver', state.ver);
            row(tl, 'ok', id + ' outcome verified');
            step(rec, 'ok', 'Outcome verified', 'verified');
            if (manual) announce(id + ' accepted, acknowledged and verified');
          }
        }, ms);
      }, ms);
    }, ms);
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
  var timer, demoVisible = false;
  function tick() { if (!document.hidden) sendEvent(false); }
  function start() {
    demoVisible = true;
    if (reduce) { if (!state.acc) sendEvent(false); return; }
    if (!timer) { timer = setInterval(tick, core.streamMsFor($('#speed').value)); if (!state.acc) sendEvent(false); }
  }
  function stop() { demoVisible = false; clearInterval(timer); timer = null; }
  $('#speed').addEventListener('change', function () { if (demoVisible && timer) { stop(); start(); } });
  if ('IntersectionObserver' in window) {
    new IntersectionObserver(function (es) { es[0].isIntersecting ? start() : stop(); }).observe($('#demo'));
  }

  // Command palette: combobox + listbox, focus trap, inert background
  var pal = $('#palette'), inp = $('#palette-input'), list = $('#palette-list');
  var backdrop = $$('header.nav, main, footer, .skip');
  var cmds = [
    ['Overview', function () { go('#overview'); }], ['Reliability', function () { go('#guarantees'); }], ['How it works', function () { go('#how'); }],
    ['Console demo', function () { go('#demo'); }], ['Specs', function () { go('#specs'); }], ['FAQ', function () { go('#faq'); }],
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
