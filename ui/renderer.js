const fileName = document.getElementById('file-name');
const run = document.getElementById('run');
const logEl = document.getElementById('log');
const finder = document.getElementById('finder');
const settingsPanel = document.getElementById('settings');

let selected = '';
let busy = false;

function syncRun() {
  run.disabled = !selected || busy;
}

function setFile(file) {
  selected = file || '';
  fileName.textContent = selected || 'Перетащите запись сюда';
  finder.hidden = true;
  syncRun();
}

function applyStatus(status) {
  document.getElementById('hf').placeholder = '••••••••••••';
  document.getElementById('api').placeholder = '••••••••••••';
  document.getElementById('hf-state').textContent = 'Hugging Face token: ' + status.hf;
  document.getElementById('api-state').textContent = 'OpenAI-compatible API key: ' + status.apiKey;
  document.getElementById('model').value = status.model;
  document.getElementById('base').value = status.baseURL;
}

document.getElementById('gear').addEventListener('click', async () => {
  settingsPanel.hidden = false;
  applyStatus(await window.meetrec.getSettings());
});

document.getElementById('close-settings').addEventListener('click', () => {
  settingsPanel.hidden = true;
});

document.getElementById('settings-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const status = await window.meetrec.saveSettings({
    hfToken: document.getElementById('hf').value,
    apiKey: document.getElementById('api').value,
    model: document.getElementById('model').value,
    baseURL: document.getElementById('base').value,
  });
  document.getElementById('hf').value = '';
  document.getElementById('api').value = '';
  applyStatus(status);
});

document.getElementById('browse').addEventListener('click', async () => {
  const file = await window.meetrec.browse();
  if (file) setFile(file);
});

window.meetrec.onFile((file) => setFile(file));

window.meetrec.onLog((lines) => {
  logEl.textContent = lines.join('\n');
  logEl.scrollTop = logEl.scrollHeight;
});

window.meetrec.onRunState((state) => {
  busy = Boolean(state.running);
  finder.hidden = !state.finder;
  syncRun();
});

run.addEventListener('click', async () => {
  if (!selected || busy) return;
  busy = true;
  finder.hidden = true;
  logEl.textContent = '';
  syncRun();
  await window.meetrec.start(selected);
});

finder.addEventListener('click', () => {
  window.meetrec.openFinder();
});

syncRun();
