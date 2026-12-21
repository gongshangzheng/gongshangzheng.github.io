(function () {
  const root = document.querySelector('#main-wrapper .wrap');
  const toc = document.getElementById('toc-nav');
  if (!root || !toc) return;

  const sections = new Map();
  const firstIn = new Map();
  const outline = [];
  for (const link of toc.querySelectorAll('a[data-level][href^="#"]')) {
    const heading = document.getElementById(link.getAttribute('href').slice(1));
    if (!heading || !root.contains(heading) || !heading.hasAttribute('data-collapsible')) continue;
    const level = Number(link.dataset.level);
    while (outline.length && outline.at(-1).level >= level) outline.pop();
    const parent = outline.at(-1);
    const section = { heading, level, parent, hasContent: false, hasChildren: false, button: null };
    if (parent) parent.hasChildren = true;
    sections.set(heading, section);
    outline.push(section);
    for (let el = heading.parentElement; el !== root && !firstIn.has(el); el = el.parentElement) {
      firstIn.set(el, section);
    }
  }
  if (!sections.size) return;

  const owners = new Map();
  function assign(container, current) {
    const first = firstIn.get(container);
    for (let i = 0; i < container.childNodes.length; i++) {
      let node = container.childNodes[i];
      const lead = first && !(current && container.contains(current.heading));
      if (node.nodeType === Node.TEXT_NODE && node.textContent.trim() && (lead || current)) {
        const span = document.createElement('span');
        node.replaceWith(span);
        span.append(node);
        node = span;
      }
      if (node.nodeType !== Node.ELEMENT_NODE) continue;
      if (node.matches('.article-footer, .article-meta, .paper-info, .post-nav, .site-footer, .comments, hr:has(+ .article-footer)')) continue;
      if (sections.has(node)) {
        current = sections.get(node);
        if (current.parent) owners.set(node, current.parent);
      } else if (firstIn.has(node)) {
        const last = assign(node, current);
        let ancestor = last;
        while (ancestor && ancestor !== current) ancestor = ancestor.parent;
        if (!ancestor) current = last;
      } else if (lead) {
        if (first.parent) owners.set(node, first.parent);
      } else if (current) {
        owners.set(node, current);
        current.hasContent = true;
      }
    }
    return current;
  }
  assign(root, undefined);

  function collapsed(section) {
    return section.button?.getAttribute('aria-expanded') === 'false';
  }

  function showContent() {
    for (const [el, owner] of owners) {
      let section = owner;
      while (section && !collapsed(section)) section = section.parent;
      el.classList.toggle('heading-collapse-hidden', Boolean(section));
    }
  }

  function setExpanded(section, expanded) {
    section.button.setAttribute('aria-expanded', String(expanded));
    section.heading.classList.toggle('heading-is-collapsed', !expanded);
    section.button.setAttribute('aria-label', `${expanded ? '折叠' : '展开'}「${section.title}」`);
  }

  for (const section of sections.values()) {
    if (section.heading.dataset.collapsible !== 'true' || (!section.hasContent && !section.hasChildren)) continue;
    section.title = section.heading.textContent.trim();
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'heading-collapse-trigger';
    button.innerHTML = '<span class="heading-collapse-glyph" aria-hidden="true"></span>';
    section.heading.prepend(button);
    section.button = button;
    section.heading.classList.add('heading-collapsible');
    setExpanded(section, section.heading.dataset.collapsed !== 'true');
    button.addEventListener('click', () => {
      setExpanded(section, collapsed(section));
      showContent();
    });
  }
  showContent();

  function reveal(hash) {
    if (!hash || hash === '#') return;
    const fragment = hash.slice(1);
    let id = fragment;
    try { id = decodeURIComponent(fragment); } catch (error) { if (!(error instanceof URIError)) throw error; }
    const target = document.getElementById(id);
    if (!target || !root.contains(target)) return;
    let changed = false;
    for (let node = target; node && node !== root; node = node.parentElement) {
      for (let section = owners.get(node); section; section = section.parent) {
        if (!collapsed(section)) continue;
        setExpanded(section, true);
        changed = true;
      }
    }
    if (changed) showContent();
    return { target, changed };
  }

  function revealLocation() {
    const result = reveal(location.hash);
    if (result?.changed) result.target.scrollIntoView();
  }
  revealLocation();
  window.addEventListener('hashchange', revealLocation);
  document.addEventListener('click', (event) => {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    const link = event.target.closest('a[href]');
    if (!link || link.hasAttribute('download') || (link.target && link.target !== '_self')) return;
    const href = link.getAttribute('href');
    if (href.startsWith('#')) {
      const result = reveal(href);
      if (result?.target && !link.closest('#toc-nav, #mobile-toc-nav') &&
          (link.origin !== location.origin || link.pathname !== location.pathname || link.search !== location.search)) {
        event.preventDefault();
        if (location.hash !== href) history.pushState(null, '', location.pathname + location.search + href);
        result.target.scrollIntoView();
      }
    } else if (link.origin === location.origin && link.pathname === location.pathname && link.search === location.search) {
      reveal(link.hash);
    }
  }, true);
})();
