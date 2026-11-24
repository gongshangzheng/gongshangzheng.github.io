#!/usr/bin/env python3
"""Idempotent sync of published blog pages (`src/pages/`) into WeKnora Lite (`博客正文`).

Features:
- Scans `src/pages/*.html`, `src/pages/*.md`, and `src/pages/daily-history/*.md`
  (skips `.cache/`, `src/`, and non-content assets).
- Strips `<script>`, `<style>`, `<svg>`, `<noscript>`, HTML comments, and `<div class="chapter-nav">...</div>`
  while converting semantic HTML into clean Markdown (headings, lists, code blocks, tables, MathJax).
- Tracks `Blog Slug` and `Content SHA256` per document so re-runs skip unchanged pages.
- Falls back to multipart file upload (`knowledge/file` with `simple` parser) if a document exceeds
  190,000 characters to stay safely below WeKnora's 200,000-rune manual limit.
- Applies KB-level `processing_count` backpressure, 429/5xx retries, and error circuit-breaking.
"""
from __future__ import annotations

import argparse
from dataclasses import dataclass
import hashlib
from html.parser import HTMLParser
import json
import os
from pathlib import Path
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid
from typing import Any, Dict, List, Optional, Sequence, Tuple


DEFAULT_CONFIG_PATH = os.path.expanduser("~/.config/projflow/knowledge.json")
REPO_ROOT = Path(__file__).resolve().parents[1]
PAGES_DIR = REPO_ROOT / "src" / "pages"
MAX_MANUAL_RUNES = 190_000
RULES_DEFAULT = [
    {"file_types": ["pdf"], "engine": "mineru_cloud"},
    {"file_types": ["docx", "doc", "pptx", "ppt", "xlsx", "xls"], "engine": "weknoracloud"},
    {"file_types": ["md", "markdown", "txt", "csv", "json"], "engine": "simple"},
]
BLOG_CHUNKING_DEFAULT = {
    "chunk_size": 800,
    "chunk_overlap": 100,
    "separators": ["\n## ", "\n### ", "\n\n", "\n", "。", "！", "？", ";", "；"],
    "parser_engine_rules": RULES_DEFAULT,
}

HTML_COMMENT_RE = re.compile(r"<!--[\s\S]*?-->")
JSXGRAPH_RE = re.compile(r"\{\{<\s*jsxgraph\b[^>]*>\}\}[\s\S]*?\{\{<\s*/jsxgraph\s*>\}\}", re.IGNORECASE)
FUNCTIONPLOT_RE = re.compile(r"\{\{<\s*functionplot\b[^>]*>\}\}[\s\S]*?\{\{<\s*/functionplot\s*>\}\}", re.IGNORECASE)
DETAILS_OPEN_RE = re.compile(r"\{\{<\s*details\b([^>]*)>\}\}", re.IGNORECASE)
DETAILS_CLOSE_RE = re.compile(r"\{\{<\s*/details\s*>\}\}", re.IGNORECASE)
MERMAID_OPEN_RE = re.compile(r"\{\{<\s*mermaid\b[^>]*>\}\}", re.IGNORECASE)
MERMAID_CLOSE_RE = re.compile(r"\{\{<\s*/mermaid\s*>\}\}", re.IGNORECASE)
FRONTMATTER_RE = re.compile(r"\A---\s*\r?\n([\s\S]*?)\r?\n---\s*(?:\r?\n|$)")
MULTI_BLANK_RE = re.compile(r"\n{3,}")
BLOG_SLUG_META_RE = re.compile(r"^\s*-\s+\*\*Blog Slug\*\*:\s*`([^`]+)`", re.MULTILINE)
CONTENT_SHA_META_RE = re.compile(r"^\s*-\s+\*\*Content SHA256\*\*:\s*`([0-9a-fA-F]+)`", re.MULTILINE)


def load_connection_config(config_path: Optional[str] = None) -> Dict[str, str]:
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
    url = str(os.environ.get("WEKNORA_BASE_URL") or file_cfg.get("base_url") or "").strip().rstrip("/")
    key = str(os.environ.get("WEKNORA_API_KEY") or file_cfg.get("api_key") or "").strip()
    if not url or not key:
        raise RuntimeError(f"Missing WeKnora base_url/api_key (checked env and {resolved})")
    return {"base_url": url, "api_key": key}


