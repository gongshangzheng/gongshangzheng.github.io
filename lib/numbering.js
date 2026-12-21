/**
 * Auto-number figures and tables declared by HTML placeholders.
 *
 * A page opts in when it contains `{{fig:<key>}}` or `{{tab:<key>}}`.
 * Figure numbers follow `.photo` blocks in document order and table numbers
 * follow `.table-wrap` blocks in document order. Each block is keyed by
 * `id="fig-<key>"` / `id="tab-<key>"`, `data-fig-id` / `data-table-id`, or the
 * first matching placeholder inside the block. Every placeholder is replaced
 * by `图 N` or `表 N`; references may appear before the container.
 */

const PLACEHOLDER_RE = /\{\{(fig|tab):([A-Za-z0-9_-]+)\}\}/g;
const IGNORED_RE = /<pre\b[\s\S]*?<\/pre>|<code\b[\s\S]*?<\/code>|<script\b[\s\S]*?<\/script>|<!--[\s\S]*?-->/gi;
const IGNORED_SPLIT_RE = /(<pre\b[\s\S]*?<\/pre>|<code\b[\s\S]*?<\/code>|<script\b[\s\S]*?<\/script>|<!--[\s\S]*?-->)/gi;
const HAS_PLACEHOLDER_RE = /\{\{(?:fig|tab):[A-Za-z0-9_-]+\}\}/;
const KIND_CONFIG = {
  fig: { className: 'photo', idPrefix: 'fig-', dataAttr: 'data-fig-id', label: '图', unit: '个图' },
  tab: { className: 'table-wrap', idPrefix: 'tab-', dataAttr: 'data-table-id', label: '表', unit: '张表' },
};

function maskIgnored(html) {
  return html.replace(IGNORED_RE, (match) => match.replace(/[^\n]/g, ' '));
}

function extractClassList(openTag) {
  const match = openTag.match(/\bclass\s*=\s*(?:"([^"]*)"|'([^']*)')/i);
  if (!match) return [];
  return (match[1] ?? match[2] ?? '').trim().split(/\s+/).filter(Boolean);
}

function findDivBlocks(maskedHtml, kind) {
  const { className } = KIND_CONFIG[kind];
  const tagRe = /<div\b[^>]*>|<\/div\s*>/gi;
  const stack = [];
  const blocks = [];
  let match;
  while ((match = tagRe.exec(maskedHtml)) !== null) {
    const tag = match[0];
    if (/^<\/div/i.test(tag)) {
      const node = stack.pop();
      if (node && node.isTarget) {
        blocks.push({ kind, start: node.start, end: tagRe.lastIndex, html: maskedHtml.slice(node.start, tagRe.lastIndex) });
      }
      continue;
    }
    const isTarget = extractClassList(tag).includes(className);
    stack.push({ isTarget, start: match.index });
  }
  return blocks;
}

function extractKeyFromAttrs(openTag, kind) {
  const cfg = KIND_CONFIG[kind];
  const idMatch = openTag.match(/\bid\s*=\s*(?:"([^"]*)"|'([^']*)')/i);
  const id = idMatch ? (idMatch[1] ?? idMatch[2] ?? '') : '';
  if (id.startsWith(cfg.idPrefix)) {
    const key = id.slice(cfg.idPrefix.length);
    if (!/^[A-Za-z0-9_-]+$/.test(key)) {
      throw new Error(`${cfg.idPrefix}<key> 的 key 只能使用字母、数字、下划线和连字符：${id}`);
    }
    return key;
  }
  const dataRe = new RegExp('\\b' + cfg.dataAttr + '\\s*=\\s*(?:"([^"]*)"|\'([^\']*)\')', 'i');
  const dataMatch = openTag.match(dataRe);
  if (dataMatch) {
    const key = dataMatch[1] ?? dataMatch[2] ?? '';
    if (!/^[A-Za-z0-9_-]+$/.test(key)) {
      throw new Error(`${cfg.dataAttr} 的 key 只能使用字母、数字、下划线和连字符：${key}`);
    }
    return key;
  }
  return null;
}

function extractFirstPlaceholderKey(text, kind) {
  const re = new RegExp('\\{\\{' + kind + ':([A-Za-z0-9_-]+)\\}\\}');
  const match = text.match(re);
  return match ? match[1] : null;
}

