/* jsoncanvas-runtime — render [data-json-canvas] elements from .canvas JSON.
   The renderer itself lives in lib/canvas/jsoncanvas.js; the build inlines it
   into this bundle, so the page needs no framework and no extra fetch.
   Registry entry "json-canvas" (config.json shortcode_deps) injects this file
   only into pages that contain data-json-canvas=. */
(() => {
  'use strict';


  
  const NODE_FILL = { '1': '#f0ece6', '2': '#e8ddd0', '3': '#e0c9a6', '4': '#cfe3d0', '5': '#d8dde8', '6': '#e6d5e0' };
  const NODE_STROKE = '#8b7355';
  const TEXT_COLOR = '#2c2418';
  const EDGE_STROKE = '#8b7355';
  const GROUP_FILL = 'rgba(139,115,85,0.08)';
  
  function nodeFill(color) {
    if (!color) return '#f5f0e8';
    if (/^#[0-9a-f]{6}$/i.test(color)) return color;
    return NODE_FILL[String(color)] || '#f5f0e8';
  }
  
  function escapeXml(s) {
    return String(s == null ? '' : s)
      .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;').replace(/'/g, '&apos;');
  }
  
  /** Anchor point of a node for a given side. */
  function anchor(node, side) {
    const cx = node.x + node.width / 2;
    const cy = node.y + node.height / 2;
    switch (side) {
      case 'top': return [cx, node.y];
      case 'bottom': return [cx, node.y + node.height];
      case 'left': return [node.x, cy];
      case 'right': default: return [node.x + node.width, cy];
    }
  }
  
  function edgePath(edge, nodeById) {
    const from = nodeById.get(edge.fromNode);
    const to = nodeById.get(edge.toNode);
    if (!from || !to) return null;
    const [x1, y1] = anchor(from, edge.fromSide || (to.x + to.width / 2 < from.x + from.width / 2 ? 'right' : 'left'));
    const [x2, y2] = anchor(to, edge.toSide || (from.x + from.width / 2 < to.x + to.width / 2 ? 'left' : 'right'));
    const dx = Math.max(40, Math.abs(x2 - x1) / 2);
    const curve = `M ${x1} ${y1} C ${x1 + (edge.fromSide === 'top' || edge.fromSide === 'bottom' ? 0 : dx)} ${y1 + (edge.fromSide === 'top' ? -dx : edge.fromSide === 'bottom' ? dx : 0)}, ${x2 + (edge.toSide === 'top' || edge.toSide === 'bottom' ? 0 : -dx)} ${y2 + (edge.toSide === 'top' ? -dx : edge.toSide === 'bottom' ? dx : 0)}, ${x2} ${y2}`;
    return curve;
  }
  
  function textNodeInner(node, marked) {
    const pad = 12;
    const w = node.width - pad * 2;
    const h = node.height - pad * 2;
    const html = marked
      ? marked.parse(String(node.text || ''), { breaks: true, gfm: true })
      : '<div style="white-space:pre-wrap">' + escapeXml(node.text || '') + '</div>';
    return `<foreignObject x="${node.x + pad}" y="${node.y + pad}" width="${w}" height="${h}">
      <div xmlns="http://www.w3.org/1999/xhtml" style="font-family:system-ui,sans-serif;font-size:13px;line-height:1.5;color:${TEXT_COLOR};overflow:hidden;max-height:100%">${html}</div>
    </foreignObject>`;
  }
  
  function fileNodeInner(node) {
    const isImage = /\.(png|jpe?g|gif|webp|svg|avif)$/i.test(String(node.file || '').split('#')[0]);
    const label = escapeXml((node.file || '').split('#')[0].split('/').pop());
    if (isImage) {
      return `<image href="${escapeXml(node.file.split('#')[0])}" x="${node.x + 4}" y="${node.y + 4}" width="${node.width - 8}" height="${node.height - 28}" preserveAspectRatio="xMidYMid slice" clip-path="inset(0 round 6px)"/>
        <text x="${node.x + node.width / 2}" y="${node.y + node.height - 10}" text-anchor="middle" font-family="system-ui,sans-serif" font-size="11" fill="${TEXT_COLOR}">${label}</text>`;
    }
    return `<rect x="${node.x + 8}" y="${node.y + 8}" width="${node.width - 16}" height="${node.height - 16}" rx="6" fill="#ffffff" stroke="${NODE_STROKE}" stroke-dasharray="3,3" opacity="0.7"/>
      <text x="${node.x + node.width / 2}" y="${node.y + node.height / 2 + 4}" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="${TEXT_COLOR}">📄 ${label}</text>`;
  }
  
  function linkNodeInner(node) {
    const label = escapeXml(node.url || '');
    const truncated = label.length > 40 ? label.slice(0, 38) + '…' : label;
    return `<a href="${escapeXml(node.url)}" target="_blank" rel="noopener">
      <rect x="${node.x + 8}" y="${node.y + 8}" width="${node.width - 16}" height="${node.height - 16}" rx="6" fill="#ffffff" stroke="${NODE_STROKE}"/>
      <text x="${node.x + node.width / 2}" y="${node.y + node.height / 2 + 4}" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="#5a4a8a">🔗 ${escapeXml(truncated)}</text>
    </a>`;
  }
  
  function renderCanvas(canvas, options) {
    const opts = options || {};
    const marked = opts.marked;
    const nodes = Array.isArray(canvas.nodes) ? canvas.nodes : [];
    const edges = Array.isArray(canvas.edges) ? canvas.edges : [];
    const nodeById = new Map(nodes.map(n => [n.id, n]));
  
    // Groups behind everything (children are not modelled by the spec — a group
    // is purely visual), then edges, then nodes.
    const groups = nodes.filter(n => n.type === 'group');
    const regular = nodes.filter(n => n.type !== 'group');
  
    const parts = [];
    for (const g of groups) {
      const label = escapeXml(String(g.text || g.label || ''));
      const labelW = Math.max(24, label.length * 7 + 16);
      parts.push(`<rect x="${g.x}" y="${g.y}" width="${g.width}" height="${g.height}" rx="10" fill="${GROUP_FILL}" stroke="${NODE_STROKE}" stroke-dasharray="6,4"/>`);
      if (label) {
        parts.push(`<rect x="${g.x}" y="${g.y - 12}" width="${labelW}" height="24" rx="6" fill="${nodeFill(g.color)}" stroke="${NODE_STROKE}"/>
          <text x="${g.x + labelW / 2}" y="${g.y + 5}" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="${TEXT_COLOR}">${label}</text>`);
      }
    }
  
    const arrowId = 'jcan-arrow';
    parts.push(`<defs><marker id="${arrowId}" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M0,0 L9,4 L0,8 z" fill="${EDGE_STROKE}"/></marker></defs>`);
    for (const e of edges) {
      const d = edgePath(e, nodeById);
      if (!d) continue;
      const stroke = e.color && /^#[0-9a-f]{6}$/i.test(e.color) ? e.color : EDGE_STROKE;
      parts.push(`<path d="${d}" fill="none" stroke="${stroke}" stroke-width="1.5" marker-end="url(#${arrowId})"/>`);
      if (e.label) {
        const from = nodeById.get(e.fromNode);
        const to = nodeById.get(e.toNode);
        const mx = (from.x + from.width / 2 + to.x + to.width / 2) / 2;
        const my = (from.y + from.height / 2 + to.y + to.height / 2) / 2;
        const lw = String(e.label).length * 6.5 + 12;
        parts.push(`<rect x="${mx - lw / 2}" y="${my - 10}" width="${lw}" height="20" rx="5" fill="#faf6ef" stroke="${stroke}" stroke-width="0.8"/>
          <text x="${mx}" y="${my + 4}" text-anchor="middle" font-family="system-ui,sans-serif" font-size="11" fill="${TEXT_COLOR}">${escapeXml(e.label)}</text>`);
      }
    }
  
    for (const n of regular) {
      parts.push(`<rect x="${n.x}" y="${n.y}" width="${n.width}" height="${n.height}" rx="8" fill="${nodeFill(n.color)}" stroke="${NODE_STROKE}" stroke-width="1.2"/>`);
      if (n.type === 'text') parts.push(textNodeInner(n, marked));
      else if (n.type === 'file') parts.push(fileNodeInner(n));
      else if (n.type === 'link') parts.push(linkNodeInner(n));
    }
  
    const width = Math.max(1, ...nodes.map(n => n.x + n.width), 0);
    const height = Math.max(1, ...nodes.map(n => n.y + n.height), 0);
    return `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 ${width} ${height}" style="width:100%;height:auto" class="json-canvas-svg">${parts.join('\n')}</svg>`;
  }
  
  /** Readable <noscript> outline: groups with their nodes, then edges. */
  function canvasToOutline(canvas) {
    const nodes = Array.isArray(canvas.nodes) ? canvas.nodes : [];
    const edges = Array.isArray(canvas.edges) ? canvas.edges : [];
    const lines = [];
    const groups = nodes.filter(n => n.type === 'group');
    const inGroup = n => groups.find(g => n.x >= g.x && n.y >= g.y && n.x + n.width <= g.x + g.width && n.y + n.height <= g.y + g.height);
    const describe = n => {
      const t = n.type === 'text' ? String(n.text || '').replace(/\s+/g, ' ').slice(0, 120)
        : n.type === 'file' ? '文件：' + (n.file || '')
        : n.type === 'link' ? '链接：' + (n.url || '')
        : '';
      return t;
    };
    const listed = new Set();
    for (const g of groups) {
      lines.push('分组：' + String(g.text || g.label || '（未命名）'));
      for (const n of nodes) {
        if (n.type === 'group' || listed.has(n.id)) continue;
        if (inGroup(n) === g) { lines.push('  - ' + describe(n)); listed.add(n.id); }
      }
    }
    for (const n of nodes) {
      if (n.type !== 'group' && !listed.has(n.id)) lines.push('- ' + describe(n));
    }
    for (const e of edges) {
      const from = nodes.find(n => n.id === e.fromNode);
      const to = nodes.find(n => n.id === e.toNode);
      if (from && to) lines.push(`${describe(from).slice(0, 30)} → ${describe(to).slice(0, 30)}${e.label ? '（' + e.label + '）' : ''}`);
    }
    return lines.join('\n');
  }
  
  
  window.__renderJsonCanvas = renderCanvas;

  function resolveUrl(ref, baseUri) {
    const [path, hash] = String(ref).split('#');
    const abs = path.startsWith('media/') || path.startsWith('reports/') || path.startsWith('assets/')
      ? new URL(path, document.baseURI).href
      : path;
    return abs + (hash ? '#' + hash : '');
  }

  function renderFailure(el, url) {
    el.replaceChildren(document.createTextNode(''));
    const p = document.createElement('p');
    const a = document.createElement('a');
    a.href = resolveUrl(url);
    a.textContent = url;
    a.download = '';
    p.append('画布无法渲染，下载原始文件：', a);
    el.replaceChildren(p);
  }

  for (const el of document.querySelectorAll('[data-json-canvas]')) {
    const url = el.dataset.jsonCanvas;
    fetch(resolveUrl(url))
      .then(r => { if (!r.ok) throw new Error(String(r.status)); return r.json(); })
      .then(canvas => {
        // Live render replaces the container (including its <noscript> static
        // pre-render, which is inert when JS runs).
        el.innerHTML = window.__renderJsonCanvas(canvas, undefined);
        el.classList.add('json-canvas-rendered');
      })
      .catch(() => renderFailure(el, url));
  }
})();
