function formatTime(date) {
  const pad = (n) => String(n).padStart(2, '0');
  return `${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

function formatDuration(ms) {
  const total = Math.max(0, Math.round(ms / 1000));
  const minutes = Math.floor(total / 60);
  const seconds = total % 60;
  if (minutes > 0) return `${minutes}м ${seconds}с`;
  return `${seconds}с`;
}

function createLog() {
  const lines = [];
  let open = null;
  let dir = '';

  function close(at) {
    if (!open) return;
    const duration = formatDuration(at - open.at);
    lines[open.index].duration = duration;
    lines[open.index].text += ` (${duration})`;
    open = null;
  }

  return {
    lines,
    push(raw, now) {
      const text = String(raw).replace(/\r$/, '');
      if (!text) return lines;
      const start = text.match(/^stage=(\S+)\s+dir=(.*)$/);
      if (start) {
        close(now.getTime());
        if (!dir) dir = start[2].trim();
      }
      const index = lines.length;
      lines.push({ time: formatTime(now), text, at: now.getTime() });
      if (start) open = { name: start[1], at: now.getTime(), index };
      return lines;
    },
    finish(now) {
      close(now.getTime());
      return lines;
    },
    recordingDir() {
      return dir;
    },
  };
}

module.exports = { createLog, formatDuration, formatTime };
