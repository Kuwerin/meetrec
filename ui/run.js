const SKIP_NOTE = 'summary пропущен: ключ не задан';

function processArgs(file, summaryKeySet) {
  const args = ['process', file];
  if (!summaryKeySet) args.push('--no-summary');
  return args;
}

function createRunner() {
  let running = false;
  return {
    running() {
      return running;
    },
    request(file, summaryKeySet) {
      if (running || !file) return { started: false };
      running = true;
      return {
        started: true,
        args: processArgs(file, summaryKeySet),
        note: summaryKeySet ? '' : SKIP_NOTE,
      };
    },
    stop() {
      running = false;
    },
  };
}

module.exports = { SKIP_NOTE, createRunner, processArgs };
