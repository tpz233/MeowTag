# -*- mode: python ; coding: utf-8 -*-
from PyInstaller.utils.hooks import collect_data_files

# Fail early if the build environment cannot load required desktop dependencies.
import taglib
from tkinterdnd2 import TkinterDnD
from PIL import ImageTk

from pathlib import Path
import sys
sys.path.insert(0,SPECPATH)
from pack_runtime import pack
datas=pack(Path(SPECPATH))+[('licenses','licenses'),
       ('THIRD_PARTY_NOTICES.md','.'),('BUILD.md','.'),('plugins/README.md','plugins')]
datas+=[('MeowTag.ico','.'),('host.mjs','.'),('plugins/LICENSE','plugins'),('plugins/tools/plugin-devkit','plugins/tools/plugin-devkit')]
# Plugin icons are not displayed by MeowTag. Retain originals in the source ZIP.
for manifest in Path('plugins').glob('*/manifest.json'):
    for item in manifest.parent.rglob('*'):
        if item.is_file() and item != manifest.parent/'icon.png':
            datas.append((str(item),item.parent.as_posix()))
dnd = collect_data_files('tkinterdnd2',includes=['tkdnd/win-x64/*'])
if not any(src.lower().endswith('.dll') for src, _ in dnd):
    raise RuntimeError('Missing TkDND Windows x64 library')
datas += dnd


a = Analysis(
    ['MeowTag.py'],
    pathex=[],
    binaries=[],
    datas=datas,
    hiddenimports=[],
    hookspath=[],
    hooksconfig={},
    runtime_hooks=[],
    excludes=['numpy','psutil','threadpoolctl','yaml','charset_normalizer','defusedxml','typing_extensions'],
    noarchive=False,
    optimize=0,
)
pyz = PYZ(a.pure)

exe = EXE(
    pyz,
    a.scripts,
    a.binaries,
    a.datas,
    [],
    name='MeowTag-1.4.4',
    icon='MeowTag.ico',
    debug=False,
    bootloader_ignore_signals=False,
    strip=False,
    upx=True,
    upx_exclude=[],
    runtime_tmpdir=None,
    console=False,
    disable_windowed_traceback=False,
    argv_emulation=False,
    target_arch=None,
    codesign_identity=None,
    entitlements_file=None,
)

