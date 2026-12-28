#!/usr/bin/env node
const { spawn } = require('node:child_process');
const { join } = require('node:path');

const target = process.platform + '-' + process.arch;
const binary = process.platform === 'win32' ? 'bugdecoy.exe' : 'bugdecoy';
const child = spawn(join(__dirname, 'native', target, binary), process.argv.slice(2), {
  stdio: 'inherit',
});

for (const signal of ['SIGINT', 'SIGTERM']) {
  process.on(signal, () => child.kill(signal));
}
child.on('error', error => {
  console.error('Cannot start bugdecoy for ' + target + ': ' + error.message);
  process.exitCode = 1;
});
child.on('exit', (code, signal) => {
  if (signal) {
    process.removeAllListeners(signal);
    process.kill(process.pid, signal);
  } else {
    process.exitCode = code;
  }
});
