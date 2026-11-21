# Three.js 0.187.0

The pilot serves these files locally under the upstream MIT license (`LICENSE`). They come from the versioned npm release via jsDelivr. SHA-256 values below are for the files checked into this repository.

| File | Source | SHA-256 |
| --- | --- | --- |
| `three.module.min.js` | [build/three.module.min.js](https://cdn.jsdelivr.net/npm/three@0.187.0/build/three.module.min.js) | `ca272eaf224139d9b53f4f8b1e3b56a00a6bd80449ef7c1d2b372d16cd6dff00` |
| `three.core.min.js` | [build/three.core.min.js](https://cdn.jsdelivr.net/npm/three@0.187.0/build/three.core.min.js) | `60880f0fd017e6ad08a80c2f0f7015c336ba0a5b6dbdde733b9272ca89eb95e2` |
| `OrbitControls.js` | [examples/jsm/controls/OrbitControls.js](https://cdn.jsdelivr.net/npm/three@0.187.0/examples/jsm/controls/OrbitControls.js) | `e7fca2fe9e7670a828af9b28084669a5909445b7f36f1f26cee9bf8f2961c32c` |
| `LICENSE` | [LICENSE](https://cdn.jsdelivr.net/npm/three@0.187.0/LICENSE) | `8b378ebe60e2fe500158cb0ac71cb5e8b7d92953c2abcc63a0eb90499653b5bc` |

The only modification is changing the import and re-export of `./three.core.js` in `three.module.min.js` to `./three.core.min.js`, the corresponding upstream minified core. Before that rewrite the entry's SHA-256 was `49bfc58c4097915b4fcf08ed1ee245c0da687f02d35908f38266dbd3d5324ac2`. The demo's import map resolves OrbitControls' bare `three` import to this same entry.
