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

  function clamp01(v) { return Math.min(1, Math.max(0, v)); }

  /**
   * Progress (0..1) through a tall pinned section: `top` is its bounding-rect
   * top, `height` its height, `vh` the viewport height.
   */
  function sectionProgress(top, height, vh) {
    var range = height - vh;
    if (!(range > 0)) return 0;
    return clamp01(-top / range);
  }

  /** Map progress (0..1) onto one of n stages (0..n-1). */
  function stageForProgress(p, n) {
    if (!n) return 0;
    return Math.min(n - 1, Math.floor(clamp01(p) * n));
  }

  /** Failure probability for the demo's failure-injection control. */
  function failRateFor(level) {
    var rates = { off: 0, low: 0.12, high: 0.5 };
    return Object.prototype.hasOwnProperty.call(rates, level) ? rates[level] : rates.low;
  }

  /** Per-stage delay in ms for the demo's speed control. */
  function stepMsFor(speed, reduced) {
    if (reduced) return 0;
    return speed === 'fast' ? 220 : 650;
  }

  /** Interval between auto-generated events. */
  function streamMsFor(speed) { return speed === 'fast' ? 1600 : 3200; }

  var api = {
    sectionProgress: sectionProgress,
    stageForProgress: stageForProgress,
    failRateFor: failRateFor,
    stepMsFor: stepMsFor,
    streamMsFor: streamMsFor,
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
