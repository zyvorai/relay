import test from 'node:test';import assert from 'node:assert/strict';import {stateTone,progressForState,humanState,ago} from '../src/utils/reliability.mjs';
test('verified is green and completes the control loop',()=>{assert.equal(stateTone('verified'),'green');assert.equal(progressForState('verified'),5)});
test('awaiting acknowledgement is attention state',()=>{assert.equal(stateTone('awaiting_ack'),'amber');assert.equal(progressForState('awaiting_ack'),2)});
test('human state is readable',()=>assert.equal(humanState('action_pending'),'Action Pending'));
test('relative age is deterministic',()=>assert.equal(ago('2026-08-24T10:00:00Z',Date.parse('2026-08-24T10:02:00Z')),'2m ago'));
