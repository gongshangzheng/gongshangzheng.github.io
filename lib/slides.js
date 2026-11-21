const fs = require('fs');
const path = require('path');
const { walkFiles, writePublic } = require('./utils');
const { assemblePage } = require('./generators/page');
const { parseFrontmatter } = require('./parser');

function escapeHtml(value) {
  return String(value).replace(/[&<>"']/g, ch => ({'&':'&amp;', '<':'&lt;', '>':'&gt;', '"':'&quot;', "'":'&#39;'}[ch]));
}

// Keep original documents and their relative assets together, outside the shell.
function buildSlides(paths, buildContext) {
  const files = walkFiles(paths.slides).filter(file => !path.relative(paths.slides, file).split(path.sep).some(part => part.startsWith('.')));
  const decks = files.filter(file => /\.html?$/i.test(file));
  const expected = new Set();
  function write(rel, content) {
    expected.add(rel);
    writePublic(paths.public, rel, content);
  }
  for (const file of files) {
    const relative = path.relative(paths.slides, file).split(path.sep).join('/');
    if (relative === 'README.md' || relative.startsWith('.')) continue;
    const output = 'slides/_source/' + relative;
    expected.add(output);
    if (/\.html?$/i.test(file)) {
      write(output, parseFrontmatter(fs.readFileSync(file, 'utf8')).content);
    } else {
      const target = path.join(paths.public, output);
      fs.mkdirSync(path.dirname(target), { recursive: true });
      fs.copyFileSync(file, target);
    }
  }
  const links = [];
  const routes = new Set();
  for (const file of decks) {
    const relative = path.relative(paths.slides, file).split(path.sep).join('/');
    const route = relative.replace(/\.html?$/i, '') + '.html';
    if (route === 'index.html' || route.startsWith('_source/')) {
      throw new Error('Reserved slides path: ' + relative + ' (use a named deck instead)');
    }
    if (routes.has(route)) throw new Error('Duplicate slides route: ' + route);
    routes.add(route);
    const { data: fm, content: body } = parseFrontmatter(fs.readFileSync(file, 'utf8'));
    const title = escapeHtml(fm.title || (body.match(/<title[^>]*>([^<]*)<\/title>/i) || [])[1] || path.basename(file, path.extname(file)));
    const source = 'slides/_source/' + relative.split('/').map(encodeURIComponent).join('/');
    const content = '<main class="slides-stage"><h1 class="slides-title">' + title + '</h1><button class="slides-fullscreen" type="button">全屏</button><span class="slides-error" role="status"></span><iframe class="slides-frame" title="' + title + '" src="' + source + '" allow="fullscreen" allowfullscreen></iframe></main><script defer src="assets/js/slides.js"></script>';
    write('slides/' + route, shell(content, title, true));
    links.push('<li><a href="slides/' + route.split('/').map(encodeURIComponent).join('/') + '">' + title + '</a></li>');
  }
  write('slides/index.html', shell('<main class="wrap"><h1>Slides</h1>' + (links.length ? '<ul>' + links.join('') + '</ul>' : '<p>暂无幻灯片。</p>') + '</main>', 'Slides', false));
  // This directory is owned entirely by this generator, including incremental builds.
  for (const file of walkFiles(path.join(paths.public, 'slides'))) {
    const relative = path.relative(paths.public, file).split(path.sep).join('/');
    if (!expected.has(relative)) fs.unlinkSync(file);
  }
  return decks.length;

  function shell(content, title, presentation) {
    let html = assemblePage(paths.templates, content, buildContext({ title, description: title, PAGE_STYLE: '' }));
    html = html.replace('<body>', '<body class="slides-page' + (presentation ? ' slides-presentation' : '') + '">');
    return html.replace('</head>', '<link rel="stylesheet" href="assets/css/slides.css"></head>');
  }
}
module.exports = { buildSlides };
