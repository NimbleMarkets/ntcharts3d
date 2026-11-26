const status = document.querySelector('#status');
let terminal;
let failed = false;
function fail(error) {
  failed = true;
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
  go.exit = code => { exitCode = code; };
  go.run(result.instance).then(code => {
    if (code || exitCode) fail(new Error(`Program exited with code ${code || exitCode}.`));
  }).catch(fail);
  terminal.connectWasm();
  if (!failed) status.hidden = true;
  terminal.focus();
} catch (error) {
  fail(error);
}
