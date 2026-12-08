# 设计：采纳重写后的历史

## 三个候选方案，用实测数据否掉两个

| 方案 | 做法 | 实测代价 |
|---|---|---|
| A. 合并 | `git merge --allow-unrelated-histories origin/main` | 7,668 个媒体文件重回版本控制、旧 blob 重新可达（`.git` 回到 3.6G）、约 350 个文件手工解冲突 |
| B. 原地改血缘 | `git reset --hard origin/main && git gc --prune=now` | reflog 与本地分支先钉住旧对象，必须先 `reflog expire`；仍要在 3.6G 的仓上做一次全量 repack，失败风险高于重下 945M |
| C. 新 clone | 旧目录改名留档，`git clone` 到原路径 | 一次 191 秒的下载，换来干净对象库；软链路径不变，nightly 无需改 |

选 C。B 的唯一优势是不用重新下载，但它在「删对象」这一步没有回退余地；C 期间旧目录始终在，出问题可以整体换回。

## 抢救清单怎么得出：按 blob 哈希比对，不按文件名猜

以 `images` 仓 depth-1 clone 的 `git ls-tree -r HEAD` 与旧 `main` 的 `git ls-tree -r main -- media/` 做路径到 blob 哈希的字典比对，得到三个集合：

- 只在本地：22 个文件（14 首 bgm、1 个 m4v、kv-cache 的 tex/txt/zip/md/json、`captions.json`、`generate_images.py`）
- 只在媒体仓：975 个 `.w1600` 派生档
- 同路径但哈希不同：0

哈希相同即字节相同，因此「本地 media 是媒体仓的子集」是断言而不是估计。这也解释了为什么搬迁没有内容损失：唯一要救的就是那 22 个文件和 1 篇本地文章。

## 引用欠账分三类，只修能修好的

切换后用同一套比对判定页面里的相对 `media/` 引用：

1. 目标在媒体仓里（21 张图）→ 改为 CDN 绝对地址，是纯改写；
2. 目标是刚补进媒体仓的 bgm（14 首，11 个页面）→ 先推仓再改写，顺序不能反；
3. 目标在三处仓里都不存在（`media/pdf/机器学习/`、`media/pdf/线性代数/`、`media/pdf/dsp/`、`media/screw-algebra/`）→ 保持原样并记录，不假装修好。

第 3 类选择不动，理由是把引用改成 CDN 只会把「本地文件缺失」变成「CDN 404」，错误从构建期推迟到访问期，更难发现。

## nightly 的兼容点

cron 调的是 `~/.hanako/skills/git-status-check/git-check.sh auto-sync`，仓库路径来自 `list.txt` 里的 `/Users/zhengxinyu/gongshangzheng.github.io`。该路径是软链，指向 `/Volumes/LEGION_PSSD/gongshangzheng.github.io`，新 clone 落在同一位置，因此不需要改任何调度配置。这条软链必须在换 clone 时保持有效，否则 nightly 会静默失败——它把错误写进 `git-check.log`，不会通知。

## 顺序

1. 抢救（读旧仓，2 分钟内完成，先于任何破坏性动作）
2. 冻结 bundle（读旧仓，145 秒）
3. 旧目录改名 → 新 clone（191 秒）
4. 补媒体仓 → 改引用 → 补文章 → 构建测试
5. 一次 push，触发部署
6. 线上抽查图、音频、视频三类
