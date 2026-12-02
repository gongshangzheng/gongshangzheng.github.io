# gongshangzheng.github.io

A minimalist blog built with pure HTML, CSS, and JavaScript. No frameworks.

## Quick Start

```bash
npm install
node build.js
npm test
npm run serve
```

## Features

- 🌓 Dark/Light mode
- 🎵 Background audio support (`audio_src` frontmatter)
- 📱 Responsive design & automated image variants

## Deployment

Push to `main` on GitHub and GitHub Actions will auto-build, test, and deploy to GitHub Pages.

## Audio

Add background music via frontmatter:

```yaml
audio_src: "media/audio/song.mp3"
```

Or embed native HTML audio:

```html
<audio controls src="media/audio/song.mp3"></audio>
```