/* Mermaid init — dual-render approach.
   Use mermaid.render() per diagram to control theme. */

(function () {
  var VARS = {
    light: { primaryColor: '#f0ece6', primaryTextColor: '#2c2418',
             primaryBorderColor: '#d4ccc0', lineColor: '#8b7355',
             secondaryColor: '#e8ddd0', tertiaryColor: '#f5e6c0',
             fontFamily: 'system-ui, sans-serif' },
    dark:  { primaryColor: '#2e2820', primaryTextColor: '#d8cfc2',
             primaryBorderColor: '#3d362c', lineColor: '#8b7355',
             secondaryColor: '#352e25', tertiaryColor: '#3d3020',
             fontFamily: 'system-ui, sans-serif' }
  };

  function cleanSvg(svg) {
    svg.querySelectorAll('g.label, rect.label-container').forEach(function (el) {
      el.removeAttribute('style');
    });
    svg.querySelectorAll('foreignObject div').forEach(function (d) {
      var s = d.getAttribute('style');
      if (!s || s.indexOf('!important') === -1) return;
      s = s.replace(/color:\s*rgb\([^)]+\)\s*!important;?/g, '');
      s = s.replace(/background:\s*[^;]+!important;?/g, '');
      s = s.replace(/;\s*;/g, ';').replace(/^\s*;|;\s*$/g, '').trim();
      if (s) d.setAttribute('style', s);
      else d.removeAttribute('style');
    });
  }

  async function initMermaid() {
    var pres = document.querySelectorAll('pre.mermaid');
    if (!pres.length) return;
    /* Pages shipping prerendered .mermaid-dual static SVG omit mermaid.min.js. */
    if (typeof mermaid === 'undefined') return;

    mermaid.initialize({ startOnLoad: false, securityLevel: 'loose' });

    /* Save sources: preserve <br> line breaks before stripping tags */
    var sources = [];
    pres.forEach(function (pre) {
      var tmp = document.createElement('div');
      tmp.innerHTML = pre.innerHTML.replace(/<br\s*\/?>/gi, '\n');
      sources.push(tmp.textContent);
    });

    /* Render light + dark for each diagram */
    for (var i = 0; i < pres.length; i++) {
      var src = sources[i];
      if (!src.trim()) continue;

      var c1 = null;
      var c2 = null;

      try {
        /* Light */
        mermaid.initialize({ startOnLoad: false, securityLevel: 'loose',
          theme: 'base', themeVariables: VARS.light });
        c1 = document.createElement('div');
        c1.style.cssText = 'position:absolute;left:-9999px';
        document.body.appendChild(c1);
        var r1 = await mermaid.render('mml-' + i, src, c1);
        var lightSvg = document.createElement('div');
        lightSvg.innerHTML = r1.svg;
        cleanSvg(lightSvg.firstElementChild);

        /* Dark */
        mermaid.initialize({ startOnLoad: false, securityLevel: 'loose',
          theme: 'base', themeVariables: VARS.dark });
        c2 = document.createElement('div');
        c2.style.cssText = 'position:absolute;left:-9999px';
        document.body.appendChild(c2);
        var r2 = await mermaid.render('mmd-' + i, src, c2);
        var darkSvg = document.createElement('div');
        darkSvg.innerHTML = r2.svg;
        cleanSvg(darkSvg.firstElementChild);

        /* Build dual container */
        var wrap = document.createElement('div');
        wrap.className = 'mermaid-dual';

        var lightDiv = document.createElement('div');
        lightDiv.className = 'mermaid-d';
        lightDiv.appendChild(lightSvg.firstElementChild);

        var darkDiv = document.createElement('div');
        darkDiv.className = 'mermaid-d mermaid-d--dark';
        darkDiv.appendChild(darkSvg.firstElementChild);

        wrap.appendChild(lightDiv);
        wrap.appendChild(darkDiv);
        pres[i].replaceWith(wrap);
      } catch (error) {
        console.error('Mermaid diagram ' + i + ' failed to render', error);
      } finally {
        [c1, c2].forEach(function (container) {
          if (container && container.parentNode) container.parentNode.removeChild(container);
        });
      }
    }
  }

  initMermaid();
})();
