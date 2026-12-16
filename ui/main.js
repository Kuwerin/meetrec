const { app, BrowserWindow, dialog, ipcMain, shell } = require('electron');
const { spawn } = require('child_process');
const fs = require('fs');
const path = require('path');
const readline = require('readline');

const { commandEnv } = require('./env');
const { createLog } = require('./log');
const { createRunner } = require('./run');
const settings = require('./settings');

const runner = createRunner();
let log = createLog();
let child = null;
let mainWindow = null;
let finished = true;

function meetrecBin() {
  if (process.env.MEETREC_BIN && process.env.MEETREC_BIN.trim()) {
    return process.env.MEETREC_BIN.trim();
  }
  if (app.isPackaged) return path.join(process.resourcesPath, 'meetrec');
  return path.join(__dirname, '..', 'bin', 'meetrec');
}

function sendLog() {
  if (!mainWindow || mainWindow.isDestroyed()) return;
  mainWindow.webContents.send('log', log.lines.map((line) => `${line.time}  ${line.text}`));
}

function finishRun(sender) {
  if (finished) return;
  finished = true;
  log.finish(new Date());
  runner.stop();
  child = null;
  const dir = log.recordingDir();
  const ready = Boolean(dir && fs.existsSync(path.join(dir, 'transcript.md')));
  sendLog();
  if (sender && !sender.isDestroyed()) sender.send('run-state', { running: false, finder: ready });
}

function startRun(sender, file) {
  const dir = settings.dataDir();
  fs.mkdirSync(dir, { recursive: true });
  const req = runner.request(file, Boolean(settings.summaryKey(dir)));
  if (!req.started) return { ok: false };
  finished = false;
  log = createLog();
  if (req.note) log.push(req.note, new Date());
  sendLog();
  sender.send('run-state', { running: true, finder: false });

  child = spawn(meetrecBin(), req.args, { cwd: dir, env: settings.withStoredSecrets(commandEnv(), dir) });
  const pipe = (stream) => {
    const rl = readline.createInterface({ input: stream });
    rl.on('line', (line) => {
      log.push(line, new Date());
      sendLog();
    });
  };
  pipe(child.stdout);
  pipe(child.stderr);
  child.on('error', (err) => {
    log.push(String(err && err.message ? err.message : err), new Date());
    finishRun(sender);
  });
  child.on('close', () => finishRun(sender));
  return { ok: true };
}

function registerIpc() {
  ipcMain.handle('settings:get', () => settings.view(settings.dataDir()));
  ipcMain.handle('settings:save', (_event, input) => settings.save(settings.dataDir(), input || {}));
  ipcMain.handle('dialog:browse', async (event) => {
    const win = BrowserWindow.fromWebContents(event.sender);
    const result = await dialog.showOpenDialog(win, { properties: ['openFile'] });
    if (result.canceled || !result.filePaths[0]) return '';
    return result.filePaths[0];
  });
  ipcMain.on('file-dropped', (event, filePath) => {
    event.sender.send('file-selected', filePath);
  });
  ipcMain.handle('finder:open', () => {
    const dir = log.recordingDir();
    if (!dir) return '';
    return shell.openPath(dir);
  });
  ipcMain.handle('transcripts:open', () => shell.openPath(settings.ensureRecordingsDir()));
  ipcMain.handle('run:start', (event, file) => startRun(event.sender, file));
}

function createWindow() {
  mainWindow = new BrowserWindow({
    width: 760,
    height: 680,
    minHeight: 680,
    backgroundColor: '#0b1220',
    title: 'MeetRec',
    webPreferences: {
      preload: path.join(__dirname, 'preload.js'),
      contextIsolation: true,
      nodeIntegration: false,
    },
  });
  mainWindow.loadFile(path.join(__dirname, 'index.html'));
}

app.whenReady().then(() => {
  registerIpc();
  createWindow();
});

app.on('window-all-closed', () => {
  if (child) child.kill();
  app.quit();
});
