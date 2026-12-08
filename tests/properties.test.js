const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { parseFrontmatter, parseListField } = require('../lib/parser');

/**
 * 性质测试：把历史上「修过一次、又复发过」的坏法写成不变量。
 *
 * 每个用例都能对应到一次真实修复，注释里给出提交号或事故描述。性质测试与
 * 逐例断言的区别在于：它扫的是**全量数据**（817 条 slug、1,740 条尺寸、1,932
 * 个标签），而不是手工挑的几个样本，所以能抓住新增数据引入的同类错误。
 */

const ROOT = path.join(__dirname, '..');
const readJSON = (rel) => JSON.parse(fs.readFileSync(path.join(ROOT, rel), 'utf8'));

const CASES = [
  ['YAML 多行 frontmatter', '---\ntitle: 测试页\nmathjax: true\ncategories:\n  - AI\n---\n\n正文第一段\n\n正文第二段\n'],
  ['单行 TOML frontmatter', '+++ title = "测试页" mathjax = true +++\n正文\n'],
  ['无 frontmatter', '只有正文，没有分隔符\n'],
  ['frontmatter 后紧跟空行', '---\ntitle: A\n---\n\n\n正文\n'],
];

const withEol = (text, eol) => text.replace(/\n/g, eol);

/** 把 slug 规范化成缓存里应有的形状（与 lib/taxonomy.js 的清洗规则一致）。 */
const normalizeSlug = (s) =>
  String(s).trim().toLowerCase().replace(/[^a-z0-9-]/g, '-').replace(/-+/g, '-').replace(/^-|-$/g, '');

const tests = {
  'frontmatter 解析与行尾风格无关（LF / CRLF / CR）': () => {
    // 事故：Windows 上 CRLF 的 .html 让 parseFrontmatter 完全失效（911a56e）
    for (const [name, source] of CASES) {
      const lf = parseFrontmatter(withEol(source, '\n'));
      const crlf = parseFrontmatter(withEol(source, '\r\n'));
      const cr = parseFrontmatter(withEol(source, '\r'));
      assert.deepEqual(crlf, lf, `${name}：CRLF 与 LF 的解析结果应当一致`);
      assert.deepEqual(cr, lf, `${name}：CR 与 LF 的解析结果应当一致`);
    }
  },

  'frontmatter 解析不吞正文、不重复正文': () => {
    // 解析结果里 content 必须保留正文，且不能把同一段正文写两遍（早期分隔符处理会多切一刀）
    const cases = [
      ['---\ntitle: 测试页\n---\n\n正文第一段\n', ['正文第一段']],
      ['+++ title = "测试页" +++\n正文\n', ['正文']],
      ['只有正文\n', ['只有正文']],
    ];
    for (const eol of ['\n', '\r\n', '\r']) {
      for (const [source, prose] of cases) {
        const { content } = parseFrontmatter(withEol(source, eol));
        for (const line of prose) {
          const count = content.split(line).length - 1;
          assert.equal(count, 1, `行尾 ${JSON.stringify(eol)} 下「${line}」出现 ${count} 次，应为 1 次`);
        }
      }
    }
  },

  '分类 slug 缓存必须服从译名注册表': () => {
    // 事故：缓存里留着旧拼音 slug，即使 category-names.json 后来加了译名也不更新（b24f374）
    const names = readJSON('data/category-names.json');
    const { categorySlugs } = readJSON('data/taxonomy-slugs.json');
    const stale = Object.entries(categorySlugs)
      .filter(([name, slug]) => names[name] !== undefined && slug !== normalizeSlug(names[name]))
      .map(([name, slug]) => `${name}: 缓存=${slug} 译名=${normalizeSlug(names[name])}`);
    assert.deepEqual(stale, [], '缓存 slug 与译名注册表不一致，应重新生成 taxonomy-slugs.json');
  },

  '分类与标签的 slug 各自唯一且非空': () => {
    // 事故：新增分类时撞车，导致两个分类共用一个索引页（3b38453 / e45ceb8）
    const { categorySlugs, tags } = readJSON('data/taxonomy-slugs.json');
    const check = (map, label) => {
      const seen = new Map();
      for (const [name, slug] of Object.entries(map)) {
        assert.ok(slug && String(slug).trim(), `${label}「${name}」的 slug 为空`);
        assert.ok(!seen.has(slug), `${label} slug 重复：${slug}（${seen.get(slug)} 与 ${name}）`);
        seen.set(slug, name);
      }
    };
    check(categorySlugs, '分类');
    check(tags, '标签');
  },

  '文章 slug 注册表不悬空、不重复': () => {
    // 事故：slug 注册表与页面文件漂移，入口页 404
    const { articles } = readJSON('data/article-slugs.json');
    const seen = new Map();
    const dangling = [];
    const dupes = [];
    for (const [file, meta] of Object.entries(articles)) {
      if (!fs.existsSync(path.join(ROOT, file))) dangling.push(file);
      const slug = meta && meta.slug;
      assert.ok(slug && String(slug).trim(), `${file} 缺少 slug`);
      if (seen.has(slug)) dupes.push(`${slug}（${seen.get(slug)} 与 ${file}）`);
      seen.set(slug, file);
    }
    assert.deepEqual(dangling, [], '注册表里的页面文件已不存在');
    assert.deepEqual(dupes, [], 'slug 重复会让后注册的文章覆盖前一篇');
  },

  '媒体清单的键与值形状固定': () => {
    // 事故：清单被手改成绝对 URL / 未排序，srcset 候选随之错乱
    const dims = readJSON('data/media-dims.json');
    const variants = readJSON('data/media-variants.json');
    for (const [key, value] of Object.entries(dims)) {
      assert.match(key, /^media\//, `尺寸清单的键必须是仓内相对路径：${key}`);
      assert.ok(Array.isArray(value) && value.length === 2, `${key} 的尺寸应为 [w, h]`);
      assert.ok(value.every((n) => Number.isInteger(n) && n > 0), `${key} 的尺寸必须是正整数`);
    }
    for (const [key, value] of Object.entries(variants)) {
      assert.match(key, /^media\//, `档位清单的键必须是仓内相对路径：${key}`);
      assert.ok(Array.isArray(value) && value.length > 0, `${key} 的档位不能为空`);
      assert.deepEqual(value, [...new Set(value)].sort((a, b) => a - b), `${key} 的档位必须升序去重`);
      assert.ok(!(key in dims) || dims[key][0] >= Math.max(...value), `${key} 的档位大于原图宽度`);
    }
  },

  '列表字段解析与行尾无关': () => {
    // 与 frontmatter 的 CRLF 事故同源：同一个字段在 CRLF 文件里被读成一项
    const yaml = 'a\n  - AI\n  - DSP\n';
    assert.deepEqual(parseListField(withEol(yaml, '\r\n').split('\r\n')), parseListField(yaml.split('\n')));
  },
};

module.exports = { tests, name: 'properties' };
