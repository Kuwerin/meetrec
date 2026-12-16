const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

const settings = require('./settings');

test('recordings dir follows data_dir and save keeps it', () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'meetrec-recordings-'));
  assert.equal(settings.recordingsDir(dir), path.join(dir, 'recordings'));

  const custom = path.join(dir, 'custom-data');
  fs.writeFileSync(path.join(dir, 'config.yaml'), `data_dir: ${custom}\ndeepseek:\n  model: deepseek-chat\n  base_url: https://api.deepseek.com\n`);
  assert.equal(settings.recordingsDir(dir), path.join(custom, 'recordings'));

  settings.save(dir, { apiKey: '', hfToken: '', model: 'other-model', baseURL: 'https://example.test' });
  assert.match(fs.readFileSync(path.join(dir, 'config.yaml'), 'utf8'), new RegExp(`data_dir: ${custom}`));
  assert.equal(settings.recordingsDir(dir), path.join(custom, 'recordings'));

  const created = settings.ensureRecordingsDir(dir);
  assert.equal(created, path.join(custom, 'recordings'));
  assert.equal(fs.statSync(created).isDirectory(), true);
  assert.equal(fs.existsSync(path.join(dir, 'recordings')), false);
});

test('save keeps secrets out of the view and preserves an empty update', () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'meetrec-settings-'));
  const emptyEnv = { DEEPSEEK_API_KEY: '', HF_TOKEN: '' };
  const before = settings.view(dir, emptyEnv);
  assert.equal(before.model, 'deepseek-chat');
  assert.equal(before.baseURL, 'https://api.deepseek.com');
  assert.equal(before.apiKey, 'не задан');
  assert.equal(before.hf, 'не задан');

  const secret = 'sk-test-secret-value';
  const hf = 'hf-test-token-value';
  const saved = settings.save(dir, { apiKey: secret, hfToken: hf, model: '', baseURL: '' });
  assert.equal(saved.apiKey, 'задан');
  assert.equal(saved.hf, 'задан');
  assert.equal(saved.model, 'deepseek-chat');
  assert.equal(saved.baseURL, 'https://api.deepseek.com');
  assert.equal(JSON.stringify(saved).includes(secret), false);
  assert.equal(JSON.stringify(saved).includes(hf), false);

  const envPath = path.join(dir, '.env');
  assert.equal(fs.statSync(envPath).mode & 0o777, 0o600);
  const envText = fs.readFileSync(envPath, 'utf8');
  assert.match(envText, new RegExp(`DEEPSEEK_API_KEY=${secret}`));
  assert.match(envText, new RegExp(`HF_TOKEN=${hf}`));

  fs.writeFileSync(path.join(dir, 'config.yaml'), `data_dir: ${path.join(dir, 'data')}\n` + fs.readFileSync(path.join(dir, 'config.yaml'), 'utf8'));
  const again = settings.save(dir, { apiKey: '   ', hfToken: '', model: 'other-model', baseURL: 'https://example.test/' });
  const kept = fs.readFileSync(envPath, 'utf8');
  assert.match(kept, new RegExp(secret));
  assert.match(kept, new RegExp(hf));
  assert.equal(again.model, 'other-model');
  assert.equal(again.baseURL, 'https://example.test');
  assert.match(fs.readFileSync(path.join(dir, 'config.yaml'), 'utf8'), new RegExp(`data_dir: ${path.join(dir, 'data')}`));
  assert.equal(JSON.stringify(again).includes(secret), false);

  const nextSecret = 'sk-replaced-secret';
  const nextHf = 'hf-replaced-token';
  settings.save(dir, { apiKey: nextSecret, hfToken: nextHf, model: 'other-model', baseURL: 'https://example.test' });
  const replaced = fs.readFileSync(envPath, 'utf8');
  assert.match(replaced, new RegExp(`DEEPSEEK_API_KEY=${nextSecret}`));
  assert.match(replaced, new RegExp(`HF_TOKEN=${nextHf}`));
  assert.equal(replaced.includes(secret), false);
  assert.equal(replaced.includes(hf), false);
  const childEnv = settings.withStoredSecrets({
    DEEPSEEK_API_KEY: secret,
    HF_TOKEN: hf,
    PATH: '/usr/bin',
  }, dir);
  assert.equal(childEnv.DEEPSEEK_API_KEY, nextSecret);
  assert.equal(childEnv.HF_TOKEN, nextHf);
});
