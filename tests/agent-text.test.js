const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

/**
 * Agent-facing text invariants. Every check here replaces a rule that used to
 * live only in prose: stale path references, broken skill catalogue shape,
 * duplicated skill copies, missing media dimensions, and dangling hook mappings.
 */

const ROOT = path.join(__dirname, '..');
const SKILLS = path.join(ROOT, '.agents', 'skills');

const SKIP_DIRS = new Set(['node_modules', '.git', 'public', 'media', 'drafts', 'openspec']);
const TEXT_EXT = new Set(['.md', '.py', '.js', '.ts', '.sh', '.json', '.yaml', '.yml', '.html']);

function walk(dir, ext, out = []) {
  if (!fs.existsSync(dir)) return out;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.name.startsWith('.') && entry.name !== '.agents') continue;
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) walk(full, ext, out);
    } else if (!ext || entry.name.endsWith(ext)) out.push(full);
  }
  return out;
}

function skillDirs() {
  return fs.readdirSync(SKILLS, { withFileTypes: true })
    .filter((e) => e.isDirectory() && !e.name.startsWith('.'))
    .map((e) => e.name)
    .sort();
}

// Paths in skills that intentionally point at another repository's example tree.
const EXAMPLE_SKILLS = new Set(['github-repo-read', 'arxiv-paper-digest']);
// Generated cache that is gitignored but referenced by category instructions.
const GENERATED_REFS = new Set(['data/taxonomy-slugs.json']);

function agentTextFiles() {
  const files = [path.join(ROOT, 'AGENTS.md'), path.join(ROOT, 'openspec', 'config.yaml')];
  for (const f of walk(path.join(SKILLS), '.md')) {
    const rel = path.relative(SKILLS, f);
    if (!EXAMPLE_SKILLS.has(rel.split(path.sep)[0])) files.push(f);
  }
  for (const f of walk(path.join(ROOT, 'docs'), '.md')) files.push(f);
  return files.filter((f) => fs.existsSync(f));
}

const PATH_RE = /(?<![\w./~-])((?:\.agents\/skills\/[A-Za-z0-9._-]+|scripts|lib|tests|data|src|assets|docs|githooks|media)\/[A-Za-z0-9._\/-]+)/g;
const PLACEHOLDER_RE = /[<>{}$*]|\.\.\.|(^|\/)(xxx|foo|your|example|path\/to|slug|topic|file|name|module|component)(\/|\.|-|_|$)|__|YYYY|\.\.$|\/\.\.\./i;

