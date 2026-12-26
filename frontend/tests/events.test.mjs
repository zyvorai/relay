import test from 'node:test';
import assert from 'node:assert/strict';
import {
  filterBySeverity, sortEvents, csvCell, eventsToCsv, eventsToJson, exportFilename,
  moveIndex, toggleId, selectionState, toggleAll, pruneSelection, filterDlq,
  countByState, isVerifiableAction, filterTenants, effectiveActionState,
} from '../src/utils/events.mjs';

const ev = (id, severity, at) => ({ id, severity, accepted_at: at, type: 't', source: 's', state: 'accepted' });
const list = [
  ev('a', 'info', '2026-11-02T10:00:00Z'),
  ev('b', 'critical', '2026-11-02T09:00:00Z'),
  ev('c', 'high', '2026-11-02T11:00:00Z'),
  ev('d', 'critical', '2026-11-02T12:00:00Z'),
];

test('filterBySeverity narrows and treats all/empty as no filter', () => {
  assert.deepEqual(filterBySeverity(list, 'critical').map((e) => e.id), ['b', 'd']);
  assert.equal(filterBySeverity(list, 'all').length, 4);
  assert.equal(filterBySeverity(list).length, 4);
  assert.equal(filterBySeverity(list, 'info').length, 1);
});

test('sortEvents orders by time and severity without mutating', () => {
  const before = list.map((e) => e.id).join();
  assert.deepEqual(sortEvents(list, 'newest').map((e) => e.id), ['d', 'c', 'a', 'b']);
  assert.deepEqual(sortEvents(list, 'oldest').map((e) => e.id), ['b', 'a', 'c', 'd']);
  assert.deepEqual(sortEvents(list, 'severity').map((e) => e.id), ['d', 'b', 'c', 'a']);
  assert.equal(list.map((e) => e.id).join(), before);
});

test('sortEvents is stable, tolerates unknown severities and missing times', () => {
  const x = [ev('1', 'weird', ''), ev('2', 'weird', ''), ev('3', 'info', '')];
  assert.deepEqual(sortEvents(x, 'severity').map((e) => e.id), ['3', '1', '2']);
  assert.deepEqual(sortEvents(x, 'newest').map((e) => e.id), ['1', '2', '3']);
  assert.deepEqual(sortEvents(undefined), []);
});

test('csvCell quotes, escapes and neutralises formulas', () => {
  assert.equal(csvCell('plain'), 'plain');
  assert.equal(csvCell('a,b'), '"a,b"');
  assert.equal(csvCell('say "hi"'), '"say ""hi"""');
  assert.equal(csvCell('line\nbreak'), '"line\nbreak"');
  assert.equal(csvCell(null), '');
  assert.equal(csvCell(0), '0');
  assert.equal(csvCell('=SUM(A1)'), "'=SUM(A1)");
  assert.equal(csvCell('+1'), "'+1");
  assert.equal(csvCell('@cmd'), "'@cmd");
});

test('eventsToCsv has a header, one row per event and a trailing newline', () => {
  const csv = eventsToCsv([{ id: 'e1', type: 'x,y', source: 's', severity: 'high', state: 'accepted' }]);
  const lines = csv.trimEnd().split('\n');
  assert.equal(lines[0], 'id,type,source,severity,state,occurred_at,accepted_at,correlation_id,idempotency_key');
  assert.equal(lines[1], 'e1,"x,y",s,high,accepted,,,,');
  assert.ok(csv.endsWith('\n'));
  assert.equal(eventsToCsv([]).trimEnd().split('\n').length, 1);
});

test('eventsToJson round-trips', () => {
  assert.deepEqual(JSON.parse(eventsToJson(list)), list);
});

test('exportFilename is UTC and zero padded', () => {
  assert.equal(exportFilename('revati-events', 'csv', new Date(Date.UTC(2026, 10, 2, 4, 5, 6))), 'revati-events-20261102-040506.csv');
});

test('moveIndex clamps and handles empty lists', () => {
  assert.equal(moveIndex(-1, 5, 1), 0);
  assert.equal(moveIndex(-1, 5, -1), 4);
  assert.equal(moveIndex(2, 5, 1), 3);
  assert.equal(moveIndex(4, 5, 1), 4);
  assert.equal(moveIndex(0, 5, -1), 0);
  assert.equal(moveIndex(0, 0, 1), -1);
});

