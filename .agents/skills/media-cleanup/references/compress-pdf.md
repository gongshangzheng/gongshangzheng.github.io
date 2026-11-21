# PDF 压缩参考（Ghostscript + pypdf）

> 本文件原为独立 skill `compress-pdf`，现已并入 `media-cleanup` 作为 PDF 瘦身操作手册。

## Ghostscript 环境

- 二进制路径：`/opt/homebrew/bin/gs`
- shell 里 `gs` 常被 alias 成 `git status`，**必须使用完整路径 `/opt/homebrew/bin/gs`**

## 核心命令骨架

```bash
/opt/homebrew/bin/gs \
  -sDEVICE=pdfwrite \
  -dNOPAUSE -dBATCH -q \
  -dCompatibilityLevel=1.4 \
  -dPDFSETTINGS=/ebook \
  -sOutputFile=output.pdf \
  input.pdf
```

## 五档 PDFSETTINGS

| 档位 | 图像 DPI | 适合场景 | 文件体积 |
|------|---------|---------|---------|
| `/screen` | 72 | 屏幕浏览、站点嵌入式轻量 PDF | 最小 |
| `/ebook` | 150 | 电子阅读、日常分享 | **推荐平衡点** |
| `/printer` | 300 | 打印输出 | 较大 |
| `/prepress` | 300 | 印刷前（保留 CMYK） | 大 |
| `/default` | ≈72 | 接近 `/screen` | 最小 |

决策顺序：先试 `/ebook`，体积仍大再降 `/screen`；需要保留论文矢量图表质量时改用 `/printer` 并单独控制位图 DPI。

## 常用 Recipes

```bash
# 1. 保留矢量与公式清晰度，仅下采样照片位图
/opt/homebrew/bin/gs -sDEVICE=pdfwrite -dNOPAUSE -dBATCH -q \
  -dPDFSETTINGS=/printer \
  -dColorImageDownsampleType=/Bicubic \
  -dColorImageResolution=200 \
  -dGrayImageResolution=200 \
  -sOutputFile=paper.pdf input.pdf

# 2. 禁止彩色图像下采样（只做流压缩与字体子集化）
#    加上 -dDownsampleColorImages=false -dEmbedAllFonts=true -dSubsetFonts=true

# 3. 合并多个 PDF / 提取页码（第 3-7 页）
/opt/homebrew/bin/gs -sDEVICE=pdfwrite -dNOPAUSE -dBATCH -q -sOutputFile=merged.pdf file1.pdf file2.pdf
/opt/homebrew/bin/gs -sDEVICE=pdfwrite -dNOPAUSE -dBATCH -q -dFirstPage=3 -dLastPage=7 -sOutputFile=pages.pdf input.pdf

# 4. 压缩前查页数
/opt/homebrew/bin/gs -sDEVICE=pdfwrite -dNOPAUSE -dBATCH -q \
  -c "(input.pdf) (r) file runpdfbegin pdfpagecount = quit" -f input.pdf
```

## 备选：`pypdf` 无损流压缩

当 Ghostscript 压缩已无收益时，使用 `~/.venv/bin/python` 运行 `pypdf` 去重并压缩内容流：

```python
from pypdf import PdfReader, PdfWriter

reader = PdfReader("input.pdf")
writer = PdfWriter()
for page in reader.pages:
    writer.add_page(page)
writer.compress_identical_objects(remove_identicals=True, remove_orphans=True)
for page in writer.pages:
    page.compress_content_streams()
with open("output.pdf", "wb") as f:
    writer.write(f)
```

## 常见坑

- `gs` 命中 `git status` → 改用 `/opt/homebrew/bin/gs`
- 压缩后反而变大 → 放弃覆盖或改用 `pypdf`
- 中文乱码 → 加 `-dEmbedAllFonts=true -dSubsetFonts=true`
- 页数过多偏慢 → 加 `-dNumRenderingThreads=4`
