const fs = require('fs');
const os = require('os');
const path = require('path');

const DEFAULT_MODEL = 'deepseek-chat';
const DEFAULT_BASE_URL = 'https://api.deepseek.com';

function dataDir(explicit) {
  if (explicit) return explicit;
  return path.join(os.homedir(), '.meetrec');
}

function recordingsDir(dir) {
  const root = dataDir(dir);
  const configured = (readConfig(root).dataDir || '').trim();
  return path.join(configured || root, 'recordings');
}

function ensureRecordingsDir(dir) {
  const target = recordingsDir(dir);
  fs.mkdirSync(target, { recursive: true });
  return target;
}

function readEnv(dir) {
  const file = path.join(dir, '.env');
  const out = {};
  if (!fs.existsSync(file)) return out;
  const text = fs.readFileSync(file, 'utf8');
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.trim();
    if (!line || line.startsWith('#') || !line.includes('=')) continue;
    let body = line;
    if (body.startsWith('export ')) body = body.slice('export '.length);
    const cut = body.indexOf('=');
    const key = body.slice(0, cut).trim();
    let value = body.slice(cut + 1).trim();
    if (value.length >= 2) {
      const q = value[0];
      if ((q === '"' || q === "'") && value[value.length - 1] === q) {
        value = value.slice(1, -1);
      }
    }
    if (key) out[key] = value;
  }
  return out;
}

function writeEnv(dir, env) {
  fs.mkdirSync(dir, { recursive: true });
  const keys = Object.keys(env);
  const preferred = ['HF_TOKEN', 'DEEPSEEK_API_KEY'];
  keys.sort((a, b) => {
    const ia = preferred.indexOf(a);
    const ib = preferred.indexOf(b);
    if (ia !== -1 || ib !== -1) return (ia === -1 ? 99 : ia) - (ib === -1 ? 99 : ib);
    return a.localeCompare(b);
  });
  const body = keys.map((key) => `${key}=${env[key]}`).join('\n') + (keys.length ? '\n' : '');
  const file = path.join(dir, '.env');
  fs.writeFileSync(file, body, { mode: 0o600 });
  fs.chmodSync(file, 0o600);
}

function readConfig(dir) {
  const file = path.join(dir, 'config.yaml');
  const found = { dataDir: '', model: '', baseURL: '' };
  if (!fs.existsSync(file)) return found;
  const text = fs.readFileSync(file, 'utf8');
  const data = text.match(/^data_dir:\s*(.+)$/m);
  const model = text.match(/^\s*model:\s*(.+)$/m);
  const base = text.match(/^\s*base_url:\s*(.+)$/m);
  if (data) found.dataDir = unquote(data[1]);
  if (model) found.model = unquote(model[1]);
  if (base) found.baseURL = unquote(base[1]).replace(/\/+$/, '');
  return found;
}

function unquote(value) {
  const text = String(value).trim();
  if (text.length >= 2) {
    const q = text[0];
    if ((q === '"' || q === "'") && text[text.length - 1] === q) {
      return text.slice(1, -1);
    }
  }
  return text;
}

function yamlScalar(value) {
  if (/^[A-Za-z0-9_.:\/-]+$/.test(value)) return value;
  return JSON.stringify(value);
}

function writeConfig(dir, input) {
  const current = readConfig(dir);
  const model = (input.model || '').trim() || DEFAULT_MODEL;
  const baseURL = ((input.baseURL || '').trim() || DEFAULT_BASE_URL).replace(/\/+$/, '');
  const lines = [];
  if (current.dataDir) lines.push(`data_dir: ${yamlScalar(current.dataDir)}`);
  lines.push('deepseek:');
  lines.push(`  model: ${yamlScalar(model)}`);
  lines.push(`  base_url: ${yamlScalar(baseURL)}`);
  lines.push('');
  fs.mkdirSync(dir, { recursive: true });
  fs.writeFileSync(path.join(dir, 'config.yaml'), lines.join('\n'), { mode: 0o644 });
}

function save(dir, input) {
  const root = dataDir(dir);
  fs.mkdirSync(root, { recursive: true });
  const env = readEnv(root);
  const hf = (input.hfToken || '').trim();
  const apiKey = (input.apiKey || '').trim();
  let changed = false;
  if (hf) {
    env.HF_TOKEN = hf;
    changed = true;
  }
  if (apiKey) {
    env.DEEPSEEK_API_KEY = apiKey;
    changed = true;
  }
  if (changed || fs.existsSync(path.join(root, '.env'))) writeEnv(root, env);
  writeConfig(root, input || {});
  return view(root);
}

function summaryKey(dir, procEnv = process.env) {
  const fromFile = (readEnv(dataDir(dir)).DEEPSEEK_API_KEY || '').trim();
  if (fromFile) return fromFile;
  return ((procEnv && procEnv.DEEPSEEK_API_KEY) || '').trim();
}

function withStoredSecrets(env, dir) {
  const next = { ...env };
  const stored = readEnv(dataDir(dir));
  const hf = (stored.HF_TOKEN || '').trim();
  const apiKey = (stored.DEEPSEEK_API_KEY || '').trim();
  if (hf) next.HF_TOKEN = hf;
  if (apiKey) next.DEEPSEEK_API_KEY = apiKey;
  return next;
}

function view(dir, procEnv = process.env) {
  const root = dataDir(dir);
  const env = readEnv(root);
  const cfg = readConfig(root);
  const hf = (env.HF_TOKEN || '').trim() || ((procEnv && procEnv.HF_TOKEN) || '').trim();
  const apiKey = (env.DEEPSEEK_API_KEY || '').trim() || ((procEnv && procEnv.DEEPSEEK_API_KEY) || '').trim();
  return {
    hf: hf ? 'задан' : 'не задан',
    apiKey: apiKey ? 'задан' : 'не задан',
    model: cfg.model || DEFAULT_MODEL,
    baseURL: cfg.baseURL || DEFAULT_BASE_URL,
  };
}

module.exports = {
  DEFAULT_BASE_URL,
  DEFAULT_MODEL,
  dataDir,
  ensureRecordingsDir,
  recordingsDir,
  readConfig,
  save,
  summaryKey,
  view,
  withStoredSecrets,
};