function findCaptionRegion(blockHtml, kind) {
  if (kind === 'fig') {
    const match = blockHtml.match(/<div\b[^>]*\bclass\s*=\s*(?:"[^"]*\bcap\b[^"]*"|'[^']*\bcap\b[^']*')[^>]*>[\s\S]*?<\/div>/i);
    return match ? match[0] : '';
  }
  const caption = blockHtml.match(/<caption\b[^>]*>[\s\S]*?<\/caption>/i);
  if (caption) return caption[0];
  const firstHead = blockHtml.match(/<th\b[^>]*>[\s\S]*?<\/th>/i);
  return firstHead ? firstHead[0] : '';
}

function findFollowingTableCaption(maskedHtml, end) {
  const rest = maskedHtml.slice(end);
  const match = rest.match(/^\s*(<p\b[^>]*>\s*<em\b[^>]*>[\s\S]*?<\/em>\s*<\/p>)/i);
  return match && /\{\{tab:[A-Za-z0-9_-]+\}\}/.test(match[1]) ? match[1] : '';
}

function numberFiguresAndTables(html) {
  if (!HAS_PLACEHOLDER_RE.test(html)) return html;

  const masked = maskIgnored(html);
  const blocks = [];
  for (const kind of ['fig', 'tab']) {
    for (const block of findDivBlocks(masked, kind)) {
      const openTag = block.html.match(/^<div\b[^>]*>/i)[0];
      const captionRegion = (kind === 'tab' && findFollowingTableCaption(masked, block.end)) || findCaptionRegion(block.html, kind);
      const explicitKey = extractKeyFromAttrs(openTag, kind);
      const captionKey = extractFirstPlaceholderKey(captionRegion, kind);
      const ownKey = explicitKey || captionKey || extractFirstPlaceholderKey(block.html, kind);
      if (!ownKey) {
        throw new Error(`第 ${blocks.filter((b) => b.kind === kind).length + 1} ${KIND_CONFIG[kind].unit}缺少 id="${KIND_CONFIG[kind].idPrefix}<key>" 或 {{${kind}:<key>}} 占位符`);
      }
      if (captionKey && captionKey !== ownKey) {
        throw new Error(`${KIND_CONFIG[kind].label} ${ownKey} 的题注使用了另一个 key：${captionKey}`);
      }
      if (kind === 'fig' && !captionRegion) {
        throw new Error(`图 ${ownKey} 缺少 <div class="cap"> 题注容器`);
      }
      if (!captionRegion || !extractFirstPlaceholderKey(captionRegion, kind)) {
        throw new Error(`${KIND_CONFIG[kind].label} ${ownKey} 的题注没有使用 {{${kind}:${ownKey}}} 占位符`);
      }
      blocks.push({ ...block, key: ownKey });
    }
  }
  blocks.sort((a, b) => a.start - b.start);

  const numbers = { fig: new Map(), tab: new Map() };
  const counters = { fig: 0, tab: 0 };
  for (const block of blocks) {
    if (numbers[block.kind].has(block.key)) {
      throw new Error(`重复的${KIND_CONFIG[block.kind].label}占位符 key：${block.kind}:${block.key}`);
    }
    numbers[block.kind].set(block.key, ++counters[block.kind]);
  }

  const segments = html.split(IGNORED_SPLIT_RE);
  for (let i = 0; i < segments.length; i += 2) {
    segments[i] = segments[i].replace(PLACEHOLDER_RE, (match, kind, key) => {
      const value = numbers[kind].get(key);
      if (!value) {
        throw new Error(`引用了不存在的${KIND_CONFIG[kind].label}占位符：${match}`);
      }
      return `${KIND_CONFIG[kind].label} ${value}`;
    });
  }
  return segments.join('');
}

