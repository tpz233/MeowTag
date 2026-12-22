# MeowTag 1.5.3 第三方组件声明

MeowTag 是独立开发的 Windows 音乐标签编辑器，与下列项目和音乐平台没有官方隶属或背书关系。第三方组件保留原作者的权利和许可。本文件用于标明来源和变更，许可范围以各组件随附的原文及有效授权为准。

在程序中按 F1 或点击猫咪图标，可从下拉框阅读本声明、上游声明和许可全文。源码包保留相同文本。

## Lyrico-Plugins

Copyright 2026 Replica0110。其他贡献者和插件作者见各插件的 manifest.json 及上游历史。

- 上游仓库 https://github.com/Replica0110/Lyrico-Plugins
- 对照版本 https://github.com/Replica0110/Lyrico-Plugins/tree/8a8f2fd3ec0713221ef9b4b1e4b7bbc4b7f15493
- 使用范围为 17 个搜索插件及 tools/plugin-devkit。未打包 Lyrico Android 主程序。Binimum 和 iTunes 另行接入。
- 上游代码许可为 Apache License 2.0，完整副本在 plugins/LICENSE。该提交未附独立的 NOTICE 文件。原文及贡献者标注予以保留。
- MeowTag 于 2026-12-16 修改 plugins/tools/plugin-devkit/src/host-api.js。Windows 版从内置运行目录调用 curl，关闭外部 curl 配置，启用系统证书和压缩响应，隐藏辅助进程窗口。修改文件顶部另附声明。host.mjs、portable.py 和 sources.py 属于 MeowTag 的适配代码。
- 第三方平台名称和图标仍归相应权利人。代码许可不自动授予平台标识、接口、歌词、译文或专辑封面的使用权。

### 上游免责声明原文

本仓库插件仅用于个人学习与技术交流，禁止用于任何商业用途。插件仅在本地运行时调用第三方公开或非公开接口获取歌曲信息、歌词与封面，不存储、不分发任何资源，亦不提供音频播放与下载服务；所有内容版权归原平台及权利人所有。使用风险由使用者自行承担，如涉及侵权请通过 [Issues](https://github.com/Replica0110/Lyrico-Plugins/issues) 联系处理。

上文来自 plugins/README.md 的“免责声明”。该文件同时声明代码按 Apache-2.0 开源。两处文字对商业使用的表述存在冲突，尚未取得上游的书面澄清。引述用于告知这一情况，不构成对 GPL 覆盖代码新增的许可限制。当前整包供发布前核对。

## 标签读写与对应源码

- pytaglib 3.2.0，Michael Helmling 及贡献者，GPL-3.0-or-later。许可全文见 licenses/GPL-3.0.txt。https://pypi.org/project/pytaglib/3.2.0/
- TagLib，Scott Wheeler 及贡献者。运行接口报告 2.1，pytaglib v3.2.0 的 Windows 构建脚本固定为 2.1.1。上游提供 LGPL-2.1 和 MPL-1.1 两种许可选择，本包按 LGPL-2.1 路径准备材料。原文见 licenses/taglib-2.1.1-COPYING.LGPL.txt 和 licenses/taglib-2.1.1-COPYING.MPL.txt。https://github.com/taglib/taglib/tree/v2.1.1
- utfcpp 4.0.8，Nemanja Trifunovic 及贡献者，Boost Software License 1.0。见 licenses/utfcpp-4.0.8-LICENSE.txt。https://github.com/nemtrif/utfcpp/tree/v4.0.8

Windows 版的 pytaglib 扩展静态链接 TagLib。相关源码归档、构建脚本、校验值及替换方法见源码包 third_party_sources 和 BUILD.md。该程序不附带担保，具体免责条款见各组件许可证。

## 界面、图片和打包

- CPython 3.14.5，Python Software Foundation 及贡献者。见 licenses/Python-3.14.5.txt，含 Python 所附若干组件的声明。https://www.python.org/downloads/release/python-3145/
- Tcl/Tk 8.6.15，许可及作者见 licenses/Tcl-8.6.15.txt 和 licenses/Tk-8.6.15.txt。https://www.tcl.tk/
- tkinterdnd2 0.7.0，Philippe Gagné 及贡献者，MIT。见 licenses/tkinterdnd2-MIT.txt。内含 George Petasis 等人的 TkDND 2.10.3，见 licenses/TkDND.txt。https://pypi.org/project/tkinterdnd2/0.7.0/
- Pillow 13.0.0，Pillow Contributors 及 Python Imaging Library 原作者，MIT-CMU。图像库自带的各项许可见 licenses/Pillow-and-libraries.txt。https://pypi.org/project/pillow/13.0.0/
- OpenSSL 3.0.20，Apache-2.0，见 licenses/OpenSSL-3.0.20.txt。https://github.com/openssl/openssl/tree/openssl-3.0.20
- PyInstaller 6.22.3，含引导程序许可例外。例外仅适用于相应组件，其他库仍各自适用自身许可。见 licenses/PyInstaller-COPYING.txt。https://pyinstaller.org/en/stable/license.html
- Windows 运行库及系统组件适用各自的 Microsoft 条款。它们不属于 MeowTag 自有代码。

## 独立运行的联网组件

Node.js 24.24.0 和 curl 8.24.0 作为独立程序随便携版提供，按需启动。Node.js 及其依赖的原始声明见 licenses/Node-LICENSE.txt。curl 及 Windows 构建所附的依赖声明见 licenses/curl-COPYING.txt 和 licenses/curl-dep-*。其中含公共后缀数据的 MPL-2.0 文本。下载地址及校验值见 prepare_runtime.py。

- https://nodejs.org/dist/v24.24.0/
- https://curl.se/windows/
- https://github.com/curl/curl-for-win
- https://publicsuffix.org/list/

## 附图与第三方内容

MeowTag.ico 使用的小猫图标已获权利人授权用于 MeowTag。平台图标仍归各自权利人所有。

## maliang 3.2.0

按钮和匹配设置界面使用 https://github.com/Xiaokang2022/maliang ，MIT 许可。完整许可见 licenses/maliang-LICENSE.txt。

## typing-extensions 4.16.0

maliang 的类型兼容依赖。完整许可见 licenses/typing-extensions-LICENSE.txt。
