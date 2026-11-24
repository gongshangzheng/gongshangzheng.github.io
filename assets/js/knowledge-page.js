/* Interactive client-side filter for /knowledge/index.html. */
(function () {
  var root = document.getElementById('knowledge-hub');
  if (!root) return;

  var searchInput = document.getElementById('knowledge-search');
  var countEl = document.getElementById('knowledge-visible-count');
  var emptyFiltered = document.getElementById('knowledge-filtered-empty');
  var cards = Array.prototype.slice.call(root.querySelectorAll('.knowledge-card'));
  var kbButtons = Array.prototype.slice.call(root.querySelectorAll('[data-filter-kb]'));
  var tagButtons = Array.prototype.slice.call(root.querySelectorAll('[data-filter-tag]'));

  if (!cards.length) return;

  var activeKb = 'all';
  var activeTag = 'all';
  var activeQuery = '';

  function setPressed(buttons, keyAttr, value) {
    buttons.forEach(function (btn) {
      var match = btn.getAttribute(keyAttr) === value;
      btn.classList.toggle('is-active', match);
      btn.setAttribute('aria-pressed', match ? 'true' : 'false');
    });
  }

  function applyFilters() {
    var shown = 0;
    var q = activeQuery.trim().toLowerCase();
    cards.forEach(function (card) {
      var kb = card.getAttribute('data-kb') || '';
      var tagsRaw = card.getAttribute('data-tags') || '';
      var tags = tagsRaw ? tagsRaw.split('\x1f') : [];
      var hay = (card.getAttribute('data-search') || '').toLowerCase();

      var kbOk = activeKb === 'all' || kb === activeKb;
      var tagOk = activeTag === 'all' || tags.indexOf(activeTag) >= 0;
      var qOk = !q || hay.indexOf(q) >= 0;
      var visible = kbOk && tagOk && qOk;
      card.hidden = !visible;
      if (visible) shown++;
    });

    if (countEl) {
      countEl.textContent = '显示 ' + shown + ' / ' + cards.length + ' 条';
    }
    if (emptyFiltered) {
      emptyFiltered.hidden = shown > 0;
    }
  }

  kbButtons.forEach(function (btn) {
    btn.addEventListener('click', function () {
      activeKb = btn.getAttribute('data-filter-kb') || 'all';
      setPressed(kbButtons, 'data-filter-kb', activeKb);
      applyFilters();
    });
  });

  tagButtons.forEach(function (btn) {
    btn.addEventListener('click', function () {
      activeTag = btn.getAttribute('data-filter-tag') || 'all';
      setPressed(tagButtons, 'data-filter-tag', activeTag);
      applyFilters();
    });
  });

  if (searchInput) {
    searchInput.addEventListener('input', function () {
      activeQuery = searchInput.value || '';
      applyFilters();
    });
  }

  applyFilters();
})();
