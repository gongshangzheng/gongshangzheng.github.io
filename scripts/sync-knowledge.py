#!/usr/bin/env python3
"""Sync public-only knowledge manifest from local WeKnora Lite into data/knowledge-manifest.json.

Self-contained stdlib implementation safe when WeKnora or the external drive is offline:
preserves the existing committed data/knowledge-manifest.json and exits with status 0 unless
--strict is passed.
"""
from __future__ import annotations

import argparse
import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Dict, List, Optional, Set


BLOG_ROOT = Path(__file__).resolve().parents[1]
DEFAULT_CONFIG_PATH = os.path.expanduser("~/.config/projflow/knowledge.json")
DEFAULT_SCOPE_FILE = BLOG_ROOT / "knowledge-scope.json"
DEFAULT_OUTPUT_FILE = BLOG_ROOT / "data" / "knowledge-manifest.json"


def load_connection_config(
    config_path: Optional[str] = None,
    base_url: Optional[str] = None,
    api_key: Optional[str] = None,
) -> Dict[str, str]:
    resolved = os.path.expanduser(
        config_path
        or os.environ.get("PROJFLOW_KNOWLEDGE_CONFIG")
        or DEFAULT_CONFIG_PATH
    )
    file_cfg: Dict[str, Any] = {}
    p = Path(resolved)
    if p.is_file():
        loaded = json.loads(p.read_text(encoding="utf-8"))
        if isinstance(loaded, dict):
            file_cfg = loaded
    url = str(base_url or os.environ.get("WEKNORA_BASE_URL") or file_cfg.get("base_url") or "").strip().rstrip("/")
    key = str(api_key or os.environ.get("WEKNORA_API_KEY") or file_cfg.get("api_key") or "").strip()
    if not url or not key:
        raise RuntimeError(f"Missing base_url or api_key (checked args, env, and {resolved})")
    return {"base_url": url, "api_key": key}


