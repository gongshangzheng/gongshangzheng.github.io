/* drawio-init — interactive .drawio.svg / .drawio viewer with static fallback.
   Registry entry "drawio-viewer" (config.json shortcode_deps) injects this file
   plus the vendored viewer-static.min.js (assets/js/drawio-viewer/, kept in
   sync by scripts/vendor-drawio-viewer.js) only into pages that contain
   data-drawio=. The viewer is served with a blocking <script> tag before this
   file, so window.GraphViewer is normally defined immediately; the poll below
   only covers the degraded case where the vendored file failed to load.

   The container gets a child div.mxgraph[data-mxgraph] whose config points at
   the diagram URL ({url: …}); the viewer fetches and parses it (.drawio XML,
   .drawio.svg with embedded content, or plain .svg XML — Editor.extractGraphModel
   handles all three). If the CDN or its API is unavailable, the element falls
   back to a plain <img> pointing at the same URL (or data-drawio-fallback), so
   the page still shows the diagram offline. */
(() => {
  'use strict';

  for (const el of document.querySelectorAll('[data-drawio]')) {
    const url = el.dataset.drawio;
    const fallbackSrc = el.dataset.drawioFallback || url;

    const renderFallback = () => {
      const img = document.createElement('img');
      img.src = fallbackSrc;
      img.alt = el.dataset.drawioAlt || 'diagram';
      img.loading = 'lazy';
      img.style.cssText = 'display:block;max-width:100%;height:auto';
      el.replaceChildren(img);
    };

    const renderInteractive = () => {
      const holder = document.createElement('div');
      holder.className = 'mxgraph';
      holder.setAttribute('data-mxgraph', JSON.stringify({ url, toolbar: 'pages zoom', 'auto-fit': true }));
      holder.style.maxWidth = '100%';
      el.replaceChildren(holder);
      try {
        window.GraphViewer.createViewerForElement(holder);
      } catch (err) {
        // Sync failure (e.g. file has no embedded diagram XML) → static image.
        renderFallback();
        return;
      }
      // URL configs fail asynchronously (fetch error, remote 404): if no graph
      // has rendered after 10s, fall back to the static image.
      let polls = 0;
      const check = setInterval(() => {
        polls++;
        if (holder.querySelector('svg, canvas')) clearInterval(check);
        else if (polls > 100) { clearInterval(check); renderFallback(); }
      }, 100);
    };

    // viewer-static.min.js is injected with a plain (blocking) <script> tag by
    // the dep registry (a blocked or missing file still fires load on this
    // script) — so poll briefly for the API before giving up.
    let tries = 0;
    const timer = setInterval(() => {
      tries++;
      if (window.GraphViewer && typeof window.GraphViewer.processElements === 'function') {
        clearInterval(timer);
        renderInteractive();
      } else if (tries > 40) {
        clearInterval(timer);
        renderFallback();
      }
    }, 100);
  }
})();