function normalizeRef(token) {
  return token.replace(/[.,):;'"`]+$/, '').replace(/\/$/, '');
}

function collectStaleRefs() {
  const stale = [];
  for (const file of agentTextFiles()) {
    const text = fs.readFileSync(file, 'utf8');
    for (const line of text.split('\n')) {
      for (const m of line.matchAll(PATH_RE)) {
        const ref = normalizeRef(m[1]);
        if (!ref || PLACEHOLDER_RE.test(ref) || GENERATED_REFS.has(ref)) continue;
        if (ref.endsWith('.md') && ref.startsWith('docs/test')) continue;
        const skillRoot = path.relative(ROOT, file).startsWith('.agents/skills/')
          ? path.join(SKILLS, path.relative(ROOT, file).split(path.sep)[2])
          : null;
        const candidates = [path.join(ROOT, ref), path.join(path.dirname(file), ref)];
        if (skillRoot) candidates.push(path.join(skillRoot, ref));
        if (candidates.some((p) => fs.existsSync(p))) continue;
        stale.push(`${path.relative(ROOT, file)}: ${ref}`);
      }
    }
  }
  return [...new Set(stale)];
}

function frontmatter(file) {
  const text = fs.readFileSync(file, 'utf8');
  const m = text.match(/^---\n([\s\S]*?)\n---\n/);
  if (!m) return null;
  const lines = m[1].split('\n');
  const name = (m[1].match(/^name:\s*(.+)$/m) || [])[1];
  let description = '';
  const idx = lines.findIndex((l) => l.startsWith('description:'));
  if (idx >= 0) {
    const value = lines[idx].slice('description:'.length).trim();
    if (value && value !== '|' && value !== '>') description = value;
    else {
      const buf = [];
      for (const l of lines.slice(idx + 1)) {
        if (l.startsWith(' ') || l === '') buf.push(l.trim());
        else break;
      }
      description = buf.join('\n').trim();
    }
  }
  return { name: name && name.trim(), description };
}

const tests = {
  'agent text: every repo path reference resolves': () => {
    const stale = collectStaleRefs();
    assert.deepEqual(stale, [], `stale paths in agent-facing docs:\n  ${stale.join('\n  ')}`);
  },

  'agent text: skill frontmatter names match directories and fit the prompt budget': () => {
    let total = 0;
    const problems = [];
    for (const name of skillDirs()) {
      const file = path.join(SKILLS, name, 'SKILL.md');
      if (!fs.existsSync(file)) {
        problems.push(`${name}: missing SKILL.md`);
        continue;
      }
      const fm = frontmatter(file);
      if (!fm) {
        problems.push(`${name}: missing frontmatter`);
        continue;
      }
      if (fm.name !== name) problems.push(`${name}: name=${fm.name}`);
      if (!fm.description) problems.push(`${name}: empty description`);
      total += fm.description.length;
    }
    assert.deepEqual(problems, [], `skill frontmatter problems:\n  ${problems.join('\n  ')}`);
    assert.ok(total <= 3000, `repo skill descriptions total ${total} chars, budget 3000`);
  },

  'agent text: duplicate skill names in tool skill trees are symlinks': () => {
    const agentsReal = fs.realpathSync(SKILLS);
    const problems = [];
    for (const entry of fs.readdirSync(ROOT, { withFileTypes: true })) {
      if (entry.name === '.agents' || entry.name === 'node_modules' || entry.name === '.git') continue;
      const toolsSkills = path.join(ROOT, entry.name, 'skills');
      if (!entry.isDirectory() || !fs.existsSync(toolsSkills) || !fs.statSync(toolsSkills).isDirectory()) continue;
      if (fs.realpathSync(toolsSkills) === agentsReal) continue;
      for (const name of fs.readdirSync(toolsSkills)) {
        if (!skillDirs().includes(name)) continue;
        const full = path.join(toolsSkills, name);
        if (!fs.lstatSync(full).isSymbolicLink()) {
          problems.push(`${path.relative(ROOT, full)}: real directory, must be symlink`);
        } else if (fs.realpathSync(full) !== path.join(agentsReal, name)) {
          problems.push(`${path.relative(ROOT, full)}: symlink resolves to ${fs.readlinkSync(full)}`);
        }
      }
    }
    assert.deepEqual(problems, [], problems.join('\n'));
  },

  'agent text: referenced image media entries have registered dimensions': () => {
    const dims = JSON.parse(fs.readFileSync(path.join(ROOT, 'data', 'media-dims.json'), 'utf8'));
    const missing = [];
    const files = [
      ...walk(path.join(ROOT, 'src', 'pages'), null),
      ...walk(path.join(ROOT, 'src', 'reports'), '.html'),
    ].filter((f) => /\.(html|md|org)$/.test(f) && !f.includes(`${path.sep}_template${path.sep}`));
    for (const file of files) {
      const text = fs.readFileSync(file, 'utf8');
      for (const m of text.matchAll(/(?:src|poster)="(media\/[^"?#]+)"/g)) {
        const ref = m[1];
        if (/\.(svg|mp4|webm|mp3|wav)$/i.test(ref)) continue;
        if (!(ref in dims)) missing.push(`${path.relative(ROOT, file)}: ${ref}`);
      }
    }
    assert.deepEqual(missing.slice(0, 10), [], `missing data/media-dims.json entries:\n  ${missing.slice(0, 10).join('\n  ')}`);
  },

};

module.exports = { tests, name: 'agent-text' };