def _api_get(base_url: str, api_key: str, path: str, params: Optional[Dict[str, Any]] = None) -> Dict[str, Any]:
    qs = urllib.parse.urlencode(params or {})
    full_url = f"{base_url}/api/v1{path}" + (f"?{qs}" if qs else "")
    req = urllib.request.Request(full_url, headers={"X-API-Key": api_key, "Accept": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            return json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as exc:
        body = exc.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"GET {path} failed HTTP {exc.code}: {body}") from exc


def _normalize_list(raw: Any) -> List[str]:
    if not isinstance(raw, list):
        return []
    out: List[str] = []
    seen: Set[str] = set()
    for val in raw:
        s = str(val or "").strip()
        if s and s.lower() not in seen:
            seen.add(s.lower())
            out.append(s)
    return out


def load_scope_file(scope_path: Optional[str]) -> Dict[str, Any]:
    if not scope_path:
        return {}
    p = Path(scope_path)
    if not p.is_file():
        raise FileNotFoundError(f"Scope file not found: {p}")
    data = json.loads(p.read_text(encoding="utf-8"))
    if not isinstance(data, dict):
        raise ValueError(f"Scope file must be a JSON object: {p}")
    return data


def _extract_safe_excerpt(item: Dict[str, Any], limit: int = 240) -> str:
    desc = str(item.get("description") or "").strip()
    if desc:
        return desc[:limit]
    meta = item.get("metadata")
    content = meta.get("content") if isinstance(meta, dict) else ""
    if not isinstance(content, str) or not content.strip():
        return ""
    for section_marker in ("## 中文摘要", "## Abstract", "## AI 概述"):
        idx = content.find(section_marker)
        if idx >= 0:
            after = content[idx + len(section_marker):].strip()
            para = after.split("\n## ")[0].strip()
            if para:
                cleaned = re.sub(r"\s+", " ", re.sub(r"[#>*`\[\]]", "", para)).strip()
                return cleaned[:limit] + ("…" if len(cleaned) > limit else "")
    return ""


def sanitize_public_item(item: Dict[str, Any], kb_name: str, public_tag: str = "public") -> Dict[str, Any]:
    raw_source = str(item.get("source") or "").strip()
    source_url = raw_source if raw_source.startswith(("http://", "https://")) else ""
    raw_tags = item.get("tags") or []
    tags = sorted(
        {
            str(t.get("name") if isinstance(t, dict) else t).strip()
            for t in raw_tags
            if (isinstance(t, dict) and str(t.get("name") or "").strip())
            or (isinstance(t, str) and t.strip())
        }
    )
    excerpt = _extract_safe_excerpt(item)
    return {
        "id": str(item.get("id") or ""),
        "title": str(item.get("title") or item.get("file_name") or item.get("id") or ""),
        "description": str(item.get("description") or "").strip(),
        "excerpt": excerpt,
        "kb_id": str(item.get("knowledge_base_id") or ""),
        "kb_name": kb_name,
        "file_type": str(item.get("file_type") or item.get("type") or ""),
        "source_type": str(item.get("type") or ""),
        "source_url": source_url,
        "tags": tags,
        "created_at": str(item.get("created_at") or ""),
        "updated_at": str(item.get("updated_at") or ""),
    }


def _fetch_all_tags(base_url: str, api_key: str, kb_id: str) -> List[Dict[str, Any]]:
    tags: List[Dict[str, Any]] = []
    seen: Set[str] = set()
    for page in range(1, 11):
        payload = _api_get(base_url, api_key, f"/knowledge-bases/{kb_id}/tags", {"page": page, "page_size": 100})
        tag_container = payload.get("data")
        tag_rows = tag_container.get("data") if isinstance(tag_container, dict) else tag_container
        total = int(tag_container.get("total") or 0) if isinstance(tag_container, dict) else int(payload.get("total") or 0)
        if not tag_rows:
            break
        for t in tag_rows:
            if isinstance(t, dict) and t.get("id"):
                tid = str(t["id"])
                if tid not in seen:
                    seen.add(tid)
                    tags.append(t)
        if len(tag_rows) < 100 or (total and page * 100 >= total):
            break
    return tags


def export_manifest(
    base_url: str,
    api_key: str,
    public_tag: str = "public",
    public_kb: Optional[str] = None,
    scope: Optional[Dict[str, Any]] = None,
    allow_unscoped: bool = False,
) -> Dict[str, Any]:
    scope_cfg = scope or {}
    kb_filter = _normalize_list(scope_cfg.get("kb_names"))
    if public_kb:
        kb_filter = [public_kb]

    tag_filter = _normalize_list(scope_cfg.get("tags"))
    if scope_cfg:
        effective_public_tag = str(scope_cfg.get("public_tag") or public_tag or "public").strip()
    else:
        effective_public_tag = str(public_tag or "public").strip()
    if not tag_filter and not public_kb and effective_public_tag:
        tag_filter = [effective_public_tag]

    exclude_tags = {t.lower() for t in _normalize_list(scope_cfg.get("exclude_tags"))}
    tag_match = "all" if str(scope_cfg.get("tag_match") or "any").strip().lower() == "all" else "any"

    if not kb_filter and not tag_filter and not allow_unscoped:
        raise ValueError("Refusing unscoped public export: specify tags, public_kb/kb_names, or pass --allow-unscoped")

    kbs_payload = _api_get(base_url, api_key, "/knowledge-bases")
    kbs = kbs_payload.get("data") or []
    exported: List[Dict[str, Any]] = []
    seen_ids: Set[str] = set()
    wanted_kbs_lower = {k.lower() for k in kb_filter}
    wanted_tags_lower = [t.lower() for t in tag_filter]

    for kb in kbs:
        kb_id = str(kb.get("id") or "")
        kb_name = str(kb.get("name") or "")
        if not kb_id:
            continue
        if wanted_kbs_lower and kb_name.lower() not in wanted_kbs_lower and kb_id.lower() not in wanted_kbs_lower:
            continue

        query_tag_id: Optional[str] = None
        if wanted_tags_lower:
            tag_rows = _fetch_all_tags(base_url, api_key, kb_id)
            by_name = {str(t.get("name") or "").strip().lower(): str(t.get("id") or "") for t in tag_rows if t.get("name")}
            if tag_match == "all":
                if not all(t in by_name for t in wanted_tags_lower):
                    continue
            else:
                if not any(t in by_name for t in wanted_tags_lower):
                    continue
            if len(wanted_tags_lower) == 1:
                query_tag_id = by_name.get(wanted_tags_lower[0])

        page = 1
        while True:
            params: Dict[str, Any] = {"page": page, "page_size": 100}
            if query_tag_id:
                params["tag_ids"] = query_tag_id
            items_payload = _api_get(base_url, api_key, f"/knowledge-bases/{kb_id}/knowledge", params)
            rows = items_payload.get("data") or []
            if not rows:
                break
            for item in rows:
                item_id = str(item.get("id") or "")
                if not item_id or item_id in seen_ids:
                    continue
                item_tags = {
                    str(t.get("name") or "").strip().lower()
                    for t in (item.get("tags") or [])
                    if isinstance(t, dict) and t.get("name")
                }
                if exclude_tags and (item_tags & exclude_tags):
                    continue
                if wanted_tags_lower:
                    if tag_match == "all" and not all(t in item_tags for t in wanted_tags_lower):
                        continue
                    if tag_match == "any" and not any(t in item_tags for t in wanted_tags_lower):
                        continue
                seen_ids.add(item_id)
                exported.append(sanitize_public_item(item, kb_name, effective_public_tag))
            total = int(items_payload.get("total") or 0)
            if page * 100 >= total or len(rows) < 100:
                break
            page += 1

    exported.sort(key=lambda x: (x["updated_at"], x["id"]), reverse=True)
    return {
        "schema_version": 1,
        "generated_at": datetime.now(timezone.utc).isoformat(),
        "public_tag": effective_public_tag,
        "public_kb": public_kb,
        "scope": {
            "title": str(scope_cfg.get("title") or "知识库").strip(),
            "description": str(scope_cfg.get("description") or "").strip(),
            "kb_names": kb_filter,
            "tags": tag_filter,
            "tag_match": tag_match,
            "exclude_tags": sorted(exclude_tags),
        },
        "total": len(exported),
        "items": exported,
    }


def main(argv: Optional[List[str]] = None) -> int:
    parser = argparse.ArgumentParser(description="Sync blog public knowledge manifest")
    parser.add_argument("--scope", default=str(DEFAULT_SCOPE_FILE), help="Path to knowledge-scope.json")
    parser.add_argument("--output", "-o", default=str(DEFAULT_OUTPUT_FILE), help="Output manifest JSON path")
    parser.add_argument("--config", default=None, help="Override ~/.config/projflow/knowledge.json")
    parser.add_argument("--strict", action="store_true", help="Exit non-zero if WeKnora is unavailable")
    args = parser.parse_args(argv)

    try:
        cfg = load_connection_config(config_path=args.config)
        scope = load_scope_file(args.scope)
        manifest = export_manifest(cfg["base_url"], cfg["api_key"], scope=scope)
    except Exception as exc:
        msg = f"[sync-knowledge] Skipped live sync ({exc}); keeping existing {args.output}"
        if args.strict:
            print(msg, file=sys.stderr)
            return 1
        print(msg)
        return 0

    out_path = Path(args.output)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"[sync-knowledge] Synced {manifest['total']} public item(s) -> {out_path}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
