(() => {
  const stage = document.querySelector('.slides-stage');
  const frame = stage.querySelector('iframe');
  const button = stage.querySelector('button');
  const error = stage.querySelector('[role="status"]');
  const nav = document.querySelector('.site-nav');
  new ResizeObserver(() => {
    document.documentElement.style.setProperty('--slides-nav-height', nav.getBoundingClientRect().bottom + 'px');
  }).observe(nav);
  if (!stage.requestFullscreen || !document.fullscreenEnabled) {
    button.disabled = true;
    button.textContent = '此浏览器不支持全屏';
  }
  button.addEventListener('click', async () => {
    error.textContent = '';
    try {
      await stage.requestFullscreen();
      frame.focus();
    } catch (err) {
      error.textContent = '无法进入全屏：' + err.message;
    }
  });
  document.addEventListener('fullscreenchange', () => {
    if (!document.fullscreenElement) button.focus();
  });
})();
