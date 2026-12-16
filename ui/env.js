const { execFileSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

function pathHelperDirs() {
  if (process.platform !== 'darwin') return [];
  try {
    const out = execFileSync('/usr/libexec/path_helper', ['-s'], { encoding: 'utf8' });
    const match = out.match(/PATH="([^"]*)"/);
    if (!match) return [];
    return match[1].split(':').filter(Boolean);
  } catch {
    return [];
  }
}

function candidateDirs() {
  const home = os.homedir();
  return [
    '/opt/homebrew/bin',
    '/usr/local/bin',
    path.join(home, '.local', 'bin'),
    path.join(home, 'bin'),
    ...pathHelperDirs(),
  ];
}

function extendPath(current, candidates, exists = fs.existsSync) {
  const parts = String(current || '').split(path.delimiter).filter(Boolean);
  const seen = new Set(parts);
  const extra = [];
  for (const dir of candidates) {
    if (!dir || seen.has(dir)) continue;
    if (!exists(dir)) continue;
    seen.add(dir);
    extra.push(dir);
  }
  return [...parts, ...extra].join(path.delimiter);
}

function commandEnv(base = process.env) {
  const env = { ...base };
  env.PATH = extendPath(base.PATH || '', candidateDirs());
  return env;
}

module.exports = { commandEnv, extendPath };
