// Dark-mode toggle, hamburger menu, back-to-top button, fade-in reveal, Prism highlight.
// Extracted from dark-mode.js as part of the runtime/* split.

// Dark mode toggle — Hugo blog style
(function() {
  var html = document.documentElement;
  var toggleBtn = document.getElementById('theme-toggle');
  var themeIcon = document.getElementById('theme-icon');

  var svgThemeCache = Object.create(null);

  function syncThemedSvgs() {
    if (typeof fetch !== 'function' || typeof Blob !== 'function' || typeof URL === 'undefined' || !URL.createObjectURL) {
      return;
    }
    var mode = html.classList.contains('dark') ? 'dark' : 'light';
    var imgs = document.querySelectorAll('img');
    for (var i = 0; i < imgs.length; i++) {
      (function(img) {
        var orig = img.getAttribute('data-svg-orig-src');
        if (!orig) {
          var rawSrc = img.getAttribute('src') || '';
          if (!/\.svg(?:[?#]|$)/i.test(rawSrc)) return;
          orig = img.src || rawSrc;
          img.setAttribute('data-svg-orig-src', orig);
        }
        var entry = svgThemeCache[orig];
        if (!entry) {
          entry = {
            raw: fetch(orig).then(function(res) {
              return res.ok ? res.text() : '';
            }).catch(function() { return ''; }),
            light: null,
            dark: null
          };
          svgThemeCache[orig] = entry;
        }
        entry.raw.then(function(svgText) {
          if (!svgText || !/color-scheme\s*:\s*light\s+dark/i.test(svgText)) return;
          var currentMode = html.classList.contains('dark') ? 'dark' : 'light';
          if (!entry[currentMode]) {
            var patched = svgText.replace(/color-scheme\s*:\s*light\s+dark/gi, 'color-scheme: ' + currentMode);
            entry[currentMode] = URL.createObjectURL(new Blob([patched], { type: 'image/svg+xml;charset=utf-8' }));
          }
          if (img.src !== entry[currentMode]) {
            img.src = entry[currentMode];
          }
        });
      })(imgs[i]);
    }
  }

  function updateIcon() {
    var isDark = html.classList.contains('dark');
    if (themeIcon) {
      themeIcon.textContent = isDark ? '☀️' : '🌙';
    }
  }

  function toggleTheme() {
    html.classList.toggle('dark');
    updateIcon();
    syncThemedSvgs();
    localStorage.setItem('theme', html.classList.contains('dark') ? 'dark' : 'light');
  }

  function loadTheme() {
    var saved = localStorage.getItem('theme');
    if (saved === 'light') {
      html.classList.remove('dark');
    } else if (saved === 'dark') {
      html.classList.add('dark');
    }
    updateIcon();
  }

  // Load theme immediately
  loadTheme();

  // Bind toggle button
  if (toggleBtn) {
    toggleBtn.addEventListener('click', toggleTheme);
  }

  // Auto-detect system preference on first visit
  if (!localStorage.getItem('theme')) {
    if (window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches) {
      html.classList.remove('dark');
      updateIcon();
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', syncThemedSvgs);
  } else {
    syncThemedSvgs();
  }

  // Hamburger menu toggle
  var hamburger = document.getElementById('nav-hamburger');
  var navLinks = document.getElementById('nav-links');
  if (hamburger && navLinks) {
    hamburger.addEventListener('click', function() {
      navLinks.classList.toggle('is-open');
    });
    // Close on outside click
    document.addEventListener('click', function(e) {
      if (!hamburger.contains(e.target) && !navLinks.contains(e.target)) {
        navLinks.classList.remove('is-open');
      }
    });
    // Close on link click
    navLinks.addEventListener('click', function(e) {
      if (e.target.tagName === 'A') navLinks.classList.remove('is-open');
    });
  }

  // Back-to-top button
  var backBtn = document.getElementById('back-to-top');
  if (backBtn) {
    window.addEventListener('scroll', function() {
      if (window.pageYOffset > 400) {
        backBtn.classList.add('is-visible');
      } else {
        backBtn.classList.remove('is-visible');
      }
    });
    backBtn.addEventListener('click', function() {
      window.scrollTo({ top: 0, behavior: 'smooth' });
    });
  }

  // Fade-in animation
  var fadeEls = Array.prototype.slice.call(document.querySelectorAll('.fade-in'));
  function revealVisibleNow() {
    fadeEls.forEach(function(el) {
      if (el.classList.contains('visible')) return;
      var rect = el.getBoundingClientRect();
      var vh = window.innerHeight || document.documentElement.clientHeight;
      var vw = window.innerWidth || document.documentElement.clientWidth;
      var verticallyVisible = rect.top < vh * 0.98 && rect.bottom > vh * 0.02;
      var horizontallyVisible = rect.left < vw && rect.right > 0;
      if (verticallyVisible && horizontallyVisible) el.classList.add('visible');
    });
  }

  if ('IntersectionObserver' in window) {
    var observer = new IntersectionObserver(function(entries) {
      entries.forEach(function(entry) {
        if (entry.isIntersecting || entry.intersectionRatio > 0) {
          entry.target.classList.add('visible');
          observer.unobserve(entry.target);
        }
      });
    }, { threshold: 0, rootMargin: '0px 0px -8% 0px' });
    fadeEls.forEach(function(el) { observer.observe(el); });
    revealVisibleNow();
    window.addEventListener('load', revealVisibleNow, { once: true });
    window.addEventListener('resize', revealVisibleNow);
    window.addEventListener('scroll', revealVisibleNow, { passive: true });
  } else {
    fadeEls.forEach(function(el) { el.classList.add('visible'); });
  }
})();

// Trigger Prism.js code highlighting (was a bare line in dark-mode.js)
if (window.Prism) Prism.highlightAll();