def _strip_quotes(val: str) -> str:
    s = val.strip()
    if len(s) >= 2 and ((s[0] == '"' and s[-1] == '"') or (s[0] == "'" and s[-1] == "'")):
        inner = s[1:-1]
        if s[0] == '"':
            inner = inner.replace('\\"', '"').replace("\\n", " ")
        return inner.strip()
    return s


def _strip_inline_comment(raw: str) -> str:
    in_sq = False
    in_dq = False
    esc = False
    for idx, ch in enumerate(raw):
        if esc:
            esc = False
            continue
        if ch == "\\" and in_dq:
            esc = True
            continue
        if ch == '"' and not in_sq:
            in_dq = not in_dq
        elif ch == "'" and not in_dq:
            in_sq = not in_sq
        elif ch == "#" and not in_sq and not in_dq:
            if idx == 0 or raw[idx - 1].isspace():
                return raw[:idx].rstrip()
    return raw.rstrip()


def _parse_inline_list(val: str) -> List[str]:
    inner = val.strip()[1:-1].strip()
    if not inner:
        return []
    items: List[str] = []
    buf: List[str] = []
    in_sq = False
    in_dq = False
    esc = False
    for ch in inner:
        if esc:
            buf.append(ch)
            esc = False
            continue
        if ch == "\\" and in_dq:
            buf.append(ch)
            esc = True
            continue
        if ch == '"' and not in_sq:
            in_dq = not in_dq
            buf.append(ch)
        elif ch == "'" and not in_dq:
            in_sq = not in_sq
            buf.append(ch)
        elif ch == "," and not in_sq and not in_dq:
            item = _strip_quotes("".join(buf))
            if item:
                items.append(item)
            buf = []
        else:
            buf.append(ch)
    tail = _strip_quotes("".join(buf))
    if tail:
        items.append(tail)
    return items


def parse_frontmatter(text: str) -> Tuple[Dict[str, Any], str]:
    m = FRONTMATTER_RE.match(text)
    if not m:
        return {}, text
    fm_raw = m.group(1)
    body = text[m.end():]
    data: Dict[str, Any] = {}
    current_list_key: Optional[str] = None
    for raw_line in fm_raw.splitlines():
        if not raw_line.strip() or raw_line.lstrip().startswith("#"):
            continue
        if raw_line.lstrip().startswith("- ") and current_list_key:
            item = _strip_quotes(_strip_inline_comment(raw_line.lstrip()[2:]))
            if item:
                data.setdefault(current_list_key, []).append(item)
            continue
        if ":" not in raw_line or raw_line[0].isspace():
            continue
        key, val_raw = raw_line.split(":", 1)
        key = key.strip()
        val = _strip_inline_comment(val_raw.strip())
        if not val:
            data[key] = []
            current_list_key = key
            continue
        current_list_key = None
        if val.startswith("[") and val.endswith("]"):
            data[key] = _parse_inline_list(val)
        else:
            data[key] = _strip_quotes(val)
    return data, body


def _attr_dict(attrs: Sequence[Tuple[str, Optional[str]]]) -> Dict[str, str]:
    return {k.lower(): (v or "") for k, v in attrs}


def _class_tokens(attrs: Dict[str, str]) -> set[str]:
    return set(attrs.get("class", "").split())


