const params = new URLSearchParams(location.search);
const demoLinks = [...document.querySelectorAll('[data-demo]')];
const selected = demoLinks.find(link => link.dataset.demo === params.get('demo')) ?? demoLinks[0];
const demo = selected.dataset.demo;
const compiler = params.get('compiler') === 'tinygo' ? 'tinygo' : 'go';
const name = compiler === 'tinygo' ? 'TinyGo' : 'Stock Go';
const path = demo === 'gallery' || demo === 'volume' ? compiler : `${compiler}-${demo}`;

for (const link of demoLinks) {
  link.search = new URLSearchParams({ demo: link.dataset.demo, compiler });
}
selected.setAttribute('aria-current', 'page');
for (const link of document.querySelectorAll('[data-compiler]')) {
  link.search = new URLSearchParams({ demo, compiler: link.dataset.compiler });
  if (link.dataset.compiler === compiler) link.setAttribute('aria-current', 'page');
}
for (const guide of document.querySelectorAll('[data-guide]')) {
  guide.hidden = guide.dataset.guide !== demo;
}
const frame = document.querySelector('#demo');
frame.title = `${selected.textContent} — ${name}`;
frame.src = demo === 'volume' ? `${path}/?demo=volume` : `${path}/`;
document.querySelector('#open-demo').href = frame.src;
document.title = `ntcharts3d — ${frame.title}`;
try {
  const response = await fetch('builds.json');
  if (!response.ok) throw new Error(`Build details: HTTP ${response.status}`);
  const build = (await response.json())[path];
  const version = build.version.match(/version (?:go)?([\d.]+)/)?.[1] || build.version;
  document.querySelector('#build-info').textContent = `${build.compiler} ${version} · ${(build.bytes / 1048576).toFixed(1)} MiB WebAssembly`;
} catch (error) {
  console.warn(error);
  document.querySelector('#build-info').textContent = name;
}
