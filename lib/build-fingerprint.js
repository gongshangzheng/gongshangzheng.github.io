/**
 * Global build fingerprint — everything that is not per-page source but still
 * changes the HTML that gets written. A change to any input invalidates every
 * cached page, which is exactly what the incremental build relies on.
 *
 * Inputs, in hash order (the order is part of the hash: reordering it makes
 * every existing cache entry stale once):
 *   src/templates/**  → templatesHash
 *   lib/*.js          → libHash
 *   config.json       → configHash
 *   data/taxonomy-slugs.json   → taxonomyRegistryHash
 *   data/article-slugs.json    → articleRegistryHash
 *   data/media-variants.json   → variantManifestHash
 *   data/media-dims.json       → dimsManifestHash
 *
 * data/media-variants.json belongs here even though no page source mentions it:
 * srcset candidates are read from that manifest at render time (see
 * lib/media-images.js). Without it, editing only the manifest — the normal state
 * after publishing derivatives — leaves stale HTML behind, because the per-page
 * source hash has not moved.
 *
 * data/media-dims.json belongs here for the same reason, one step earlier in the
 * same pipeline: readDimsManifest() supplies the width/height written into every
 * <img> tag's attributes, and it wins over probing the file on disk. Correcting a
 * committed dimension therefore changes the emitted HTML while leaving the page
 * source untouched, so the dims manifest has to move the global fingerprint.
 *
 * All of these are committed, human-edited JSON text, so they are hashed as raw
 * content, not by mtime. A missing file reads as the empty string, so a
 * repository without the manifest still fingerprints cleanly; note that empty
 * string (missing) and sha1 of an empty file therefore differ and cost one
 * rebuild, which is the same behaviour the other registries already have.
 */

const fs = require('fs');
const path = require('path');
const { PATHS } = require('./config');
const { collectFileSignatures, sha1 } = require('./build-cache');

/**
 * Committed data registries outside the page tree, in hash order.
 * `[fingerprintKey, repo-relative path]`.
 */
const DATA_REGISTRIES = [
  ['taxonomyRegistryHash', 'data/taxonomy-slugs.json'],
  ['articleRegistryHash', 'data/article-slugs.json'],
  ['variantManifestHash', 'data/media-variants.json'],
  ['dimsManifestHash', 'data/media-dims.json'],
];

/** Content hash of a committed file; missing reads as '' (not sha1('')). */
function hashFileIfExists(root, rel) {
  const file = path.join(root, rel);
  return fs.existsSync(file) ? sha1(fs.readFileSync(file, 'utf8')) : '';
}

function buildGlobalsFingerprint(paths = PATHS) {
  const root = paths.root || PATHS.root;
  const templatesDir = paths.templates || path.join(root, 'src', 'templates');
  const templatesSig = collectFileSignatures(templatesDir);
  const libSig = collectFileSignatures(path.join(root, 'lib'), (filePath) => filePath.endsWith('.js'));
  const configHash = hashFileIfExists(root, 'config.json');

  const registries = {};
  for (const [key, rel] of DATA_REGISTRIES) registries[key] = hashFileIfExists(root, rel);

  const fingerprint = {
    templatesHash: templatesSig.hash,
    libHash: libSig.hash,
    configHash,
    ...registries,
  };
  fingerprint.combined = sha1([
    templatesSig.hash,
    libSig.hash,
    configHash,
    registries.taxonomyRegistryHash,
    registries.articleRegistryHash,
    registries.variantManifestHash,
    registries.dimsManifestHash,
  ].join('|'));
  return fingerprint;
}

module.exports = {
  DATA_REGISTRIES,
  buildGlobalsFingerprint,
  hashFileIfExists,
};
