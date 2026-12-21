# Slides

Place standalone HTML presentations here. Keep relative assets beside the HTML; nested directories are supported. Decks authored with the html-ppt skill keep the shared `assets/` directory beside the HTML. Files are published without article processing.

`src/slides/talk.html` becomes `/slides/talk.html`, with the site navigation and a fullscreen button. The original document is served inside an iframe at `/slides/_source/talk.html`. Fullscreen shows only the presentation; Escape restores the site navigation. Browser fullscreen support is required.

Optional YAML/TOML frontmatter may provide `title`; otherwise the HTML `<title>` or filename is used. Reserve `index.html` for the generated slides listing and `_source/` for original documents. The listing is available at `/slides/`. Slides are separate from article feeds and taxonomy.
