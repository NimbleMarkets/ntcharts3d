const status = document.querySelector('#status');
let terminal;
function ended() {
  status.textContent = 'Demo ended. Reload to restart.';
  status.hidden = false;
}
function fail(error) {
  if (terminal) terminal.onStatusChange = null;
  console.error(error);
  status.textContent = `The demo could not start.\n${error.message || error}\nReload this page to try again.`;
  status.hidden = false;
}

try {
  const transport = new URL('.', location.href).pathname.endsWith('-transport/');
  if (transport && !await navigator.gpu?.requestAdapter()) {
    throw new Error('The transport diagnostic requires a WebGPU-capable browser and GPU adapter.');
  }
  const { BoobaTerminal } = await import('./_assets/booba/booba.js');
  const go = new Go();
  const response = await fetch(new URL('app.wasm', location.href));
  if (!response.ok) throw new Error(`WebAssembly download: HTTP ${response.status}`);
  const result = await WebAssembly.instantiateStreaming(response, go.importObject);
  terminal = new BoobaTerminal('terminal');
  // Terminal initialization creates the Kitty shared-memory registry.
  await terminal.init();
  let exitCode = 0;
  go.exit = code => {
    exitCode = code;
    // Stock Go can leave a scheduler timeout armed after main returns.
    const timers = go._scheduledTimeouts;
    if (timers) {
      for (const timer of timers.values()) clearTimeout(timer);
      timers.clear();
    }
  };
  terminal.onStatusChange = state => {
    // TinyGo can finish the Bubble Tea session before its run promise settles.
    if (state === 'disconnected' && window.bubbletea_exited) ended();
  };
  const running = go.run(result.instance);
  status.hidden = true;
  terminal.connectWasm();
  terminal.focus();
  const code = await running;
  if (code || exitCode) throw new Error(`Program exited with code ${code || exitCode}.`);
  ended();
} catch (error) {
  fail(error);
}
