const { contextBridge, ipcRenderer, webUtils } = require('electron');

window.addEventListener('DOMContentLoaded', () => {
  const zone = document.getElementById('drop');
  if (!zone) return;
  zone.addEventListener('dragover', (event) => {
    event.preventDefault();
    zone.classList.add('over');
  });
  zone.addEventListener('dragleave', () => zone.classList.remove('over'));
  zone.addEventListener('drop', (event) => {
    event.preventDefault();
    zone.classList.remove('over');
    const file = event.dataTransfer && event.dataTransfer.files && event.dataTransfer.files[0];
    if (!file) return;
    ipcRenderer.send('file-dropped', webUtils.getPathForFile(file));
  });
});

contextBridge.exposeInMainWorld('meetrec', {
  getSettings: () => ipcRenderer.invoke('settings:get'),
  saveSettings: (input) => ipcRenderer.invoke('settings:save', input),
  browse: () => ipcRenderer.invoke('dialog:browse'),
  start: (file) => ipcRenderer.invoke('run:start', file),
  openFinder: () => ipcRenderer.invoke('finder:open'),
  openTranscripts: () => ipcRenderer.invoke('transcripts:open'),
  onFile: (cb) => ipcRenderer.on('file-selected', (_event, file) => cb(file)),
  onLog: (cb) => ipcRenderer.on('log', (_event, lines) => cb(lines)),
  onRunState: (cb) => ipcRenderer.on('run-state', (_event, state) => cb(state)),
});