class BlogHTMLToMarkdown(HTMLParser):
    """Lightweight stdlib HTML -> Markdown converter preserving headings, code, tables, and MathJax."""

    SKIP_TAGS = {"script", "style", "svg", "noscript", "template"}

    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.out: List[str] = []
        self.skip_depth = 0
        self.div_stack: List[bool] = []  # True if skipped div (e.g. chapter-nav)
        self.pre_depth = 0
        self.code_depth = 0
        self.list_stack: List[Tuple[str, int]] = []
        self.in_table = False
        self.table_rows: List[List[str]] = []
        self.current_row: List[str] = []
        self.in_cell = False
        self.cell_buf: List[str] = []
        self.in_heading = False
        self.in_a_href: Optional[str] = None
        self.a_text_buf: List[str] = []

    def _emit(self, text: str) -> None:
        if not text:
            return
        if self.in_cell:
            self.cell_buf.append(text)
        elif self.in_a_href is not None:
            self.a_text_buf.append(text)
        else:
            self.out.append(text)

    def handle_starttag(self, tag: str, attrs_list: Sequence[Tuple[str, Optional[str]]]) -> None:
        t = tag.lower()
        attrs = _attr_dict(attrs_list)
        classes = _class_tokens(attrs)

        if self.skip_depth > 0:
            if t == "div":
                self.div_stack.append(False)
            self.skip_depth += 1
            return

        if t in self.SKIP_TAGS:
            self.skip_depth = 1
            return

        if t == "div":
            if "chapter-nav" in classes or "sr-only" in classes:
                self.div_stack.append(True)
                self.skip_depth = 1
                return
            self.div_stack.append(False)
            if "ch-title" in classes or "ch-heading" in classes:
                self._emit("\n\n## ")
                self.in_heading = True
            elif "ch-subtitle" in classes:
                self._emit("\n\n### ")
                self.in_heading = True
            elif "ch" in classes or "callout" in classes or "def-box" in classes or "theorem-box" in classes or "info-box" in classes or "sources" in classes:
                self._emit("\n\n")
            return

        if t in ("h1", "h2", "h3", "h4", "h5", "h6"):
            level = min(int(t[1]), 6)
            self._emit(f"\n\n{'#' * level} ")
            self.in_heading = True
            return

        if t == "pre":
            self.pre_depth += 1
            self._emit("\n\n```\n")
            return

        if t == "code":
            self.code_depth += 1
            if self.pre_depth == 0:
                self._emit("`")
            return

        if t == "table":
            self.in_table = True
            self.table_rows = []
            return

        if t == "tr" and self.in_table:
            self.current_row = []
            return

        if t in ("th", "td") and self.in_table:
            self.in_cell = True
            self.cell_buf = []
            return

        if t in ("ul", "ol"):
            self.list_stack.append((t, 0))
            self._emit("\n")
            return

        if t == "li":
            indent = "  " * max(0, len(self.list_stack) - 1)
            if self.list_stack and self.list_stack[-1][0] == "ol":
                kind, cnt = self.list_stack[-1]
                cnt += 1
                self.list_stack[-1] = (kind, cnt)
                self._emit(f"\n{indent}{cnt}. ")
            else:
                self._emit(f"\n{indent}- ")
            return

        if t == "blockquote":
            self._emit("\n\n> ")
            return

        if t == "br":
            self._emit("\n")
            return

        if t == "hr":
            self._emit("\n\n---\n\n")
            return

        if t in ("p", "section", "article", "header", "figcaption", "details", "summary"):
            if not self.in_cell:
                self._emit("\n\n")
            return

        if t == "a":
            href = attrs.get("href", "").strip()
            if href and not href.startswith("javascript:") and not href.startswith("#") and self.pre_depth == 0 and not self.in_cell:
                self.in_a_href = href
                self.a_text_buf = []
            return

        if t == "img":
            alt = attrs.get("alt", "").strip()
            if alt:
                self._emit(f"[图: {alt}]")
            return

    def handle_endtag(self, tag: str) -> None:
        t = tag.lower()
        if self.skip_depth > 0:
            if t == "div" and self.div_stack:
                self.div_stack.pop()
            self.skip_depth -= 1
            return

        if t == "div":
            if self.div_stack:
                self.div_stack.pop()
            if self.in_heading:
                self._emit("\n\n")
                self.in_heading = False
            else:
                self._emit("\n")
            return

        if t in ("h1", "h2", "h3", "h4", "h5", "h6"):
            self._emit("\n\n")
            self.in_heading = False
            return

        if t == "pre":
            if self.pre_depth > 0:
                self.pre_depth -= 1
            self._emit("\n```\n\n")
            return

        if t == "code":
            if self.code_depth > 0:
                self.code_depth -= 1
            if self.pre_depth == 0:
                self._emit("`")
            return

        if t in ("th", "td") and self.in_table:
            cell_txt = " ".join("".join(self.cell_buf).split()).replace("|", "\\|")
            self.current_row.append(cell_txt)
            self.in_cell = False
            self.cell_buf = []
            return

        if t == "tr" and self.in_table:
            if any(c.strip() for c in self.current_row):
                self.table_rows.append(self.current_row)
            self.current_row = []
            return

        if t == "table" and self.in_table:
            self.in_table = False
            if self.table_rows:
                cols = max(len(r) for r in self.table_rows)
                lines: List[str] = ["\n"]
                for ridx, row in enumerate(self.table_rows):
                    padded = row + [""] * (cols - len(row))
                    lines.append("| " + " | ".join(padded) + " |")
                    if ridx == 0:
                        lines.append("| " + " | ".join("---" for _ in range(cols)) + " |")
                lines.append("\n")
                self._emit("\n".join(lines))
            self.table_rows = []
            return

        if t in ("ul", "ol"):
            if self.list_stack:
                self.list_stack.pop()
            self._emit("\n")
            return

        if t == "a" and self.in_a_href is not None:
            href = self.in_a_href
            label = " ".join("".join(self.a_text_buf).split())
            self.in_a_href = None
            self.a_text_buf = []
            if label and label != href:
                self._emit(f"[{label}]({href})")
            elif label:
                self._emit(label)
            return

        if t in ("p", "section", "article", "summary", "blockquote"):
            if not self.in_cell:
                self._emit("\n\n")

    def handle_data(self, data: str) -> None:
        if self.skip_depth > 0:
            return
        if self.pre_depth > 0:
            self._emit(data)
            return
        if not data.strip():
            if self.out and not self.out[-1].endswith((" ", "\n", "\t")):
                self._emit(" ")
            return
        cleaned = re.sub(r"[ \t\r\n]+", " ", data)
        if self.in_heading:
            cleaned = cleaned.strip()
        self._emit(cleaned)


