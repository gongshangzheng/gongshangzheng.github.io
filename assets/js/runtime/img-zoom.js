// Click-to-zoom overlay for article images.

// Any image inside the article body opens a full-viewport overlay on click.
// Images wrapped in <a> keep their link behaviour: the author already chose
// what a click on that image means.
(function () {
  var SELECTOR = '.main-content img, .wrap img';
  var root = document.documentElement;
  var overlay = null;
  var closeButton = null;
  var zoomedImg = null;

  function close() {
    if (!overlay || overlay.hidden) return;
    overlay.hidden = true;
    document.body.style.overflow = '';
    root.classList.remove('img-zoom-open');
    var restore = zoomedImg;
    zoomedImg = null;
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

  function open(img) {
    if (!overlay) buildOverlay();
    var picture = overlay.querySelector('img');
    picture.src = img.currentSrc || img.src;
    picture.alt = img.alt || '';
    overlay.hidden = false;
    document.body.style.overflow = 'hidden';
    root.classList.add('img-zoom-open');
    zoomedImg = img;
    closeButton.focus();
  }

  function bind(img) {
    if (img.closest('a') || img.classList.contains('img-zoom__img')) return;
    img.classList.add('is-zoomable');
    img.setAttribute('role', 'button');
    img.setAttribute('tabindex', '0');
    if (!img.getAttribute('aria-label')) {
      img.setAttribute('aria-label', img.alt ? '放大：' + img.alt : '放大图片');
    }
    img.addEventListener('click', function () {
      open(img);
    });
    img.addEventListener('keydown', function (event) {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      open(img);
    });
  }

  function enhance() {
    document.querySelectorAll(SELECTOR).forEach(bind);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', enhance);
  } else {
    enhance();
  }
})();
