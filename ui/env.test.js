const assert = require('node:assert/strict');
const test = require('node:test');

const { extendPath } = require('./env');

test('extendPath appends a directory that exists and skips duplicates', () => {
  const exists = (dir) => dir === '/opt/homebrew/bin';
  const got = extendPath('/usr/bin:/bin', ['/opt/homebrew/bin', '/opt/homebrew/bin', '/missing'], exists);
  assert.equal(got, '/usr/bin:/bin:/opt/homebrew/bin');
});

test('extendPath leaves a directory already on PATH', () => {
  const got = extendPath('/opt/homebrew/bin:/usr/bin', ['/opt/homebrew/bin'], () => true);
  assert.equal(got, '/opt/homebrew/bin:/usr/bin');
});
