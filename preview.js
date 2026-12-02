#!/usr/bin/env node
/**
 * Local preview server for gongshangzheng.github.io
 * Serves files from public/ with:
 *   - File watching on src/, templates/, config.json → auto rebuild
 *   - LiveReload injection → auto browser refresh after rebuild
 *
 * Usage:
 *   node preview.js              # serve only (static)
 *   node preview.js --watch      # serve + file watching + auto rebuild + LiveReload
 */
const http = require('http');
const fs = require('fs');
const path = require('path');
const { execSync } = require('child_process');

const ROOT = path.resolve(__dirname);
const PUBLIC = path.join(ROOT, 'public');

// ---------- LiveReload snippet ----------
const LR_SNIPPET = `<script>(()=>{const s=new WebSocket('ws://localhost:35729');s.onmessage=e=>{if(e.data==='reload')location.reload()};s.onclose=()=>{console.log('LiveReload disconnected')}})();</script>`;
const LR_PORT = 35729;

// ---------- MIME types ----------
const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css',
  '.js': 'application/javascript',
  '.json': 'application/json',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.gif': 'image/gif',
  '.svg': 'image/svg+xml',
  '.mp3': 'audio/mpeg',
  '.mp4': 'video/mp4',
  '.ico': 'image/x-icon',
  '.pdf': 'application/pdf',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.webp': 'image/webp',
  '.webm': 'video/webm',
  '.xml': 'application/xml',
};

// ---------- Args ----------
const WATCH = process.argv.includes('--watch');

// ---------- LiveReload WebSocket server ----------
let lrClients = [];
let lrWss = null;

function startLiveReload() {
  const { WebSocketServer } = require('ws');
  // ws is a dev dependency; fall back gracefully if not installed
  try {
    lrWss = new WebSocketServer({ port: LR_PORT });
    lrWss.on('connection', (ws) => {
      lrClients.push(ws);
      ws.on('close', () => { lrClients = lrClients.filter(c => c !== ws); });
    });
    lrWss.on('error', (e) => {
      if (e.code === 'EADDRINUSE') {
        console.log(`   ⚠ LiveReload port ${LR_PORT} in use, skipping WS server`);
      } else {
        console.error('   ⚠ LiveReload WS error:', e.message);
      }
      lrWss = null;
    });
    if (lrWss) console.log(`   🔌 LiveReload WS on port ${LR_PORT}`);
  } catch (_) {
    console.log('   ⚠ "ws" package not found, LiveReload disabled (npm i -D ws to enable)');
  }
}

function notifyReload() {
  lrClients.forEach(ws => {
    if (ws.readyState === 1) ws.send('reload');
  });
}

// ---------- File watcher + auto rebuild ----------
let buildTimer = null;
let building = false;

function runBuild() {
  if (building) return;
  building = true;
  const t0 = Date.now();
  try {
    execSync('node build.js', { cwd: ROOT, stdio: 'pipe' });
    const ms = Date.now() - t0;
    console.log(`   ✅ Rebuilt in ${ms}ms`);
    notifyReload();
  } catch (e) {
    console.error('   ❌ Build failed:');
    console.error(e.stderr ? e.stderr.toString().trim() : e.message);
  } finally {
    building = false;
  }
}

function scheduleBuild() {
  if (buildTimer) clearTimeout(buildTimer);
  // Debounce: wait 200ms after last change before rebuilding
  buildTimer = setTimeout(runBuild, 200);
}

function startWatcher() {
  const watchDirs = [
    path.join(ROOT, 'src'),
    path.join(ROOT, 'lib'),
    path.join(ROOT, 'assets'),
    path.join(ROOT, 'data'),
  ].filter(p => fs.existsSync(p));

  const watchFiles = [
    path.join(ROOT, 'config.json'),
    path.join(ROOT, 'build.js'),
  ].filter(p => fs.existsSync(p));

  const ignored = /node_modules|\.git|public/;

  watchDirs.forEach(dir => {
    fs.watch(dir, { recursive: true }, (event, filename) => {
      if (!filename || ignored.test(filename)) return;
      console.log(`   📝 Changed: ${path.basename(dir)}/${filename}`);
      scheduleBuild();
    });
  });

  watchFiles.forEach(file => {
    fs.watch(file, () => {
      console.log(`   📝 Changed: ${path.basename(file)}`);
      scheduleBuild();
    });
  });

  console.log(`   👀 Watching: ${watchDirs.map(d => path.basename(d)).join(', ')} + config.json, build.js`);
}

