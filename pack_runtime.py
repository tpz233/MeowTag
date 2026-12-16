"""Lossless, build-time compression of the two pinned plugin helpers."""
import hashlib
import lzma
import shutil
from pathlib import Path

def pack(root):
    assets=[]
    for name in ('node.exe','curl.exe'):
        src=root/'runtime'/name
        dest=root/'build'/'plugin-runtime'/f'{name}.xz'
        dest.parent.mkdir(parents=True,exist_ok=True)
        with src.open('rb') as f:
            digest=hashlib.file_digest(f,'sha256').digest()
        def valid():
            try:
                with lzma.open(dest,'rb') as f:
                    return hashlib.file_digest(f,'sha256').digest()==digest
            except (OSError,EOFError,lzma.LZMAError):
                return False
        if not valid():
            filters=[{'id':lzma.FILTER_X86},{'id':lzma.FILTER_LZMA2,'preset':7}]
            with src.open('rb') as inp,lzma.open(dest,'wb',filters=filters) as out:
                shutil.copyfileobj(inp,out,256*1024)
            if not valid():raise RuntimeError(f'Compression verification failed: {name}')
        print(name,src.stat().st_size,'->',dest.stat().st_size,flush=True)
        assets.append((str(dest),'runtime'))
    return assets

if __name__=='__main__':
    pack(Path(__file__).resolve().parent)