def html_to_markdown(raw_body: str) -> str:
    txt = HTML_COMMENT_RE.sub("", raw_body)
    txt = JSXGRAPH_RE.sub("", txt)
    txt = FUNCTIONPLOT_RE.sub("", txt)
    txt = MERMAID_OPEN_RE.sub("\n```mermaid\n", txt)
    txt = MERMAID_CLOSE_RE.sub("\n```\n", txt)
    txt = DETAILS_OPEN_RE.sub("\n", txt)
    txt = DETAILS_CLOSE_RE.sub("\n", txt)
    parser = BlogHTMLToMarkdown()
    parser.feed(txt)
    parser.close()
    rendered = "".join(parser.out)
    rendered = "\n".join(line.rstrip() for line in rendered.splitlines())
    rendered = MULTI_BLANK_RE.sub("\n\n", rendered).strip()
    return rendered


@dataclass
class BlogPage:
    rel_slug: str
    path: Path
    title: str
    weknora_title: str
    content_sha16: str
    formatted_md: str
    categories: List[str]


def collect_blog_pages(pages_dir: Path) -> List[BlogPage]:
    files: List[Path] = []
    seen_top_stems: set[str] = set()
    for f in sorted(pages_dir.glob("*.html")):
        files.append(f)
        seen_top_stems.add(f.stem)
    for f in sorted(pages_dir.glob("*.md")):
        # When both <stem>.html and <stem>.md exist at top level, keep canonical .html
        if f.stem not in seen_top_stems:
            files.append(f)
    dh = pages_dir / "daily-history"
    if dh.is_dir():
        for f in sorted(dh.glob("*.md")):
            files.append(f)

    pages: List[BlogPage] = []
    for path in files:
        rel_path = path.relative_to(pages_dir)
        rel_slug = rel_path.with_suffix("").as_posix()
        raw = path.read_text(encoding="utf-8", errors="ignore")
        fm, body = parse_frontmatter(raw)

        if path.suffix.lower() == ".html":
            clean_body = html_to_markdown(body)
        else:
            clean_body = MULTI_BLANK_RE.sub("\n\n", body.strip())

        title = str(fm.get("title") or "").strip()
        if not title:
            for line in clean_body.splitlines():
                s = line.strip()
                if s.startswith("#"):
                    title = s.lstrip("#").strip()
                    break
        if not title:
            title = rel_slug

        aliases = fm.get("aliases") if isinstance(fm.get("aliases"), list) else ([fm.get("aliases")] if fm.get("aliases") else [])
        cat_paths = [str(a).removeprefix("categories/") for a in aliases if str(a).startswith("categories/")]
        top_cats = []
        for cp in cat_paths:
            head = cp.split("/", 1)[0].strip()
            if head and head not in top_cats:
                top_cats.append(head)
        if not top_cats and rel_slug.startswith("daily-history/"):
            top_cats = ["daily-history"]

        tags = fm.get("tags") if isinstance(fm.get("tags"), list) else ([fm.get("tags")] if fm.get("tags") else [])
        papers = fm.get("papers") if isinstance(fm.get("papers"), list) else ([fm.get("papers")] if fm.get("papers") else [])
        repos = fm.get("repos") if isinstance(fm.get("repos"), list) else ([fm.get("repos")] if fm.get("repos") else [])
        desc = str(fm.get("description") or "").strip()
        updated = str(fm.get("updated_at") or fm.get("created_at") or fm.get("date") or "").strip()

        base_lines: List[str] = [
            f"# {title}",
            "",
            f"- **Blog Slug**: `{rel_slug}`",
            f"- **Source Path**: `src/pages/{rel_path.as_posix()}`",
        ]
        if cat_paths:
            base_lines.append(f"- **Category**: {', '.join(cat_paths)}")
        if tags:
            base_lines.append(f"- **Tags**: {', '.join(str(t) for t in tags)}")
        if updated:
            base_lines.append(f"- **Updated**: {updated}")
        if desc:
            base_lines.append(f"- **Description**: {desc}")
        if papers:
            base_lines.append(f"- **Papers**: {', '.join(str(p) for p in papers)}")
        if repos:
            base_lines.append(f"- **Repos**: {', '.join(str(r) for r in repos)}")
        base_lines.extend(["", "---", "", clean_body, ""])

        canonical_payload = "\n".join(base_lines)
        sha16 = hashlib.sha256(canonical_payload.encode("utf-8")).hexdigest()[:16]

        header_with_sha = list(base_lines[:3]) + [f"- **Content SHA256**: `{sha16}`"] + list(base_lines[3:])
        formatted_md = "\n".join(header_with_sha)
        weknora_title = f"{title} ({rel_slug})" if len(title) < 120 else f"{title[:117]}... ({rel_slug})"

        pages.append(
            BlogPage(
                rel_slug=rel_slug,
                path=path,
                title=title,
                weknora_title=weknora_title,
                content_sha16=sha16,
                formatted_md=formatted_md,
                categories=top_cats,
            )
        )
    return pages


