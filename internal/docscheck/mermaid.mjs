import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';

const [mermaidDir, mermaidVersion, domVersion] = process.argv.slice(1);
const respond = (status, message = '') => process.stdout.write(JSON.stringify({ status, message }));
const explain = (error) => String(error?.message ?? error).split('\n')[0].slice(0, 240);
const domDir = join(mermaidDir, '..', 'jsdom');

function requireVersion(dir, name, version) {
  const manifest = JSON.parse(readFileSync(join(dir, 'package.json'), 'utf8'));
  if (manifest.name !== name || manifest.version !== version) {
    throw new Error(`Expected ${name} ${version} in the explicitly provisioned parser installation`);
  }
}

async function check() {
  let mermaid;
  try {
    const [major, minor] = process.versions.node.split('.').map(Number);
    if (major < 22 || (major === 22 && minor < 12)) {
      throw new Error('Mermaid checks require Node.js 22.12 or newer');
    }
    requireVersion(mermaidDir, 'mermaid', mermaidVersion);
    requireVersion(domDir, 'jsdom', domVersion);
    const { default: { JSDOM } } = await import(pathToFileURL(join(domDir, 'lib', 'api.js')));
    const { window } = new JSDOM('');
    globalThis.window = window;
    globalThis.document = window.document;
    ({ default: mermaid } = await import(pathToFileURL(join(mermaidDir, 'dist', 'mermaid.core.mjs'))));
    mermaid.initialize({ startOnLoad: false, securityLevel: 'strict' });
  } catch (error) {
    respond('incomplete', explain(error));
    return;
  }
  try {
    const diagram = readFileSync(0, 'utf8');
    await mermaid.parse(diagram);
    respond('valid');
  } catch (error) {
    const syntax = error?.hash || error?.name === 'UnknownDiagramError';
    respond(syntax ? 'invalid' : 'incomplete', explain(error));
  }
}

await check();
