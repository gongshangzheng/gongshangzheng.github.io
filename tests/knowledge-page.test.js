const assert = require('assert');
const { renderKnowledgeContent, safeExternalUrl } = require('../lib/generators/knowledge-page');

const tests = {
  'knowledge-page: safeExternalUrl allows http/https only': () => {
    assert.equal(safeExternalUrl('https://arxiv.org/abs/2501.00001'), 'https://arxiv.org/abs/2501.00001');
    assert.equal(safeExternalUrl('http://example.org'), 'http://example.org');
    assert.equal(safeExternalUrl('javascript:alert(1)'), '');
    assert.equal(safeExternalUrl('/Users/secret/file.pdf'), '');
  },

  'knowledge-page: renders empty state when manifest has zero items': () => {
    const html = renderKnowledgeContent(
      { items: [], generated_at: '2026-11-24T10:00:00Z' },
      { title: '知识库', description: '公开资料索引', kb_names: ['论文库'], tags: ['public'] }
    );
    assert.ok(html.includes('<h1 class="knowledge-title">知识库</h1>'));
    assert.ok(html.includes('当前暂无已公开条目'));
    assert.ok(html.includes('<code>public</code>'));
    assert.ok(!html.includes('knowledge-search'));
  },

  'knowledge-page: renders cards, escapes HTML, and builds KB/tag filters': () => {
    const html = renderKnowledgeContent(
      {
        generated_at: '2026-11-24T10:00:00Z',
        items: [
          {
            id: 'k1',
            title: 'Paper <Alpha>',
            kb_name: '论文库',
            file_type: 'pdf',
            tags: ['public', 'project:digital-human'],
            description: 'Safe & clean summary',
            source_url: 'https://arxiv.org/abs/2501.00001',
            updated_at: '2026-11-24T09:00:00Z',
          },
          {
            id: 'k2',
            title: 'Web Note',
            kb_name: '技术网页',
            file_type: 'url',
            tags: ['public', 'architecture'],
            excerpt: 'Architecture notes',
            source_url: 'javascript:evil()',
            updated_at: '2026-11-23T08:00:00Z',
          },
        ],
      },
      { title: '知识库', kb_names: ['论文库', '技术网页'], tags: ['public'] }
    );
    assert.ok(html.includes('Paper &lt;Alpha&gt;'));
    assert.ok(html.includes('Safe &amp; clean summary'));
    assert.ok(html.includes('data-filter-kb="论文库"'));
    assert.ok(html.includes('data-filter-tag="project:digital-human"'));
    assert.ok(html.includes('https://arxiv.org/abs/2501.00001'));
    assert.ok(!html.includes('javascript:evil()'));
  },
};

module.exports = { tests, name: 'knowledge-page' };
