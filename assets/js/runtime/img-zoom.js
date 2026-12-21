// Click-to-zoom overlay for article images and inline SVG figures.

// Any image inside the article body (or inline SVG diagram inside .photo) opens
// a full-viewport overlay on click. Elements wrapped in <a> keep their link
// behaviour: the author already chose what a click on that element means.
(function () {
  var SELECTOR = '.main-content img, .wrap img';
  var SVG_SELECTOR = '.main-content .photo svg, .wrap .photo svg';
  var root = document.documentElement;
  var overlay = null;
  var closeButton = null;
  var zoomedEl = null;
  var currentObjectUrl = null;

  function revokeObjectUrl() {
    if (!currentObjectUrl) return;
    URL.revokeObjectURL(currentObjectUrl);
    currentObjectUrl = null;
  }

  function isSvg(el) {
    return el.tagName && el.tagName.toLowerCase() === 'svg';
  }

  function isIconSvg(svg) {
    if (svg.getAttribute('aria-hidden') === 'true' || svg.classList.contains('icon')) {
      return true;
    }
    var viewBox = svg.getAttribute('viewBox');
    if (viewBox) {
      var parts = viewBox.trim().split(/[\s,]+/);
      if (parts.length === 4) {
        var vbWidth = Number(parts[2]);
        var vbHeight = Number(parts[3]);
        if (vbWidth > 0 && vbHeight > 0 && vbWidth <= 48 && vbHeight <= 48) {
          return true;
        }
      }
    }
    var width = parseFloat(svg.getAttribute('width'));
    var height = parseFloat(svg.getAttribute('height'));
    return width > 0 && height > 0 && width <= 48 && height <= 48;
  }

  function getLabel(el) {
    if (!isSvg(el)) return el.alt || '';
    var ariaLabel = el.getAttribute('aria-label');
    if (ariaLabel && ariaLabel.trim()) return ariaLabel.trim();
    var photo = el.closest('.photo');
    if (photo) {
      var cap = photo.querySelector('.cap');
      if (!cap && photo.nextElementSibling && photo.nextElementSibling.classList.contains('cap')) {
        cap = photo.nextElementSibling;
      }
      if (cap && cap.textContent.trim()) return cap.textContent.trim();
    }
    var figure = el.closest('figure');
    if (figure) {
      var figcaption = figure.querySelector('figcaption');
      if (figcaption && figcaption.textContent.trim()) return figcaption.textContent.trim();
    }
    return '';
  }

  function svgToObjectUrl(svg) {
    var clone = svg.cloneNode(true);
    if (!clone.getAttribute('xmlns')) {
      clone.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
    }
    var viewBox = clone.getAttribute('viewBox');
    if (viewBox && (!clone.getAttribute('width') || !clone.getAttribute('height'))) {
      var parts = viewBox.trim().split(/[\s,]+/);
      if (parts.length === 4) {
        if (!clone.getAttribute('width') && Number(parts[2]) > 0) {
          clone.setAttribute('width', parts[2]);
        }
        if (!clone.getAttribute('height') && Number(parts[3]) > 0) {
          clone.setAttribute('height', parts[3]);
        }
      }
    }
    var serialized = new XMLSerializer().serializeToString(clone);
    var blob = new Blob([serialized], { type: 'image/svg+xml;charset=utf-8' });
    return URL.createObjectURL(blob);
  }

  function close() {
    if (!overlay || overlay.hidden) return;
    overlay.hidden = true;
    if (currentObjectUrl) {
      var picture = overlay.querySelector('img');
      if (picture && picture.removeAttribute) picture.removeAttribute('src');
    }
    revokeObjectUrl();
    document.body.style.overflow = '';
    root.classList.remove('img-zoom-open');
    var restore = zoomedEl;
    zoomedEl = null;
    if (restore) restore.focus();
  }

  function buildOverlay() {
    overlay = document.createElement('div');
    overlay.className = 'img-zoom';
    overlay.hidden = true;
    overlay.setAttribute('role', 'dialog');
    overlay.setAttribute('aria-modal', 'true');
    overlay.setAttribute('aria-label', '放大图片');
    overlay.addEventListener('click', close);

    var picture = document.createElement('img');
    picture.className = 'img-zoom__img';
    overlay.appendChild(picture);

    closeButton = document.createElement('button');
    closeButton.type = 'button';
    closeButton.className = 'img-zoom__close';
    closeButton.setAttribute('aria-label', '关闭');
    closeButton.textContent = '×';
    overlay.appendChild(closeButton);

    document.body.appendChild(overlay);
    document.addEventListener('keydown', function (event) {
      if (event.key === 'Escape') close();
    });
  }

  function open(el) {
    if (!overlay) buildOverlay();
    var picture = overlay.querySelector('img');
    revokeObjectUrl();
    if (isSvg(el)) {
      currentObjectUrl = svgToObjectUrl(el);
      picture.src = currentObjectUrl;
    } else {
      picture.src = el.currentSrc || el.src;
    }
    picture.alt = getLabel(el);
    overlay.hidden = false;
    document.body.style.overflow = 'hidden';
    root.classList.add('img-zoom-open');
    zoomedEl = el;
    closeButton.focus();
  }

  function bind(el) {
    if (el.closest('a') || el.closest('.img-zoom') || el.classList.contains('img-zoom__img')) return;
    if (isSvg(el) && isIconSvg(el)) return;
    el.classList.add('is-zoomable');
    el.setAttribute('role', 'button');
    el.setAttribute('tabindex', '0');
    if (!el.getAttribute('aria-label')) {
      var label = getLabel(el);
      el.setAttribute('aria-label', label ? '放大：' + label : '放大图片');
    }
    el.addEventListener('click', function () {
      open(el);
    });
    el.addEventListener('keydown', function (event) {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      open(el);
    });
  }

  function enhance() {
    document.querySelectorAll(SELECTOR).forEach(bind);
    document.querySelectorAll(SVG_SELECTOR).forEach(bind);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', enhance);
  } else {
    enhance();
  }
})();
