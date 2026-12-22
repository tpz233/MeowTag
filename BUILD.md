# 源码、构建和替换依赖

## Windows x64 便携版

在完整源码包根目录使用 PowerShell。建议使用独立的 CPython 3.14.5 x64 环境，安装 Python 时勾选 Tcl/Tk。以下命令不需要修改系统 PATH。

~~~powershell
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install pytaglib==3.2.0 Pillow==13.0.0 tkinterdnd2==0.7.0 pyinstaller==6.22.3
.\.venv\Scripts\python.exe prepare_runtime.py
.\.venv\Scripts\python.exe -m PyInstaller --clean --noconfirm MeowTag-1.5.3.spec
~~~

可执行文件位于 dist。将 EXE 复制到可写的本地位置即可运行。测试启动可传入 --smoke-test，--portable-test 还会向 LRCLIB 查询公开曲目 Yellow。源码中的 prepare_runtime.py 联网下载并校验官方 Windows Node.js 和 curl 包。两者的许可文本已包含在 licenses 中，无需将开发机运行环境和个人配置上传。源码包不含这两个大型可执行文件。

## 打包优化

构建脚本自动运行 pack_runtime.py，使用 Python 标准库的 XZ 和 x86 过滤器无损压缩 Node.js 和 curl。首次打包耗时较长，后续会校验并复用 build/plugin-runtime 下的压缩文件。源码运行直接使用 runtime 目录。单文件启动后首次调用插件才在本次运行的临时目录展开组件，无需下载或安装。主程序不显示各平台的插件图标，因此构建时跳过各插件根目录的 icon.png，完整资源仍在源码 ZIP 中。

运行 python test_runtime.py 可在 Windows 上测试并发展开、中断重试及文件一致性。测试前先运行 prepare_runtime.py 和 pack_runtime.py。

## 标签组件的源码

third_party_sources 目录含以下材料。SHA256SUMS.txt 记录逐个文件的散列值。

- pytaglib 3.2.0 的 PyPI 源码发行包，含 Python/Cython 代码和 setup.py。https://pypi.org/project/pytaglib/3.2.0/#files
- 对应上游 v3.2.0 的 build_native_taglib.py 与构建工作流副本。https://github.com/supermihi/pytaglib/tree/v3.2.0
- TagLib 2.1.1 和 utfcpp 4.0.8 的源码。两份归档的 SHA-256 已与上述构建脚本中的固定值比对。
- 未修改的第三方源码可能自带测试夹具或样本。它们不是来自用户音乐库的文件。

## 用自行编译的 TagLib 替换预构建 wheel

以下为按上游构建脚本整理的重建方法，当前发行测试使用 PyPI wheel。另需 Visual Studio 的 C++ 桌面开发工具、Windows SDK、CMake 和兼容的 x64 开发者命令环境。在新建的独立目录构建，避免覆盖其他版本。上游脚本会清理自己的缓存和安装目标。

~~~powershell
$py = (Resolve-Path .\.venv\Scripts\python.exe).Path
$source = (Resolve-Path .\third_party_sources).Path
New-Item -ItemType Directory -Path local-build
Set-Location local-build
tar -xf "$source\pytaglib-3.2.0.tar.gz"
Set-Location pytaglib-3.2.0
New-Item -ItemType Directory -Path build\cache -Force
Copy-Item "$source\taglib-2.1.1.tar.gz","$source\utfcpp-4.0.8.tar.gz" build\cache
& $py "$source\build_native_taglib.py"
& $py -m pip install --force-reinstall --no-deps .
Set-Location ..\..
& $py -m PyInstaller --clean --noconfirm MeowTag-1.5.3.spec
~~~

要调试或替换底层库，可以修改解压后的 TagLib 源码再用同一 CMake 配置构建，或将环境变量 TAGLIB_HOME 指向自行编译的安装目录后重新执行 pip 安装及打包。安装目录应提供 include 和 lib/tag.lib。修改版可以在本地重新打包使用，无需原发布者签名或密钥。

## 界面依赖

构建环境需要 pip install maliang==3.2.0 typing-extensions==4.16.0。不安装可选扩展。maliang 与 typing-extensions 的许可位于 licenses。