// ---------- HTTP server ----------
function serve(req, res, filePath, status = 200, watch = WATCH) {
  const ext = path.extname(filePath).toLowerCase();
  const contentType = MIME[ext] || 'application/octet-stream';

  fs.stat(filePath, (statError, stats) => {
    if (statError || !stats.isFile()) {
      res.writeHead(404, { 'Content-Type': 'text/plain' });
      res.end('Not Found');
      return;
    }

    if (ext === '.html' && watch) {
      fs.readFile(filePath, (readError, data) => {
        if (readError) {
          res.writeHead(404, { 'Content-Type': 'text/plain' });
          res.end('Not Found');
          return;
        }
        const html = data.toString('utf8');
        const injected = html.replace('</body>', LR_SNIPPET + '\n</body>');
        const body = Buffer.from(injected, 'utf8');
        res.writeHead(status, {
          'Content-Type': contentType,
          'Content-Length': body.length,
        });
        res.end(body);
      });
      return;
    }

    const rangeHeader = req.headers.range;
    if (rangeHeader) {
      const rangeMatch = rangeHeader.match(/^bytes=(\d*)-(\d*)$/);
      if (!rangeMatch) {
        res.writeHead(416, { 'Content-Range': `bytes */${stats.size}` });
        res.end();
        return;
      }

      const requestedStart = rangeMatch[1] ? Number(rangeMatch[1]) : 0;
      const requestedEnd = rangeMatch[2] ? Number(rangeMatch[2]) : stats.size - 1;
      const start = Math.max(0, requestedStart);
      const end = Math.min(requestedEnd, stats.size - 1);

      if (start > end || start >= stats.size) {
        res.writeHead(416, { 'Content-Range': `bytes */${stats.size}` });
        res.end();
        return;
      }

      res.writeHead(206, {
        'Content-Type': contentType,
        'Content-Length': end - start + 1,
        'Content-Range': `bytes ${start}-${end}/${stats.size}`,
        'Accept-Ranges': 'bytes',
      });
      fs.createReadStream(filePath, { start, end }).pipe(res);
      return;
    }

    res.writeHead(status, {
      'Content-Type': contentType,
      'Content-Length': stats.size,
      'Accept-Ranges': 'bytes',
    });
    fs.createReadStream(filePath).pipe(res);
  });
}

function createPreviewServer(options = {}) {
  const publicRoot = path.resolve(options.publicDir || PUBLIC);
  const watch = options.watch !== undefined ? options.watch : WATCH;

  return http.createServer((req, res) => {
    let p;
    try {
      const parsed = new URL(req.url || '/', 'http://localhost');
      p = decodeURIComponent(parsed.pathname);
    } catch (_) {
      res.writeHead(400, { 'Content-Type': 'text/plain' });
      res.end('Bad Request');
      return;
    }
    if (!p.startsWith('/')) p = '/' + p;

    // / -> index.html
    if (p === '/') p = '/index.html';

    const fp = path.resolve(publicRoot, '.' + p);

    // Security: prevent path traversal (enforce directory boundary)
    if (fp !== publicRoot && !fp.startsWith(publicRoot + path.sep)) {
      res.writeHead(403, { 'Content-Type': 'text/plain' });
      res.end('Forbidden');
      return;
    }

    fs.stat(fp, (err, stats) => {
      if (err) {
        // File not found: try .html suffix, then directory/index.html
        const html = path.resolve(publicRoot, '.' + p.replace(/\/$/, '') + '.html');
        if (html !== publicRoot && !html.startsWith(publicRoot + path.sep)) {
          res.writeHead(403, { 'Content-Type': 'text/plain' });
          res.end('Forbidden');
          return;
        }
        fs.stat(html, (e2, s2) => {
          if (!e2 && s2.isFile()) return serve(req, res, html, 200, watch);
          const idx = path.join(fp, 'index.html');
          fs.stat(idx, (e3, s3) => {
            if (!e3 && s3.isFile()) return serve(req, res, idx, 200, watch);
            res.writeHead(404, { 'Content-Type': 'text/plain' }); res.end('Not Found: ' + p);
          });
        });
        return;
      }
      if (stats.isFile()) return serve(req, res, fp, 200, watch);
      // Directory: try index.html inside it
      const idx = path.join(fp, 'index.html');
      fs.stat(idx, (e2, s2) => {
        if (!e2 && s2.isFile()) return serve(req, res, idx, 200, watch);
        // No index.html: try同名 .html (e.g. /categories/AI → categories/AI.html)
        const html = path.resolve(publicRoot, '.' + p.replace(/\/$/, '') + '.html');
        fs.stat(html, (e3, s3) => {
          if (!e3 && s3.isFile()) return serve(req, res, html, 200, watch);
          res.writeHead(404, { 'Content-Type': 'text/plain' }); res.end('Not Found: ' + p);
        });
      });
    });
  });
}

// ---------- Start ----------
const PORT = 4000;
if (require.main === module) {
  const server = createPreviewServer();
  server.on('error', (e) => {
    if (e.code === 'EADDRINUSE') {
      console.error(`❌ Port ${PORT} is already in use.`);
      console.error(`   Run: kill $(lsof -t -i :${PORT})`);
      process.exit(1);
    }
    throw e;
  });
  server.listen(PORT, () => {
    console.log(`🏠 Local preview → http://localhost:${PORT}/`);
    if (WATCH) {
      startLiveReload();
      startWatcher();
    }
    console.log('   Ctrl+C to stop');
  });
}

module.exports = { createPreviewServer };
