const { app, BrowserWindow, ipcMain } = require('electron');
const path = require('path');

const status = {
  hf: 'задан',
  apiKey: 'задан',
  model: 'deepseek-chat',
  baseURL: 'https://api.deepseek.com',
};

ipcMain.handle('settings:get', () => status);
ipcMain.handle('settings:save', () => status);
ipcMain.handle('dialog:browse', () => '');
ipcMain.handle('run:start', () => ({ ok: false }));
ipcMain.handle('finder:open', () => '');
ipcMain.handle('transcripts:open', () => '');
ipcMain.on('file-dropped', () => {});

function fail(message) {
  console.error(message);
  app.exit(1);
}

app.whenReady().then(async () => {
  const win = new BrowserWindow({
    show: false,
    width: 760,
    height: 680,
    backgroundColor: '#0b1220',
    webPreferences: {
      preload: path.join(__dirname, 'preload.js'),
      contextIsolation: true,
      nodeIntegration: false,
    },
  });
  await win.loadFile(path.join(__dirname, 'index.html'));
  const logFit = await win.webContents.executeJavaScript(`(() => {
    const log = document.getElementById('log');
    const style = getComputedStyle(log);
    const line = parseFloat(style.lineHeight);
    const pad = parseFloat(style.paddingTop) + parseFloat(style.paddingBottom);
    const content = log.clientHeight - pad;
    return content / line;
  })()`);
  const before = await win.webContents.executeJavaScript(`({
    bg: getComputedStyle(document.body).backgroundColor,
    disabled: document.getElementById('run').disabled,
    label: document.getElementById('run').textContent,
    gear: document.getElementById('gear') !== null,
    finderHidden: document.getElementById('finder').hidden,
    transcripts: document.getElementById('transcripts').textContent,
    transcriptsHidden: document.getElementById('transcripts').hidden,
    drop: document.getElementById('drop') !== null
  })`);
  const opened = await win.webContents.executeJavaScript(`(async () => {
    document.getElementById('gear').click();
    await new Promise((resolve) => setTimeout(resolve, 200));
    const panel = document.getElementById('settings');
    return {
      hidden: panel.hidden,
      text: panel.innerText,
      hf: document.getElementById('hf').placeholder,
      api: document.getElementById('api').placeholder,
      model: document.getElementById('model').placeholder,
      base: document.getElementById('base').placeholder,
      formBottom: document.getElementById('settings-form').getBoundingClientRect().bottom,
      innerHeight: window.innerHeight,
    };
  })()`);
  win.webContents.send('file-selected', '/tmp/demo.mp4');
  const after = await win.webContents.executeJavaScript(`new Promise((resolve) => setTimeout(() => resolve({
    disabled: document.getElementById('run').disabled,
    name: document.getElementById('file-name').textContent
  }), 150))`);
  const bg = String(before.bg).replace(/\s/g, '');
  const ok = bg === 'rgb(11,18,32)'
    && before.disabled === true
    && before.label === 'Расшифровать встречу'
    && before.gear
    && before.finderHidden
    && before.transcripts === 'Открыть расшифровки встреч'
    && before.transcriptsHidden === false
    && before.drop
    && opened.hidden === false
    && opened.text.includes('Hugging Face token')
    && opened.text.includes('OpenAI-compatible API key')
    && !opened.text.includes('задан')
    && !opened.text.includes('диаризации')
    && opened.hf === '••••••••••••'
    && opened.api === '••••••••••••'
    && opened.model === 'deepseek-chat'
    && opened.base === 'https://api.deepseek.com'
    && after.disabled === false
    && after.name.includes('/tmp/demo.mp4');
  const linesOk = Math.abs(logFit - 10) < 0.15;
  const formOk = opened.formBottom <= opened.innerHeight;
  console.log(JSON.stringify({ before, opened: { hidden: opened.hidden, formBottom: opened.formBottom, innerHeight: opened.innerHeight }, after, logFit, ok: ok && linesOk && formOk }));
  if (!linesOk) fail('в журнале не 10 строк: ' + logFit);
  if (!formOk) fail('карточка настроек ниже окна: ' + opened.formBottom + ' > ' + opened.innerHeight);
  if (!ok) fail('окно не совпало с проверкой');
  app.exit(0);
}).catch((err) => fail(err && err.stack ? err.stack : err));
