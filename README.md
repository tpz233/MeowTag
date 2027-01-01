# MeowTag

[![GitHub Release](https://img.shields.io/github/v/release/tpz233/MeowTag?style=flat-square)](https://github.com/tpz233/MeowTag/releases/latest)
[![GitHub Downloads](https://img.shields.io/github/downloads/tpz233/MeowTag/total?style=flat-square)](https://github.com/tpz233/MeowTag/releases)
[![License](https://img.shields.io/badge/license-GPL--3.0-blue?style=flat-square)](https://www.gnu.org/licenses/gpl-3.0.html)

MeowTag 是一款面向 Windows 的开源本地音乐标签编辑与歌词管理工具。你可以按歌曲、专辑、艺术家或文件夹整理音乐库，批量编辑音频标签，从多个在线来源补全歌曲信息、歌词和专辑封面。

**MeowTag 已脱离对 Lyrico 插件的依赖。** 在线搜索由 MeowTag 使用 Go 直接实现，无需安装、配置或更新 Lyrico 插件。界面使用 MyGo 原生绘制，标签读写使用静态链接的 TagLib。运行时无需 WebView、Python 或额外的标签工具。

## 功能特性

- **本地音乐库管理**　添加文件或文件夹，按标题、艺术家、专辑或路径搜索。从空白处拖动框选，从音轨行拖动调整顺序。
- **音频标签编辑**　双击单元格修改单首歌曲，或在左侧面板统一编辑多首歌曲的标题、艺术家、专辑、专辑艺术家、日期、音轨号、碟号、流派、作曲、评论及自定义字段。
- **多格式读写**　支持 MP3、FLAC、M4A、MP4、OGG、Opus、WAV、AIFF 和 AIF。具体可写字段取决于文件容器和标签格式。
- **在线匹配**　支持一键匹配、手动搜索和整张专辑配对。展开候选结果后，可以分别应用标签、歌词和封面。
- **歌词管理**　支持 UTF-8 歌词导入与导出、去时间戳、去空行、排序，以及普通 LRC、逐字 LRC、增强 LRC 和常见 TTML 的转换。
- **封面管理**　支持搜索、预览、替换、移除和批量导出封面。可导入本地图片或 HTTPS 图片链接，多选时可预览共同封面。
- **文字导入**　从曲目表、Markdown 表格或制表符分隔的文本中提取信息，按标题、文件名、音轨号和碟号等配对，支持多碟专辑。
- **批量重命名**　提供五种推荐方案，可组合字段、预览新文件名，并记住上次成功使用的方案。
- **个性化界面**　提供六套配色、深浅色模式、封面动态取色、渐变底色和模糊封面背景。支持调节字号、页面缩放、控件透明度和动画速度。

## 在线来源

打开「匹配设置」，可以分别为「一键匹配」和「匹配」选择歌曲信息、歌词及封面的默认来源，也可以关闭不使用的来源。

| 内置来源 | 歌曲信息 | 歌词 | 封面 |
| --- | :---: | :---: | :---: |
| 网易云音乐 | ✓ | ✓ | ✓ |
| QQ 音乐 | ✓ | ✓ | ✓ |
| 酷狗音乐 | ✓ | ✓ | ✓ |
| 酷我音乐 | ✓ | ✓ | ✓ |
| MusicBrainz | ✓ | — | ✓ |
| iTunes | ✓ | — | ✓ |

MusicBrainz 的封面来自 [Cover Art Archive](https://coverartarchive.org/)。具体结果受曲目版本、地区、接口限流和来源收录情况影响。匹配现场版、翻唱或重制版时，建议对照专辑和时长确认候选。

本地浏览和标签编辑可以离线使用。发起在线匹配时，MeowTag 会向启用的来源发送标题、艺术家或文件名主体等查询词，可能包含尚未保存的修改。程序不会上传本地音频，也不提供歌曲音频下载。请遵守各来源的服务条款和内容授权要求。

## 快速上手

1. 从 [GitHub Releases](https://github.com/tpz233/MeowTag/releases) 下载 Windows x64 版，双击 `MeowTag-1.6.1.exe` 启动。
2. 用「添加文件」或「＋ 文件夹」追加音轨。直接拖入音乐文件或文件夹会替换当前列表。
3. 选中音轨，在左侧编辑字段，或打开「匹配」搜索候选。需要保留原封面时，可以只点「应用标签」。
4. 检查带圆点的待保存音轨，点击「保存所选」或「保存全部」写入文件。

> **首次使用建议先用音乐副本试写。** 「应用标签」「应用歌词」「应用封面」先暂存修改。「全部写入」经确认后会直接保存选用候选的曲目，包括这些曲目已有的草稿。批量重命名确认后也会立即执行。

### 常用快捷键

| 快捷键 | 操作 |
| --- | --- |
| `Ctrl` + 单击 / `Shift` + 单击 | 追加选择 / 连续选择 |
| `Enter` / `Esc` | 确认 / 取消单元格编辑 |
| `Ctrl+M` | 打开匹配窗口 |
| `Ctrl+S` / `Ctrl+Shift+S` | 保存所选 / 保存全部 |
| `Ctrl+Z` 或 `Ctrl+X` / `Ctrl+Y` | 撤销 / 重做草稿修改，文本编辑时保留文字操作 |
| `Delete` | 从列表移除选中音轨，文本编辑时删除文字 |
| `Ctrl` + 滚轮 / `Ctrl+0` | 缩放页面 / 恢复 100% |

### 文件与数据安全

- **清除音轨**只从列表移除条目，不会删除或修改本地音乐文件。「清除所有音轨」包含筛选后隐藏的曲目。
- **清空标签、歌词或封面**会生成待保存的修改。「清空所有」同时清空可编辑标签、歌词和主封面。保存前最多可撤销 50 组草稿操作，已写入文件的修改无法通过草稿撤销。
- **保存文件**时，程序先在原目录创建临时副本，修改后回读标签并校验内嵌图片，再检查原文件状态并替换。请确保目录可写、磁盘空间充足，并避免其他软件同时写入。
- **批量编辑**时，未修改的多值字段会保留各首曲目的原值。多值用 ` | ` 分隔，音轨号和碟号支持 `编号/总数`。自定义字段每行填写 `KEY=值`，提交后替换原有自定义字段集合。
- **封面导入**支持 JPEG、PNG、WebP 和 BMP，后两种会转换为 PNG。新导入图片上限为 16 MB、3600 万像素。预览使用缩略图，保存和导出使用原尺寸图片。
- **歌词转换**可能丢失复杂 TTML 样式或部分时间信息。缺少逐字时间时，程序会按行时长分配时间。

## 主题与显示

在「主题」中选择统一底色、渐变底色或模糊封面背景。动态取色会优先选取占比较大、色彩鲜明的区域。取消选择或遇到没有封面的曲目时，界面保留最近一次有效配色和背景。

| 设置 | 调节范围或选项 |
| --- | --- |
| 页面亮度 | 5%–100%，默认 32% |
| 封面可见度 | 0%–100%，默认 55% |
| 模糊度 | 0%–100%，默认 32% |
| 控件透明度 | 0% 完全透明，100% 不透明，默认 30% |
| 字体大小 | 11–18，默认 14 |
| 页面缩放 | 75%–125%，每档 5% |
| 动画速度 | 标准、舒缓、快速、关闭 |

深色和浅色模式分别记忆页面亮度、封面可见度及模糊度。调低亮度时，可以提高封面可见度以保留图案细节。自动优化文字对比度默认开启。

拖动左右面板之间的细线可调整分栏宽度。音轨选中底色和分栏线不受控件透明度影响。音轨列表底部的横向滚动条在悬停、扫过、拖动或横向滚动时显示，淡入淡出跟随动画速度设置。

设置保存在 `%APPDATA%\MeowTagGo\ui.json`。

## 构建

在 Windows x64 上使用 PowerShell 打开源码根目录。发行包附带 Go 依赖、TagLib 和 zlib 静态库，常规构建可离线完成。

| 工具 | 用途 |
| --- | --- |
| [Go 1.27.5](https://go.dev/dl/) | 编译 Go 代码、运行测试 |
| [Rtools45](https://cran.r-project.org/bin/windows/Rtools/rtools45/) | 提供已验证的 GCC/G++ 14.3.0 和 Windows x64 静态工具链 |
| [FFmpeg](https://ffmpeg.org/) | 可选，用于静音样本读写和解码音频一致性测试 |
| [CMake](https://cmake.org/)、[Ninja](https://ninja-build.org/)、tar | 仅重建 TagLib 时需要 |

按实际安装位置调整路径，运行测试并生成程序。

```powershell
.\build.ps1 -GoExe D:\Go\bin\go.exe -ToolchainRoot D:\rtools45\x86_64-w64-mingw32.static.posix -Test
```

默认输出为 `dist\MeowTag-1.6.1.exe`，可通过 `-Output` 指定其他路径。界面测试使用 MyGo 离屏测试器。未安装 FFmpeg 时会跳过依赖它的格式测试。

如需从 `third_party_sources` 重建 TagLib 2.1.1，请将 CMake、Ninja 和 tar 加入 PATH，并确保工具链包含 zlib 1.3.1 静态库与头文件。

```powershell
.\build.ps1 -GoExe D:\Go\bin\go.exe -ToolchainRoot D:\rtools45\x86_64-w64-mingw32.static.posix -RebuildTagLib -Test
```

### 主要模块

| 文件或目录 | 用途 |
| --- | --- |
| `main.go`、`caption.go`、`scale.go` | 主窗口、标题栏、音轨表格和缩放交互 |
| `library.go`、`tracks.go`、`state.go` | 文件加载、音轨管理、草稿及设置 |
| `editor.go`、`batch.go`、`lyrics.go` | 标签编辑、批量处理和歌词转换 |
| `online.go`、`match.go`、`preferences.go` | 内置在线来源、候选匹配和来源设置 |
| `theme.go`、`background.go`、`preview_windows.cpp` | 动态取色、背景绘制和封面预览 |
| `native.go`、`bridge.cpp`、`native/` | CGO 接口、TagLib 封装和静态库 |
| `vendor/`、`third_party_sources/`、`licenses/` | Go 依赖、第三方源码包和许可证文本 |

## 维护取向

MeowTag 围绕本地音乐整理、批量编辑和写入安全持续改进。基础编辑功能保持离线可用，联网查询由内置来源独立处理。界面默认采用 MyGo 软件绘制，空闲时释放帧缓存。高分屏上快速滚动或切换背景可能增加 CPU 占用，可在启动前设置 `MYGO_GPU=1` 启用 GPU 渲染。

源码中的 MyGo 包含本地修改。升级依赖时，请保留或迁移音轨选中层、拖选、滚动条显隐、分栏线、页面缩放、动画控制、封面取色和空闲回收逻辑。构建与测试情况见源码目录中的 `VALIDATION.md`。

## 参考项目与第三方组件

- [MyGo](https://github.com/egoist/mygo) 提供原生窗口、界面绘制和交互组件。
- [TagLib](https://github.com/taglib/taglib) 负责音频标签和内嵌封面的读写。
- [utfcpp](https://github.com/nemtrif/utfcpp) 提供 UTF-8 字符处理支持。
- [zlib](https://zlib.net/) 提供压缩与解压支持。

## 许可证

MeowTag 本体代码基于 [GNU GPL 3.0](https://www.gnu.org/licenses/gpl-3.0.html) 开源。许可证全文随源码提供，见 `licenses/GPL-3.0.txt`。

第三方组件遵循各自的许可条款。本发行版使用 TagLib 2.1.1 的 MPL 许可选项，GCC 运行库适用 GCC Runtime Library Exception。相关许可及版权声明见 `licenses/` 和 `vendor/`。

小猫图标获授权用于 MeowTag，独立商业使用需另行确认授权。平台名称、歌词和封面等内容的权利归各自权利人所有。