test('selection helpers toggle, summarise and prune', () => {
  assert.deepEqual(toggleId(['a'], 'b'), ['a', 'b']);
  assert.deepEqual(toggleId(['a', 'b'], 'a'), ['b']);
  assert.equal(selectionState([], ['a', 'b']), 'none');
  assert.equal(selectionState(['a'], ['a', 'b']), 'some');
  assert.equal(selectionState(['a', 'b'], ['a', 'b']), 'all');
  assert.equal(selectionState(['a'], []), 'none');
  assert.deepEqual(toggleAll([], ['a', 'b']), ['a', 'b']);
  assert.deepEqual(toggleAll(['a'], ['a', 'b']), ['a', 'b']);
  assert.deepEqual(toggleAll(['a', 'b'], ['a', 'b']), []);
  assert.deepEqual(pruneSelection(['a', 'z'], ['a', 'b']), ['a']);
});

test('filterDlq searches the useful fields case-insensitively', () => {
  const jobs = [
    { id: 'j1', kind: 'execute_action', last_error: 'Timeout talking to gateway' },
    { id: 'j2', kind: 'publish_event', error: 'bad request', event_id: 'evt_9' },
  ];
  assert.deepEqual(filterDlq(jobs, 'TIMEOUT').map((j) => j.id), ['j1']);
  assert.deepEqual(filterDlq(jobs, 'evt_9').map((j) => j.id), ['j2']);
  assert.equal(filterDlq(jobs, '  ').length, 2);
  assert.equal(filterDlq(jobs, 'nope').length, 0);
  assert.deepEqual(filterDlq(undefined, 'x'), []);
});

test('countByState and isVerifiableAction', () => {
  assert.deepEqual(countByState([{ state: 'executed' }, { state: 'executed' }, {}]), { executed: 2, unknown: 1 });
  assert.equal(isVerifiableAction({ state: 'executed' }), true);
  assert.equal(isVerifiableAction({ state: 'verified' }), false);
  assert.equal(isVerifiableAction({ state: 'failed' }), false);
  assert.equal(isVerifiableAction(null), false);
});

test('filterTenants matches id, name and description', () => {
  const ts = [
    { id: 'plant-a', name: 'Plant A', description: 'Primary site' },
    { id: 'cold-3', name: 'Cold store', description: 'Chilled goods' },
  ];
  assert.deepEqual(filterTenants(ts, 'PLANT').map((t) => t.id), ['plant-a']);
  assert.deepEqual(filterTenants(ts, 'chilled').map((t) => t.id), ['cold-3']);
  assert.equal(filterTenants(ts, '').length, 2);
  assert.equal(filterTenants(ts, 'zzz').length, 0);
  assert.deepEqual(filterTenants(undefined, 'a'), []);
});

test('effectiveActionState surfaces verification recorded on the event', () => {
  assert.equal(effectiveActionState({ state: 'executed' }, 'verified'), 'verified');
  assert.equal(effectiveActionState({ state: 'pending' }, 'verified'), 'verified');
  assert.equal(effectiveActionState({ state: 'failed' }, 'verified'), 'failed');
  assert.equal(effectiveActionState({ state: 'executed' }, 'acknowledged'), 'executed');
  assert.equal(effectiveActionState({ state: 'executed' }, undefined), 'executed');
  assert.equal(effectiveActionState({}, 'accepted'), 'unknown');
  assert.equal(effectiveActionState(null, 'verified'), 'unknown');
});

test('rollback: forward actions show the rollback state of their event, rollbacks keep their own', async () => {
  const { effectiveActionState, isVerifiableAction, actionKindLabel } = await import('../src/utils/events.mjs');
  const forward = { id: 'act_f', state: 'executed' };
  const rollback = { id: 'act_c', state: 'pending', kind: 'compensation', compensates_action_id: 'act_f' };
  assert.equal(effectiveActionState(forward, 'compensating'), 'rolling_back');
  assert.equal(effectiveActionState(forward, 'compensated'), 'rolled_back');
  assert.equal(effectiveActionState(rollback, 'compensating'), 'pending');
  assert.equal(effectiveActionState({ ...rollback, state: 'executed' }, 'compensated'), 'executed');
  assert.equal(effectiveActionState(forward, 'verified'), 'verified'); // unchanged
  assert.equal(isVerifiableAction(forward), true);
  assert.equal(isVerifiableAction(rollback), false);
  assert.equal(isVerifiableAction({ state: 'rolled_back' }), false);
  assert.equal(actionKindLabel(rollback), 'Rollback');
  assert.equal(actionKindLabel(forward), '');
});
