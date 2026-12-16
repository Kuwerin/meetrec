const assert = require('node:assert/strict');
const test = require('node:test');

const { createLog } = require('./log');

test('stage duration closes on the next stage and on finish', () => {
  const log = createLog();
  const t0 = new Date(2026, 11, 16, 12, 0, 0);
  const t1 = new Date(2026, 11, 16, 12, 0, 5);
  const t2 = new Date(2026, 11, 16, 12, 0, 12);
  log.push('stage=extract dir=/tmp/rec', t0);
  log.push('wav готов', new Date(2026, 11, 16, 12, 0, 2));
  log.push('stage=transcribe dir=/tmp/rec', t1);
  log.finish(t2);

  assert.equal(log.lines[0].time, '12:00:00');
  assert.equal(log.lines[0].duration, '5с');
  assert.match(log.lines[0].text, /\(5с\)/);
  assert.equal(log.lines[1].time, '12:00:02');
  assert.equal(log.lines[1].duration, undefined);
  assert.equal(log.lines[2].time, '12:00:05');
  assert.equal(log.lines[2].duration, '7с');
  assert.equal(log.recordingDir(), '/tmp/rec');
});
