/* Pure, DOM-free logic shared by the page and the tests. */
(function (root) {
  'use strict';

  /** Case-insensitive substring filter over [label, fn] commands. */
  function filterCommands(cmds, query) {
    var q = String(query || '').trim().toLowerCase();
    return cmds.filter(function (c) { return c[0].toLowerCase().indexOf(q) > -1; });
  }

  /** Move a list selection by dir (+1/-1) with wrap-around; safe for empty lists. */
  function moveSelection(sel, len, dir) {
    if (!len) return 0;
    return (((sel + dir) % len) + len) % len;
  }

  /** Clamp a selection into [0, len-1]; 0 for empty lists. */
  function clampSelection(sel, len) {
    if (!len) return 0;
    return Math.min(Math.max(0, sel), len - 1);
  }

  /** Ease-out cubic used by the count-up animation. */
  function easeOutCubic(p) {
    var c = Math.min(1, Math.max(0, p));
    return 1 - Math.pow(1 - c, 3);
  }

  /** Decide a simulated event's fate from a random roll in [0,1). */
  function eventOutcome(roll, failRate) {
    return roll < (failRate == null ? 0.12 : failRate) ? 'dlq' : 'verified';
  }

  /** Format a count-up value with a fixed number of decimals. */
  function formatCount(target, progress, decimals) {
    return (target * easeOutCubic(progress)).toFixed(decimals || 0);
  }

  var api = {
    filterCommands: filterCommands,
    moveSelection: moveSelection,
    clampSelection: clampSelection,
    easeOutCubic: easeOutCubic,
    eventOutcome: eventOutcome,
    formatCount: formatCount
  };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else root.RelayCore = api;
})(typeof window !== 'undefined' ? window : this);
