import * as THREE from 'three';
import { OrbitControls } from '../vendor/three-0.187.0/OrbitControls.js';

const matrix = new THREE.Matrix3().set(1, 0.5, 0, 0, 1, 0, 0, 0, 1.5);
const corners = [[0, 0, 0], [1, 0, 0], [1, 1, 0], [0, 1, 0],
  [0, 0, 1], [1, 0, 1], [1, 1, 1], [0, 1, 1]];
const faces = [0, 2, 1, 0, 3, 2, 4, 5, 6, 4, 6, 7, 0, 1, 5, 0, 5, 4,
  3, 7, 6, 3, 6, 2, 0, 4, 7, 0, 7, 3, 1, 2, 6, 1, 6, 5];

function solid(transform, center, offset, color) {
  const vertices = corners.map(p => new THREE.Vector3(...p).applyMatrix3(transform));
  const geometry = new THREE.BufferGeometry();
  geometry.setAttribute('position', new THREE.Float32BufferAttribute(vertices.flatMap(p => p.toArray()), 3));
  geometry.setIndex(faces);
  geometry.computeVertexNormals();

  const shape = new THREE.Group();
  shape.add(new THREE.Mesh(geometry, new THREE.MeshBasicMaterial({ color, transparent: true, opacity: 0.23, depthWrite: false })));
  shape.add(new THREE.LineSegments(new THREE.EdgesGeometry(geometry), new THREE.LineBasicMaterial({ color })));
  // Compose the two objects in the view without changing the matrix A.
  shape.position.set(offset - center.x, -center.y, -center.z);
  return shape;
}

export function mount(container) {
  const scene = new THREE.Scene();
  const dark = document.documentElement.classList.contains('dark');
  scene.add(solid(new THREE.Matrix3(), new THREE.Vector3(0.5, 0.5, 0.5), -1.18, dark ? 0x91bdec : 0x326390));
  scene.add(solid(matrix, new THREE.Vector3(0.5, 0.5, 0.5).applyMatrix3(matrix), 1.18, dark ? 0xf0b676 : 0x8b4513));

  const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
  renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
  renderer.domElement.setAttribute('aria-label', '左侧是单位立方体，右侧是剪切并拉伸后的形状');
  renderer.domElement.setAttribute('role', 'img');
  container.append(renderer.domElement);

  const camera = new THREE.OrthographicCamera(-3, 3, 2, -2, 0.1, 50);
  camera.up.set(0, 0, 1);
  camera.position.set(2.3, -5.2, 3.6);
  const controls = new OrbitControls(camera, renderer.domElement);
  controls.enablePan = false;
  controls.enableZoom = false;
  controls.update();

  const render = () => renderer.render(scene, camera);
  function resize() {
    const { clientWidth: width, clientHeight: height } = container;
    if (!width || !height) return;
    const halfHeight = Math.max(1.35, 2.45 * height / width);
    const halfWidth = halfHeight * width / height;
    Object.assign(camera, { left: -halfWidth, right: halfWidth, top: halfHeight, bottom: -halfHeight });
    camera.updateProjectionMatrix();
    renderer.setSize(width, height, false);
    render();
  }
  controls.addEventListener('change', render);
  new ResizeObserver(resize).observe(container);
  resize();
}