const SEC_PLACEHOLDER_RE = /\{\{sec:([A-Za-z0-9_-]+)\}\}/g;
const HAS_SEC_OPT_IN_RE = /\{\{sec:[A-Za-z0-9_-]+\}\}|\bdata-auto-sec\b/i;
const SKIP_SECTION_CLASSES = new Set(['sources', 'footnotes']);
const LEADING_ANCHOR_RE = /^((?:\s|<span\b[^>]*\bid\s*=\s*(?:"[^"]*"|'[^']*')[^>]*>\s*<\/span>)*)/i;
const LEADING_NUMBER_RE = /^\d+(?:\.\d+)*\.?\s+/;

function findChapterSections(maskedHtml) {
  const tagRe = /<(section|div|aside|footer)\b[^>]*>|<\/(section|div|aside|footer)\s*>/gi;
  const stack = [];
  const ranges = [];
  let skipDepth = 0;
  let chDepth = 0;
  let match;

  while ((match = tagRe.exec(maskedHtml)) !== null) {
    const tag = match[0];
    const tagName = (match[1] || match[2]).toLowerCase();
    if (/^<\//.test(tag)) {
      const node = stack.pop();
      if (!node || node.tagName !== tagName) continue;
      if (node.isSkip) skipDepth--;
      if (node.isCh) {
        chDepth--;
        if (chDepth === 0 && !node.skippedOnEntry) {
          ranges.push({ start: node.start, end: tagRe.lastIndex });
        }
      }
      continue;
    }

    const classes = extractClassList(tag);
    const isSkip = classes.some((c) => SKIP_SECTION_CLASSES.has(c));
    const isCh = tagName === 'section' && classes.includes('ch') && !isSkip;
    const skippedOnEntry = skipDepth > 0;
    if (isSkip) skipDepth++;
    if (isCh) chDepth++;
    stack.push({ tagName, isSkip, isCh, skippedOnEntry, start: match.index });
  }

  return ranges;
}

function findSkippedRanges(maskedHtml, sectionStart, sectionEnd) {
  const slice = maskedHtml.slice(sectionStart, sectionEnd);
  const tagRe = /<(section|div|aside|footer)\b[^>]*>|<\/(section|div|aside|footer)\s*>/gi;
  const stack = [];
  const skipped = [];
  let skipDepth = 0;
  let match;

  while ((match = tagRe.exec(slice)) !== null) {
    const tag = match[0];
    const tagName = (match[1] || match[2]).toLowerCase();
    if (/^<\//.test(tag)) {
      const node = stack.pop();
      if (!node || node.tagName !== tagName) continue;
      if (node.isSkip) {
        skipDepth--;
        if (skipDepth === 0) {
          skipped.push([sectionStart + node.start, sectionStart + tagRe.lastIndex]);
        }
      }
      continue;
    }
    const isSkip = extractClassList(tag).some((c) => SKIP_SECTION_CLASSES.has(c));
    if (isSkip) skipDepth++;
    stack.push({ tagName, isSkip, start: match.index });
  }

  return skipped;
}

function isInsideRanges(pos, ranges) {
  for (const [start, end] of ranges) {
    if (pos >= start && pos < end) return true;
  }
  return false;
}

function extractHeadingKeys(openAttrs, innerHtml) {
  const keys = new Set();
  const dataMatch = openAttrs.match(/\bdata-sec-id\s*=\s*(?:"([^"]*)"|'([^']*)')/i);
  if (dataMatch) {
    const raw = dataMatch[1] ?? dataMatch[2] ?? '';
    if (!/^[A-Za-z0-9_-]+$/.test(raw)) {
      throw new Error(`data-sec-id 的 key 只能使用字母、数字、下划线和连字符：${raw}`);
    }
    keys.add(raw);
  }

  const idMatch = openAttrs.match(/\bid\s*=\s*(?:"([^"]*)"|'([^']*)')/i);
  if (idMatch) {
    const id = idMatch[1] ?? idMatch[2] ?? '';
    if (id.startsWith('sec-')) {
      const key = id.slice(4);
      if (!/^[A-Za-z0-9_-]+$/.test(key)) {
        throw new Error(`sec-<key> 的 key 只能使用字母、数字、下划线和连字符：${id}`);
      }
      keys.add(key);
    } else if (/^[A-Za-z0-9_-]+$/.test(id)) {
      keys.add(id);
    }
  }

  const spanRe = /<span\b[^>]*\bid\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>\s*<\/span>/gi;
  let spanMatch;
  while ((spanMatch = spanRe.exec(innerHtml)) !== null) {
    const id = spanMatch[1] ?? spanMatch[2] ?? '';
    if (id.startsWith('sec-')) {
      const key = id.slice(4);
      if (/^[A-Za-z0-9_-]+$/.test(key)) keys.add(key);
    } else if (/^[A-Za-z0-9_-]+$/.test(id)) {
      keys.add(id);
    }
  }

  return [...keys];
}

function rewriteHeadingInner(innerHtml, prefix) {
  const leadMatch = innerHtml.match(LEADING_ANCHOR_RE);
  const leading = leadMatch ? leadMatch[1] : '';
  const rest = innerHtml.slice(leading.length);
  const stripped = rest.replace(LEADING_NUMBER_RE, '');
  return `${leading}${prefix}${stripped}`;
}

/**
 * Opt-in automatic chapter/section numbering for `<section class="ch">` blocks.
 *
 * Activated only when the document (outside pre/code/script/comments) contains
 * a `{{sec:<key>}}` placeholder or a `data-auto-sec` attribute.
 * Numbers h2 (`1. `), h3 (`1.1 `), and h4 (`1.1.1 `) sequentially while
 * skipping `.sources` / `.footnotes` containers and preserving leading semantic
 * `<span id="..."></span>` anchors.
 */
function numberSections(html) {
  const masked = maskIgnored(html);
  if (!HAS_SEC_OPT_IN_RE.test(masked)) return html;

  const chapters = findChapterSections(masked);
  const counters = { h2: 0, h3: 0, h4: 0 };
  const sectionRefs = new Map();
  const edits = [];

  for (const chapter of chapters) {
    const appendixMatch = /\bdata-appendix\s*=\s*"([^"]+)"/i.exec(
      masked.slice(chapter.start, Math.min(chapter.end, chapter.start + 200))
    );
    const appendixLabel = appendixMatch ? appendixMatch[1].trim() : null;
    if (appendixLabel) {
      counters.h3 = 0;
      counters.h4 = 0;
    }
    const skipped = findSkippedRanges(masked, chapter.start, chapter.end);
    const slice = masked.slice(chapter.start, chapter.end);
    const headingRe = /<(h([2-4]))\b([^>]*)>([\s\S]*?)<\/\1\s*>/gi;
    let match;

    while ((match = headingRe.exec(slice)) !== null) {
      const absStart = chapter.start + match.index;
      if (isInsideRanges(absStart, skipped)) continue;

      const level = Number(match[2]);
      const openAttrs = match[3];
      const openTagLen = `<${match[1]}${openAttrs}>`.length;
      const innerStart = absStart + openTagLen;
      const innerEnd = innerStart + match[4].length;
      const rawInner = html.slice(innerStart, innerEnd);

      let prefix;
      let refLabel;
      if (appendixLabel) {
        if (level === 2) {
          counters.h3 = 0;
          counters.h4 = 0;
          prefix = '';
          refLabel = `附录 ${appendixLabel}`;
        } else if (level === 3) {
          counters.h3 += 1;
          counters.h4 = 0;
          prefix = `${appendixLabel}.${counters.h3} `;
          refLabel = `附录 ${appendixLabel}.${counters.h3}`;
        } else {
          counters.h4 += 1;
          prefix = `${appendixLabel}.${counters.h3}.${counters.h4} `;
          refLabel = `附录 ${appendixLabel}.${counters.h3}.${counters.h4}`;
        }
      } else if (level === 2) {
        counters.h2 += 1;
        counters.h3 = 0;
        counters.h4 = 0;
        prefix = `${counters.h2}. `;
        refLabel = `第 ${counters.h2} 章`;
      } else if (level === 3) {
        counters.h3 += 1;
        counters.h4 = 0;
        prefix = `${counters.h2}.${counters.h3} `;
        refLabel = `第 ${counters.h2}.${counters.h3} 节`;
      } else {
        counters.h4 += 1;
        prefix = `${counters.h2}.${counters.h3}.${counters.h4} `;
        refLabel = `第 ${counters.h2}.${counters.h3}.${counters.h4} 节`;
      }

      const keys = extractHeadingKeys(openAttrs, rawInner);
      for (const key of keys) {
        if (sectionRefs.has(key)) {
          throw new Error(`重复的章节占位符 key：sec:${key}`);
        }
        sectionRefs.set(key, refLabel);
      }

      const updatedInner = rewriteHeadingInner(rawInner, prefix);
      if (updatedInner !== rawInner) {
        edits.push({ start: innerStart, end: innerEnd, text: updatedInner });
      }
    }
  }

  let result = html;
  for (let i = edits.length - 1; i >= 0; i--) {
    const edit = edits[i];
    result = result.slice(0, edit.start) + edit.text + result.slice(edit.end);
  }

  const segments = result.split(IGNORED_SPLIT_RE);
  for (let i = 0; i < segments.length; i += 2) {
    let insideAnchor = false;
    const parts = segments[i].split(/(<\/?a\b[^>]*>)/gi);
    for (let j = 0; j < parts.length; j++) {
      if (/^<a\b/i.test(parts[j])) {
        insideAnchor = true;
        continue;
      }
      if (/^<\/a\s*>/i.test(parts[j])) {
        insideAnchor = false;
        continue;
      }
      parts[j] = parts[j].replace(SEC_PLACEHOLDER_RE, (match, key) => {
        const value = sectionRefs.get(key);
        if (!value) {
          throw new Error(`引用了不存在的章节占位符：${match}`);
        }
        return insideAnchor ? value : `<a class="sec-ref" href="#${key}">${value}</a>`;
      });
    }
    segments[i] = parts.join('');
  }
  return segments.join('');
}

module.exports = { numberFiguresAndTables, numberSections };
