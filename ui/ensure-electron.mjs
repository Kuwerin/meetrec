import { execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const require = createRequire(import.meta.url);
const { downloadArtifact } = require('@electron/get');

const root = path.dirname(fileURLToPath(import.meta.url));
const electronDir = path.join(root, 'node_modules', 'electron');
const version = JSON.parse(fs.readFileSync(path.join(electronDir, 'package.json'), 'utf8')).version;
const platformPath = os.platform() === 'win32'
  ? 'electron.exe'
  : (os.platform() === 'darwin' ? 'Electron.app/Contents/MacOS/Electron' : 'electron');

function installed() {
  try {
    const onDisk = fs.readFileSync(path.join(electronDir, 'dist', 'version'), 'utf8').replace(/^v/, '').trim();
    const pointed = fs.readFileSync(path.join(electronDir, 'path.txt'), 'utf8');
    if (onDisk !== version || pointed !== platformPath) return false;
  } catch {
    return false;
  }
  return fs.existsSync(path.join(electronDir, 'dist', platformPath));
}

if (!installed()) {
  const zipPath = await downloadArtifact({
    version,
    artifactName: 'electron',
    platform: process.platform,
    arch: process.arch,
    checksums: require(path.join(electronDir, 'checksums.json')),
  });
  const dist = path.join(electronDir, 'dist');
  fs.mkdirSync(dist, { recursive: true });
  execFileSync('unzip', ['-oq', zipPath, '-d', dist], { stdio: 'inherit' });
  fs.writeFileSync(path.join(electronDir, 'path.txt'), platformPath);
}

if (!installed()) {
  throw new Error('Electron binary is missing after install');
}
