const assert = require('assert');
const fs = require('fs');
const path = require('path');
const { execFileSync } = require('child_process');

const PREVIEW_JS = path.join(__dirname, '..', 'preview.js');

const tests = {
  'preview server: strips query params, handles malformed URIs, and blocks sibling prefix traversal': () => {
    const tmpRoot = '/tmp/preview-test-' + Date.now();
    const pubDir = path.join(tmpRoot, 'public');
    const siblingDir = path.join(tmpRoot, 'public2');
    fs.mkdirSync(path.join(pubDir, 'assets', 'data'), { recursive: true });
    fs.mkdirSync(siblingDir, { recursive: true });
    fs.writeFileSync(path.join(pubDir, 'assets', 'data', 'category-tree.json'), '{"ok":true}');
    fs.writeFileSync(path.join(siblingDir, 'secret.txt'), 'secret');

    try {
      const script = `
        const http = require('http');
        const { createPreviewServer } = require(${JSON.stringify(PREVIEW_JS)});
        const server = createPreviewServer({ publicDir: ${JSON.stringify(pubDir)}, watch: false });
        function req(pathStr) {
          return new Promise((resolve, reject) => {
            const r = http.request({ host: '127.0.0.1', port: server.address().port, path: pathStr }, (res) => {
              let body = '';
              res.on('data', c => body += c);
              res.on('end', () => resolve({ status: res.statusCode, body }));
            });
            r.on('error', reject);
            r.end();
          });
        }
        server.listen(0, '127.0.0.1', async () => {
          try {
            const q = await req('/assets/data/category-tree.json?v=abc123');
            const bad = await req('/%E0%A4%A');
            const travEncoded = await req('/%2e%2e/public2/secret.txt');
            const travPlain = await req('/../public2/secret.txt');
            console.log(JSON.stringify({ q, bad, travEncoded, travPlain }));
            server.close(() => process.exit(0));
          } catch (e) {
            console.error(e);
            server.close(() => process.exit(1));
          }
        });
      `;
      const out = execFileSync(process.execPath, ['-e', script], { encoding: 'utf8', timeout: 10000 });
      const res = JSON.parse(out.trim());
      assert.equal(res.q.status, 200);
      assert.equal(res.q.body, '{"ok":true}');
      assert.equal(res.bad.status, 400);
      assert(res.travEncoded.status === 403 || res.travEncoded.status === 404, 'expected 403 or 404, got ' + res.travEncoded.status);
      assert.notEqual(res.travEncoded.body, 'secret');
      assert(res.travPlain.status === 403 || res.travPlain.status === 404, 'expected 403 or 404, got ' + res.travPlain.status);
      assert.notEqual(res.travPlain.body, 'secret');
    } finally {
      fs.rmSync(tmpRoot, { recursive: true, force: true });
    }
  },
};

module.exports = { tests, name: 'preview' };
