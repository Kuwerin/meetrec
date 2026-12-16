const assert = require('node:assert/strict');
const test = require('node:test');

const { SKIP_NOTE, createRunner } = require('./run');

test('process args follow the summary key and a live run blocks the next start', () => {
  const withKey = createRunner();
  const first = withKey.request('/tmp/a.mp4', true);
  assert.deepEqual(first.args, ['process', '/tmp/a.mp4']);
  assert.equal(first.note, '');
  assert.equal(withKey.request('/tmp/b.mp4', true).started, false);
  withKey.stop();

  const withoutKey = createRunner();
  const second = withoutKey.request('/tmp/a.mp4', false);
  assert.deepEqual(second.args, ['process', '/tmp/a.mp4', '--no-summary']);
  assert.equal(second.note, SKIP_NOTE);
  assert.match(second.note, /summary пропущен/);
});
