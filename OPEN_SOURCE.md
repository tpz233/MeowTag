# MeowTag 开源许可建议与发布检查

**建议采用 GPL-3.0-or-later。当前为发布前草案，项目权利人尚未确认对原创部分正式授予这一许可。** 第三方已授予的权利不受此说明影响。

## 为什么推荐这个协议

MeowTag 直接导入 pytaglib，并把它与程序一起打成单个 EXE。pytaglib 3.2.0 的元数据明确标注 GPL-3.0-or-later。按组合程序适用 GPL 的稳妥路径，主程序采用同一标识，可以让用户使用、研究、修改和再分发，并要求发布受 GPL 覆盖的修改版时继续提供相应自由。它允许收费和商业使用。公开分发当前组合程序时，仅给整包标 MIT 或 Apache-2.0 无法替代 GPL 义务。

单看标准 Apache-2.0，Apache 基金会说明其代码可以纳入 GPLv3 项目；原始的署名和许可证仍要保留。Lyrico-Plugins 的 README 另有仅限个人学习交流及禁止商业用途的表述。这使具体授权范围存在不确定性。免费分享、写一条免责声明或换一个项目名，都不能自动消除这项不确定性。不要在 GPL 正文上追加“禁止商用”。

## 发布之前

1. 核对自有代码与图标权属。猫咪原图和第三方平台图标须有合适的再分发依据，必要时替换或移除。上游插件中的平台访问方式和数据许可也需独立核对。
2. 使用下文草稿向 Replica0110 和相关权利人确认插件及开发工具的许可范围，保存回复。如果无法确认，建议公开版移除有争议的插件、相关图标和工具，或换用独立且授权明确的实现。此时需同步修改插件发现、构建和自测逻辑。当前便携版仍带这些组件。
3. 决定是否正式采用推荐协议。若采用，将 licenses/GPL-3.0.txt 原文复制为项目根目录 LICENSE，在 README 明确 GPL-3.0-or-later 及范围，为自有源码加上 SPDX-License-Identifier: GPL-3.0-or-later 和真实版权声明。将“发布前草案”等状态文字同步更新。上游文件保留原许可，不要批量改成 GPL。请勿将本建议文件当作已授权的 LICENSE。
4. 发布 EXE 时同页、同等便利、免费提供匹配版本的完整对应源码、构建和安装说明，并在 EXE 下载链接旁明确源码位置。保留可用的源码下载渠道。私下发送时可直接附上对应源码包。能只靠 EXE 运行，与分发时需提供哪些材料是两个问题。
5. 核对 third_party_sources 中的源码版本、可替换链接步骤和 licenses 中的声明。检查 Windows 运行库、图像库、curl 所带依赖等第三方条款。二进制使用官方 wheel，尚未从头编译并逐字节比对所有原生库。
6. 检查发行包没有真实账户凭据、音乐文件、开发者本地路径或私人日志。只发布审核过的文件，避免把整个构建目录提交到仓库。

## 待确认的 README 授权文字

下段仅供权利人决定采用 GPL 后粘贴，不能单凭本段判断项目已授权。

> MeowTag 原创程序代码依 GNU General Public License 第 3 版或任何后续版本提供（GPL-3.0-or-later），不附带任何担保。许可证全文见 LICENSE。第三方组件保留其各自的版权和许可，详见 THIRD_PARTY_NOTICES.md。名称、商标、图标及通过服务取得的歌词、图片等内容不因本项目的代码许可而获得额外授权。

## 给上游的询问草稿

> Replica0110 及各位贡献者，你们好！我开发了一款 Windows 音乐标签编辑器 MeowTag，计划公开源码并提供便携版 EXE。软件使用 Lyrico-Plugins 提交 8a8f2fd3ec0713221ef9b4b1e4b7bbc4b7f15493 的搜索插件和开发工具，修改了 host-api.js 的 Windows 网络调用方式，会保留上游许可证、署名、修改说明和免责声明。
>
> 我注意到仓库 LICENSE 是 Apache-2.0，README 同时提到个人学习交流和禁止商业用途。能否确认 Apache-2.0 是否允许我将这些插件和开发工具以源码和 EXE 内置形式随 GPL-3.0-or-later 主程序免费再分发，并允许下游按相应开源许可再分发和商业使用？非商业声明具体适用于哪些代码、接口、内容或用途？插件图标是否也有再分发许可？如有其他权利人或额外要求，也请告知。谢谢！

## 依据

- pytaglib 元数据 https://pypi.org/project/pytaglib/3.2.0/
- GPLv3 第 5、6、7、10、12 节 https://opensource.org/license/gpl-3-0
- Apache 2.0 第 4、6 节 https://www.apache.org/licenses/LICENSE-2.0
- Apache 与 GPL 的兼容方向 https://www.apache.org/licenses/GPL-compatibility.html
- 上游固定版本 https://github.com/Replica0110/Lyrico-Plugins/blob/8a8f2fd3ec0713221ef9b4b1e4b7bbc4b7f15493/README.md
- TagLib 上游构建依据 https://github.com/supermihi/pytaglib/blob/v3.2.0/build_native_taglib.py

这是工程发布建议，不是法律意见。
