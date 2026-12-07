const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { buildGlobalsFingerprint, hashFileIfExists } = require('../lib/build-fingerprint');
const { sha1 } = require('../lib/build-cache');

/**
 * A throwaway site root just large enough for buildGlobalsFingerprint:
 * src/templates/_base.html, lib/x.js, config.json and data/*.json.
 */
function makeSiteRoot({ variantManifest } = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'blog-fingerprint-'));
  fs.mkdirSync(path.join(root, 'src', 'templates'), { recursive: true });
  fs.mkdirSync(path.join(root, 'lib'), { recursive: true });
  fs.mkdirSync(path.join(root, 'data'), { recursive: true });
  fs.writeFileSync(path.join(root, 'src', 'templates', '_base.html'), '<html></html>');
  fs.writeFileSync(path.join(root, 'lib', 'x.js'), 'module.exports = {};');
  fs.writeFileSync(path.join(root, 'config.json'), '{"title":"t"}');
  fs.writeFileSync(path.join(root, 'data', 'taxonomy-slugs.json'), '{}');
  fs.writeFileSync(path.join(root, 'data', 'article-slugs.json'), '{}');
  if (variantManifest !== undefined) {
    fs.writeFileSync(path.join(root, 'data', 'media-variants.json'), variantManifest);
  }
  return root;
}

function fingerprintOf(root) {
  return buildGlobalsFingerprint({
    root,
    templates: path.join(root, 'src', 'templates'),
  });
}

const MANIFEST_A = JSON.stringify({
  'media/images/demo/a.webp': [960],
}, null, 1);
const MANIFEST_B = JSON.stringify({
  'media/images/demo/a.webp': [960],
  'media/images/demo/b.webp': [960, 1600],
}, null, 1);

const tests = {
  'buildGlobalsFingerprint: 清单内容变化改变 variantManifestHash 与 combined': () => {
    const root = makeSiteRoot({ variantManifest: MANIFEST_A });
    try {
      const a = fingerprintOf(root);
      fs.writeFileSync(path.join(root, 'data', 'media-variants.json'), MANIFEST_B);
      const b = fingerprintOf(root);
      assert.notEqual(MANIFEST_A, MANIFEST_B);
      // 同一个站点根：模板、lib、config、其它注册表全部不动，只有清单不同
      assert.equal(a.templatesHash, b.templatesHash);
      assert.equal(a.libHash, b.libHash);
      assert.equal(a.configHash, b.configHash);
      assert.equal(a.taxonomyRegistryHash, b.taxonomyRegistryHash);
      assert.equal(a.articleRegistryHash, b.articleRegistryHash);
      assert.equal(a.variantManifestHash, sha1(MANIFEST_A));
      assert.equal(b.variantManifestHash, sha1(MANIFEST_B));
      assert.notEqual(a.variantManifestHash, b.variantManifestHash);
      assert.notEqual(a.combined, b.combined);
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },

  'buildGlobalsFingerprint: 同一清单内容指纹稳定（改与不改双向成立）': () => {
    const root = makeSiteRoot({ variantManifest: MANIFEST_A });
    try {
      const first = fingerprintOf(root);
      const second = fingerprintOf(root);
      assert.equal(first.combined, second.combined);
      // 改写回同一内容（模拟“还原清单到提交态”）指纹回到原值
      fs.writeFileSync(path.join(root, 'data', 'media-variants.json'), MANIFEST_B);
      const changed = fingerprintOf(root);
      assert.notEqual(changed.combined, first.combined);
      fs.writeFileSync(path.join(root, 'data', 'media-variants.json'), MANIFEST_A);
      const restored = fingerprintOf(root);
      assert.equal(restored.combined, first.combined);
      assert.equal(restored.variantManifestHash, first.variantManifestHash);
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },

  'buildGlobalsFingerprint: 清单缺失读作空串，与空清单（sha1("")）指纹不同': () => {
    const rootMissing = makeSiteRoot();
    const rootEmpty = makeSiteRoot({ variantManifest: '' });
    try {
      const missing = fingerprintOf(rootMissing);
      const empty = fingerprintOf(rootEmpty);
      // 与 config.json 等既有注册表同一套语义：不存在 → ''，存在但为空 → sha1('')
      assert.equal(missing.variantManifestHash, '');
      assert.equal(empty.variantManifestHash, sha1(''));
      assert.notEqual(missing.combined, empty.combined);
    } finally {
      fs.rmSync(rootMissing, { recursive: true, force: true });
      fs.rmSync(rootEmpty, { recursive: true, force: true });
    }
  },

  'buildGlobalsFingerprint: 清单按原文哈希，仅空白变化也算变化': () => {
    const rootA = makeSiteRoot({ variantManifest: '{"a.webp":[960]}' });
    const rootB = makeSiteRoot({ variantManifest: '{ "a.webp": [960] }' });
    try {
      // 与 data/media-dims.json、config.json 一致：不做 JSON 归一化，原文进哈希
      assert.notEqual(fingerprintOf(rootA).combined, fingerprintOf(rootB).combined);
    } finally {
      fs.rmSync(rootA, { recursive: true, force: true });
      fs.rmSync(rootB, { recursive: true, force: true });
    }
  },

  'buildGlobalsFingerprint: 文章源页面不在全局指纹里（逐页 sourceHash 负责）': () => {
    const root = makeSiteRoot({ variantManifest: MANIFEST_A });
    try {
      const before = fingerprintOf(root);
      fs.mkdirSync(path.join(root, 'src', 'pages'), { recursive: true });
      fs.writeFileSync(path.join(root, 'src', 'pages', 'demo.html'), '<p>hi</p>');
      assert.equal(fingerprintOf(root).combined, before.combined);
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },

  'hashFileIfExists: 文件不存在返回空串而不是 sha1("")': () => {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'blog-fingerprint-hash-'));
    try {
      assert.equal(hashFileIfExists(root, 'data/nope.json'), '');
      fs.mkdirSync(path.join(root, 'data'), { recursive: true });
      fs.writeFileSync(path.join(root, 'data', 'empty.json'), '');
      assert.equal(hashFileIfExists(root, 'data/empty.json'), sha1(''));
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },
};

module.exports = { tests, name: 'build-fingerprint' };
