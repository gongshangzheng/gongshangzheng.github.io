const assert = require('assert');
const { numberFiguresAndTables, numberSections } = require('../lib/numbering');

module.exports = {
  name: 'numbering',
  tests: {
    'numbers figures and tables by container order and resolves forward references'() {
      const out = numberFiguresAndTables(
        '<p>先看{{fig:second}}和{{tab:results}}，再看{{fig:first}}。</p>' +
        '<div class="photo" id="fig-first"><div class="cap">{{fig:first}} 第一图</div></div>' +
        '<div class="photo" id="fig-second"><div class="cap">{{fig:second}} 第二图</div></div>' +
        '<div class="table-wrap" id="tab-results"><table><thead><tr><th>结果（{{tab:results}}）</th></tr></thead></table></div>'
      );
      assert(out.includes('<p>先看图 2和表 1，再看图 1。</p>'));
      assert(out.includes('<div class="cap">图 1 第一图</div>'));
      assert(out.includes('<div class="cap">图 2 第二图</div>'));
      assert(out.includes('结果（表 1）'));
    },

    'supports data attributes and placeholder-declared keys'() {
      const out = numberFiguresAndTables(
        '<div class="photo" data-fig-id="hero"><div class="cap">{{fig:hero}} 首图</div></div>' +
        '<div class="photo"><div class="cap">{{fig:implicit}} 隐式声明</div></div>' +
        '<div class="table-wrap"><table><thead><tr><th>{{tab:implicit}} 表</th></tr></thead></table></div>'
      );
      assert(out.includes('图 1 首图'));
      assert(out.includes('图 2 隐式声明'));
      assert(out.includes('表 1 表'));
    },

    'leaves placeholders inside pre/code/script untouched'() {
      const out = numberFiguresAndTables(
        '<pre>{{fig:first}}</pre><p>见 {{fig:first}}。</p>' +
        '<div class="photo" id="fig-first"><div class="cap">{{fig:first}} 图</div></div>' +
        '<code>{{fig:first}}</code>'
      );
      assert(out.includes('<pre>{{fig:first}}</pre>'));
      assert(out.includes('<code>{{fig:first}}</code>'));
      assert(out.includes('<p>见 图 1。</p>'));
      assert(out.includes('图 1 图'));
    },

    'supports table caption paragraphs after the table container'() {
      const out = numberFiguresAndTables(
        '<p>见{{tab:facts}}。</p>' +
        '<div class="table-wrap" id="tab-facts"><table><thead><tr><th>项目</th><th>说明</th></tr></thead></table></div>\n' +
        '<p><em>{{tab:facts}}：指标事实对照。</em></p>'
      );
      assert(out.includes('<p>见表 1。</p>'));
      assert(out.includes('<p><em>表 1：指标事实对照。</em></p>'));
    },

    'does not touch pages without placeholders'() {
      const html = '<div class="photo" id="fig-old"><div class="cap">图 9 手动编号</div></div>';
      assert.strictEqual(numberFiguresAndTables(html), html);
    },

    'rejects duplicate keys, missing caption placeholders, and unknown references'() {
      assert.throws(() => numberFiguresAndTables(
        '<div class="photo" id="fig-a"><div class="cap">{{fig:a}} A</div></div>' +
        '<div class="photo" id="fig-a"><div class="cap">{{fig:a}} B</div></div>'
      ), /重复/);
      assert.throws(() => numberFiguresAndTables(
        '<p>见{{fig:a}}</p><div class="photo" id="fig-a"><div class="cap">图 1 A</div></div>'
      ), /没有使用/);
      assert.throws(() => numberFiguresAndTables(
        '<p>{{fig:missing}}</p><div class="photo" id="fig-a"><div class="cap">{{fig:a}} A</div></div>'
      ), /不存在的/);
    },

    'numberSections is a no-op without opt-in placeholder or data-auto-sec'() {
      const html =
        '<section class="ch"><h2>7. 手动章节</h2><h3>7.4.1 旧编号</h3></section>' +
        '<code>{{sec:ignored}}</code>';
      assert.strictEqual(numberSections(html), html);
    },

    'numberSections numbers h2/h3/h4 sequentially and skips non-chapter/sources/footnotes'() {
      const out = numberSections(
        '<div data-auto-sec>' +
        '<section class="intro"><h2>前言</h2></section>' +
        '<section class="ch">' +
          '<h2>引论</h2>' +
          '<h3>背景</h3>' +
          '<h4>细节</h4>' +
          '<div class="sources"><h3>参考资料</h3></div>' +
        '</section>' +
        '<section class="ch">' +
          '<h2>8. 架构</h2>' +
          '<h3>7.4 历史模块</h3>' +
          '<h4>7.4.1 动作解码</h4>' +
          '<section class="footnotes"><h3>脚注</h3></section>' +
        '</section>' +
        '</div>'
      );
      assert(out.includes('<h2>前言</h2>'));
      assert(out.includes('<h2>1. 引论</h2>'));
      assert(out.includes('<h3>1.1 背景</h3>'));
      assert(out.includes('<h4>1.1.1 细节</h4>'));
      assert(out.includes('<div class="sources"><h3>参考资料</h3></div>'));
      assert(out.includes('<h2>2. 架构</h2>'));
      assert(out.includes('<h3>2.1 历史模块</h3>'));
      assert(out.includes('<h4>2.1.1 动作解码</h4>'));
      assert(out.includes('<section class="footnotes"><h3>脚注</h3></section>'));
    },

    'numberSections resolves forward/backward refs and preserves inner anchor spans'() {
      const out = numberSections(
        '<p>先见{{sec:decoder}}与{{sec:arch}}。</p>' +
        '<section class="ch">' +
          '<h2 id="sec-intro">引论</h2>' +
        '</section>' +
        '<section class="ch">' +
          '<h2 id="arch">架构</h2>' +
          '<h3>总览</h3>' +
          '<h4><span id="decoder"></span>7.4.1 动作解码</h4>' +
          '<p>回看{{sec:intro}}，再看{{sec:decoder}}。</p>' +
        '</section>' +
        '<pre>{{sec:decoder}}</pre>'
      );
      assert(out.includes('<p>先见第 2.1.1 节与第 2 章。</p>'));
      assert(out.includes('<h2 id="sec-intro">1. 引论</h2>'));
      assert(out.includes('<h2 id="arch">2. 架构</h2>'));
      assert(out.includes('<h3>2.1 总览</h3>'));
      assert(out.includes('<h4><span id="decoder"></span>2.1.1 动作解码</h4>'));
      assert(out.includes('<p>回看第 1 章，再看第 2.1.1 节。</p>'));
      assert(out.includes('<pre>{{sec:decoder}}</pre>'));
    },

    'numberSections rejects duplicate keys and unknown references'() {
      assert.throws(() => numberSections(
        '<section class="ch"><h2 id="dup">一</h2><h3 data-sec-id="dup">二</h3></section>' +
        '<p>{{sec:dup}}</p>'
      ), /重复/);
      assert.throws(() => numberSections(
        '<section class="ch"><h2 id="one">一</h2></section>' +
        '<p>{{sec:missing}}</p>'
      ), /不存在的/);
    },
  },
};
