(() => {
  'use strict';

  for (const demo of document.querySelectorAll('[data-threejs-demo]')) {
    const button = demo.querySelector('button');
    const panel = document.getElementById(button.getAttribute('aria-controls'));
    const url = new URL(demo.dataset.threejsDemo, document.baseURI);
    if (url.origin !== location.origin) throw new Error('The 3D demo must be hosted on this site');

    button.addEventListener('click', () => {
      const frame = document.createElement('iframe');
      frame.title = '单位立方体的三维线性变换';
      frame.src = url.href;
      frame.width = '100%';
      frame.height = '480';
      frame.style.cssText = 'display:block;border:0;margin-block-start:.5rem';
      panel.append(frame);
      panel.hidden = false;
      button.setAttribute('aria-expanded', 'true');
      button.setAttribute('aria-disabled', 'true');
      button.textContent = '3D 演示已打开';
    }, { once: true });
    button.hidden = false;
  }
})();
