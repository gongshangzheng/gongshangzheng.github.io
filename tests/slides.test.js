const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { buildSlides } = require('../lib/slides');
module.exports = { name: 'Slides', tests: {
  'preserves standalone decks, assets and cleans deleted outputs'() {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'slides-test-'));
    try {
      const slides = path.join(root, 'src');
      const output = path.join(root, 'public');
      fs.mkdirSync(path.join(slides, 'talk'), { recursive: true });
      const file = path.join(slides, 'talk/deck.html');
      fs.writeFileSync(file, '---\ntitle: "Example"\n---\n<!DOCTYPE html><title>Deck</title><script>const x = "$&";</script>');
      fs.writeFileSync(path.join(slides, 'talk/image.svg'), '<svg/>');
      const paths = { slides, public: output, templates: path.join(__dirname, '../src/templates') };
      const context = data => ({ base_url: '/', nav: [], ...data });
      assert.equal(buildSlides(paths, context), 1);
      const shell = fs.readFileSync(path.join(output, 'slides/talk/deck.html'), 'utf8');
      assert(shell.includes('class="site-nav"'));
      assert(shell.includes('title="Example"'));
      assert(shell.includes('src="slides/_source/talk/deck.html"'));
      assert(shell.includes('allowfullscreen'));
      assert.equal(fs.readFileSync(path.join(output, 'slides/_source/talk/deck.html'), 'utf8'), '<!DOCTYPE html><title>Deck</title><script>const x = "$&";</script>');
      assert(fs.existsSync(path.join(output, 'slides/_source/talk/image.svg')));
      fs.unlinkSync(file);
      buildSlides(paths, context);
      assert(!fs.existsSync(path.join(output, 'slides/talk/deck.html')));
      assert(!fs.existsSync(path.join(output, 'slides/_source/talk/deck.html')));
    } finally { fs.rmSync(root, { recursive: true, force: true }); }
  }
}};
