const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { scanReferencedMedia } = require('../lib/media-images');

const tests = {
  'scanReferencedMedia: keeps local documents used only by shortcodes': () => {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'blog-media-refs-'));
    try {
      const pages = path.join(root, 'src', 'pages');
      fs.mkdirSync(pages, { recursive: true });
      fs.writeFileSync(path.join(pages, 'lesson.html'), `
{{< docpage "pdf/线性代数/2.1.pdf" page=1 >}}
{{< docref "/media/pdf/线性代数/1.1.pdf" page=2 >}}
{{< docref "./media/pdf/课件目录/第 一 讲.pptx" >}}
{{< docpage "https://example.com/media/remote.pdf" page=1 >}}
{{< docpage "//example.com/media/remote.pdf" page=1 >}}
{{< docpage "/other/folder/file.pdf" >}}
{{< docpage "chapter.html" >}}
<!-- {{< docpage "pdf/example.pdf" page=1 >}} -->
<img src="media/images/diagram.webp" alt="">
`);
      fs.writeFileSync(path.join(pages, 'review.md'), '{{< docpages "media/pdf/线性代数/1.2.pdf" pages="2,4-6" >}}');
      assert.deepEqual([...scanReferencedMedia(root)].sort(), [
        'media/images/diagram.webp',
        'media/pdf/线性代数/1.1.pdf',
        'media/pdf/线性代数/1.2.pdf',
        'media/pdf/线性代数/2.1.pdf',
        'media/pdf/课件目录/第 一 讲.pptx',
      ].sort());
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },
};

module.exports = { tests, name: 'media-images' };