def api_request(
    base_url: str,
    api_key: str,
    method: str,
    path: str,
    params: Optional[Dict[str, Any]] = None,
    body: Optional[Dict[str, Any]] = None,
    retries: int = 3,
) -> Dict[str, Any]:
    qs = urllib.parse.urlencode(params or {})
    full_url = f"{base_url}/api/v1{path}" + (f"?{qs}" if qs else "")
    data = json.dumps(body, ensure_ascii=False).encode("utf-8") if body is not None else None

    for attempt in range(retries):
        headers = {"X-API-Key": api_key, "Accept": "application/json"}
        if data is not None:
            headers["Content-Type"] = "application/json"
        req = urllib.request.Request(full_url, data=data, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=30) as resp:
                return json.loads(resp.read().decode("utf-8"))
        except urllib.error.HTTPError as exc:
            err_text = exc.read().decode("utf-8", errors="replace")
            if exc.code in (429, 500, 502, 503, 504) and attempt + 1 < retries:
                time.sleep(1.5 * (2 ** attempt))
                continue
            raise RuntimeError(f"{method} {path} HTTP {exc.code}: {err_text}") from exc
        except urllib.error.URLError as exc:
            if attempt + 1 < retries:
                time.sleep(1.5 * (2 ** attempt))
                continue
            raise RuntimeError(f"{method} {path} network error: {exc}") from exc
    raise RuntimeError(f"{method} {path} exhausted retries")


