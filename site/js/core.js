/* Pure, DOM-free logic shared by the page and the tests. */
(function (root) {
  'use strict';

  /** Theme shown now: an explicit saved choice wins over the system setting. */
  function effectiveTheme(saved, systemDark) {
    if (saved === 'light' || saved === 'dark') return saved;
    return systemDark ? 'dark' : 'light';
  }

  /** What the toggle switches to. */
  function nextTheme(current) { return current === 'dark' ? 'light' : 'dark'; }

  var api = { effectiveTheme: effectiveTheme, nextTheme: nextTheme };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else root.RevatiCore = api;
})(typeof window !== 'undefined' ? window : this);
