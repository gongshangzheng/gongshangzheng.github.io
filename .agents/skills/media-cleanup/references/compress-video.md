# 视频压缩与诊断参考（ffmpeg + ffprobe）

> 本文件原为独立 skill `compress-video`，现已并入 `media-cleanup` 作为视频转码与瘦身操作手册。

## ffmpeg 环境

- 二进制：`ffmpeg` / `ffprobe`（均在 PATH）
- 可用编码器：`libx264`（H.264）、`libx265`（H.265）、`libsvtav1`（AV1）、`libvpx-vp9`（VP9）、`hevc_videotoolbox` / `h264_videotoolbox`（macOS 硬件加速）

## 编码格式选择

| 格式 | 编码器 | 压缩率（vs H.264） | 适用场景 |
|------|--------|-------------------|---------|
| **AV1** | `libsvtav1` | 体积减 60–70% | **站点长期存档首选**（现代浏览器支持良好） |
| H.265/HEVC | `libx265` | 体积减半 | 日常分享 / 移动端 |
| H.264 | `libx264` | 基准 | 旧设备最大兼容 |

## 常用 Recipes

```bash
# 1. 查看视频流信息
ffprobe -v error -select_streams v:0 -show_entries stream=codec_name,width,height,bit_rate -show_entries format=duration input.mp4

# 2. AV1 站点压缩（CRF 35，preset 6，音频 Opus）
ffmpeg -i input.mp4 -c:v libsvtav1 -preset 6 -crf 35 -c:a libopus -b:a 128k output.mp4

# 3. H.265 平衡压缩（CRF 32，AAC）
ffmpeg -i input.mp4 -c:v libx265 -crf 32 -preset medium -c:a aac -b:a 128k output.mp4

# 4. 缩放分辨率（1080p -> 720p，宽度偶数对齐）
ffmpeg -i input.mp4 -c:v libx265 -crf 32 -preset medium -vf "scale=-2:720" -c:a aac -b:a 128k output_720p.mp4

# 5. macOS 硬件加速（大批量快速压制，压缩率比软件低 20–30%）
ffmpeg -i input.mp4 -c:v hevc_videotoolbox -q:v 50 output.mp4

# 6. 无损换封装 / 裁剪片段
ffmpeg -i input.mkv -c copy output.mp4
ffmpeg -ss 00:01:30 -i input.mp4 -t 00:02:00 -c copy output_clip.mp4
```

## 参数与避坑

- **CRF 越低画质越高、体积越大**：H.265/AV1 常用 28（视觉无损）–35（网页平衡）；H.264 常用 23–28。
- **速度与体积权衡**：`libsvtav1` `preset` 4–6 适合最终产物，8–10 仅作快速预览。
- **常见坑**：音频不同步加 `-ar 48000`；保留字幕流加 `-c:s copy`；HDR 色彩异常加 `-color_primaries 1 -color_trc 16 -colorspace 9`；压缩后若大于源文件则保留原文件。