def upload_multipart_markdown(
    base_url: str,
    api_key: str,
    kb_id: str,
    filename: str,
    payload_bytes: bytes,
    tag_ids: Sequence[str],
    metadata_obj: Dict[str, Any],
) -> Dict[str, Any]:
    boundary = f"----BlogWeKnoraBoundary{uuid.uuid4().hex}"
    chunks: List[bytes] = []

    def add_field(name: str, value: str) -> None:
        chunks.append(f"--{boundary}\r\n".encode("utf-8"))
        chunks.append(f'Content-Disposition: form-data; name="{name}"\r\n\r\n'.encode("utf-8"))
        chunks.append(f"{value}\r\n".encode("utf-8"))

    if tag_ids:
        add_field("tag_ids", ",".join(tag_ids))
    add_field("metadata", json.dumps(metadata_obj, ensure_ascii=False))
    chunks.append(f"--{boundary}\r\n".encode("utf-8"))
    chunks.append(
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\nContent-Type: text/markdown\r\n\r\n'.encode("utf-8")
    )
    chunks.append(payload_bytes)
    chunks.append(f"\r\n--{boundary}--\r\n".encode("utf-8"))

    req = urllib.request.Request(
        f"{base_url}/api/v1/knowledge-bases/{kb_id}/knowledge/file",
        data=b"".join(chunks),
        headers={
            "X-API-Key": api_key,
            "Accept": "application/json",
            "Content-Type": f"multipart/form-data; boundary={boundary}",
        },
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def ensure_kb_and_state(
    base_url: str,
    api_key: str,
    kb_name: str,
    create_if_missing: bool,
) -> Tuple[Optional[str], Dict[str, Dict[str, Any]], Dict[str, str]]:
    kbs = api_request(base_url, api_key, "GET", "/knowledge-bases").get("data") or []
    kb = next((b for b in kbs if b.get("name") == kb_name or b.get("id") == kb_name), None)
    if kb is None:
        if not create_if_missing:
            return None, {}, {}
        models = api_request(base_url, api_key, "GET", "/models").get("data") or []
        emb = next((m for m in models if m.get("type") == "Embedding" and "Qwen3-Embedding-8B" in str(m.get("name"))), None)
        if not emb:
            emb = next((m for m in models if m.get("type") == "Embedding" and m.get("status") == "active"), None)
        qa = next((m for m in models if m.get("type") == "KnowledgeQA" and m.get("status") == "active"), None)
        emb_id = str((emb or {}).get("id") or "")
        sum_id = str((qa or {}).get("id") or "")
        created = api_request(
            base_url,
            api_key,
            "POST",
            "/knowledge-bases",
            body={
                "name": kb_name,
                "type": "document",
                "description": "个人博客 src/pages/ 已发布正文（去标签清洗后的 Markdown，同步自 gongshangzheng.github.io）",
                "embedding_model_id": emb_id,
                "summary_model_id": sum_id,
                "chunking_config": BLOG_CHUNKING_DEFAULT,
            },
        )
        kb = created.get("data") or created
        kb_id = str(kb["id"])
        api_request(
            base_url,
            api_key,
            "PUT",
            f"/knowledge-bases/{kb_id}",
            body={
                "name": kb_name,
                "description": "个人博客 src/pages/ 已发布正文（去标签清洗后的 Markdown，同步自 gongshangzheng.github.io）",
                "config": {
                    "chunking_config": BLOG_CHUNKING_DEFAULT,
                    "embedding_model_id": emb_id,
                    "summary_model_id": sum_id,
                },
            },
        )
    kb_id = str(kb["id"])

    existing_by_slug: Dict[str, Dict[str, Any]] = {}
    page = 1
    while True:
        resp = api_request(base_url, api_key, "GET", f"/knowledge-bases/{kb_id}/knowledge", params={"page": page, "page_size": 100})
        rows = resp.get("data") or []
        if not rows:
            break
        for row in rows:
            meta = row.get("metadata") if isinstance(row.get("metadata"), dict) else {}
            custom = row.get("custom_metadata") if isinstance(row.get("custom_metadata"), dict) else {}
            content = meta.get("content") if isinstance(meta.get("content"), str) else ""
            slug = str(custom.get("blog_slug") or meta.get("blog_slug") or "").strip()
            sha = str(custom.get("content_sha256") or meta.get("content_sha256") or "").strip()
            if not slug and content:
                mslug = BLOG_SLUG_META_RE.search(content[:2500])
                if mslug:
                    slug = mslug.group(1).strip()
            if not sha and content:
                msha = CONTENT_SHA_META_RE.search(content[:2500])
                if msha:
                    sha = msha.group(1).strip()
            if not slug:
                fname = str(row.get("file_name") or "").strip()
                if fname.endswith(".md"):
                    slug = fname[:-3].replace("__", "/")
            if not slug:
                title = str(row.get("title") or "")
                if title.endswith(")") and "(" in title:
                    slug = title.rsplit("(", 1)[-1][:-1].strip()
            if slug:
                existing_by_slug[slug] = {
                    "id": row.get("id"),
                    "type": row.get("type"),
                    "parse_status": row.get("parse_status"),
                    "sha16": sha,
                    "title": row.get("title"),
                }
        total = int(resp.get("total") or 0)
        if len(rows) < 100 or (total and page * 100 >= total):
            break
        page += 1

    tag_map: Dict[str, str] = {}
    tag_page = 1
    while True:
        tresp = api_request(base_url, api_key, "GET", f"/knowledge-bases/{kb_id}/tags", params={"page": tag_page, "page_size": 100})
        tdata = tresp.get("data")
        trows = tdata.get("data") if isinstance(tdata, dict) else tdata
        ttotal = int(tdata.get("total") or 0) if isinstance(tdata, dict) else int(tresp.get("total") or 0)
        if not trows:
            break
        for t in trows:
            if isinstance(t, dict) and t.get("name") and t.get("id"):
                tag_map[str(t["name"])] = str(t["id"])
        if len(trows) < 100 or (ttotal and tag_page * 100 >= ttotal):
            break
        tag_page += 1

    return kb_id, existing_by_slug, tag_map


def wait_for_inflight_slot(base_url: str, api_key: str, kb_id: str, max_inflight: int) -> None:
    while True:
        kb = api_request(base_url, api_key, "GET", f"/knowledge-bases/{kb_id}").get("data") or {}
        proc = int(kb.get("processing_count") or 0)
        if proc < max_inflight:
            return
        time.sleep(1.5)


def run_sync(args: argparse.Namespace) -> Dict[str, Any]:
    pages_dir = Path(args.pages_dir).resolve()
    pages = collect_blog_pages(pages_dir)
    if args.limit and args.limit > 0:
        pages = pages[: args.limit]

    log_lines: List[str] = []

    def log(msg: str) -> None:
        line = f"[{time.strftime('%H:%M:%S')}] {msg}"
        log_lines.append(line)
        if args.log:
            Path(args.log).parent.mkdir(parents=True, exist_ok=True)
            with open(args.log, "a", encoding="utf-8") as fh:
                fh.write(line + "\n")

    cfg = load_connection_config(args.config)
    base_url, api_key = cfg["base_url"], cfg["api_key"]
    kb_id, existing, tag_map = ensure_kb_and_state(
        base_url, api_key, args.kb_name, create_if_missing=args.apply
    )

    planned_new = 0
    planned_update = 0
    skipped_existing = 0
    oversize_pages: List[Tuple[str, int]] = []

    for p in pages:
        if len(p.formatted_md) > MAX_MANUAL_RUNES:
            oversize_pages.append((p.rel_slug, len(p.formatted_md)))
        ex = existing.get(p.rel_slug)
        if ex and ex.get("sha16") == p.content_sha16 and ex.get("parse_status") == "completed":
            skipped_existing += 1
        elif ex:
            planned_update += 1
        else:
            planned_new += 1

    max_len = max((len(p.formatted_md) for p in pages), default=0)
    total_chars = sum(len(p.formatted_md) for p in pages)
    log(
        f"Scan complete: total={len(pages)}, chars={total_chars}, max_len={max_len}, "
        f"skipped={skipped_existing}, new={planned_new}, update={planned_update}"
    )

    if not args.apply:
        return {
            "apply": False,
            "kb_name": args.kb_name,
            "kb_id": kb_id,
            "pages_scanned": len(pages),
            "total_chars": total_chars,
            "max_doc_chars": max_len,
            "oversize_pages": oversize_pages,
            "skipped_existing": skipped_existing,
            "planned_new": planned_new,
            "planned_update": planned_update,
        }

    assert kb_id is not None

    def resolve_tags(cats: Sequence[str]) -> List[str]:
        wanted = ["blog"] + [c for c in cats if c]
        out: List[str] = []
        for name in wanted:
            if name not in tag_map:
                res = api_request(base_url, api_key, "POST", f"/knowledge-bases/{kb_id}/tags", body={"name": name})
                tobj = res.get("data") or {}
                if tobj.get("id"):
                    tag_map[name] = str(tobj["id"])
            if name in tag_map and tag_map[name] not in out:
                out.append(tag_map[name])
        return out

    created_cnt = 0
    updated_cnt = 0
    file_uploaded_cnt = 0
    errors: List[Dict[str, str]] = []
    consecutive_errors = 0
    submitted_since_check = 0

    for idx, p in enumerate(pages, 1):
        ex = existing.get(p.rel_slug)
        if ex and ex.get("sha16") == p.content_sha16 and ex.get("parse_status") == "completed":
            continue

        if submitted_since_check >= max(1, args.max_inflight // 2):
            wait_for_inflight_slot(base_url, api_key, kb_id, args.max_inflight)
            submitted_since_check = 0

        tag_ids = resolve_tags(p.categories)
        use_file_upload = len(p.formatted_md) > MAX_MANUAL_RUNES

        try:
            if use_file_upload:
                if ex and ex.get("id"):
                    api_request(base_url, api_key, "DELETE", f"/knowledge/{ex['id']}")
                fname = p.rel_slug.replace("/", "__") + ".md"
                upload_multipart_markdown(
                    base_url,
                    api_key,
                    kb_id,
                    fname,
                    p.formatted_md.encode("utf-8"),
                    tag_ids,
                    {"blog_slug": p.rel_slug, "content_sha256": p.content_sha16},
                )
                file_uploaded_cnt += 1
            elif ex and ex.get("id") and ex.get("type") == "manual":
                api_request(
                    base_url,
                    api_key,
                    "PUT",
                    f"/knowledge/manual/{ex['id']}",
                    body={
                        "title": p.weknora_title,
                        "content": p.formatted_md,
                        "status": "publish",
                        "tag_ids": tag_ids,
                    },
                )
                updated_cnt += 1
            else:
                if ex and ex.get("id"):
                    api_request(base_url, api_key, "DELETE", f"/knowledge/{ex['id']}")
                api_request(
                    base_url,
                    api_key,
                    "POST",
                    f"/knowledge-bases/{kb_id}/knowledge/manual",
                    body={
                        "title": p.weknora_title,
                        "content": p.formatted_md,
                        "status": "publish",
                        "tag_ids": tag_ids,
                        "channel": "api",
                    },
                )
                created_cnt += 1

            consecutive_errors = 0
            submitted_since_check += 1
            if (created_cnt + updated_cnt + file_uploaded_cnt) % 50 == 0:
                log(
                    f"Progress {idx}/{len(pages)}: created={created_cnt}, updated={updated_cnt}, "
                    f"file_uploaded={file_uploaded_cnt}, errors={len(errors)}"
                )
        except Exception as exc:
            err_msg = str(exc)
            errors.append({"slug": p.rel_slug, "error": err_msg[:300]})
            log(f"ERROR [{p.rel_slug}]: {err_msg[:200]}")
            consecutive_errors += 1
            lower_err = err_msg.lower()
            if "http 403" in lower_err or "balance" in lower_err or "insufficient" in lower_err or consecutive_errors >= 5:
                log("Circuit-breaker tripped; stopping sync early.")
                break

    return {
        "apply": True,
        "kb_name": args.kb_name,
        "kb_id": kb_id,
        "pages_scanned": len(pages),
        "skipped_existing": skipped_existing,
        "created": created_cnt,
        "updated": updated_cnt,
        "file_uploaded": file_uploaded_cnt,
        "errors_count": len(errors),
        "errors": errors[:10],
        "aborted": consecutive_errors >= 5 or any("403" in e["error"] for e in errors),
    }


def main(argv: Optional[Sequence[str]] = None) -> int:
    parser = argparse.ArgumentParser(description="Idempotent sync of blog src/pages/ to WeKnora Lite")
    parser.add_argument("--pages-dir", default=str(PAGES_DIR), help="Path to blog src/pages")
    parser.add_argument("--kb-name", default="博客正文", help="Target WeKnora knowledge base name")
    parser.add_argument("--config", default=None, help="Optional path to knowledge.json")
    parser.add_argument("--dry-run", action="store_true", help="Scan and report without writing (default)")
    parser.add_argument("--apply", action="store_true", help="Apply changes and publish to WeKnora")
    parser.add_argument("--limit", type=int, default=0, help="Limit number of pages processed")
    parser.add_argument("--max-inflight", type=int, default=12, help="Max concurrent processing docs in WeKnora")
    parser.add_argument("--log", default="/tmp/weknora-blog-sync.log", help="Optional progress log file")
    args = parser.parse_args(argv)
    if args.dry_run:
        args.apply = False
    summary = run_sync(args)
    print(json.dumps(summary, ensure_ascii=False, indent=2))
    return 1 if summary.get("errors_count") else 0


if __name__ == "__main__":
    sys.exit(main())
