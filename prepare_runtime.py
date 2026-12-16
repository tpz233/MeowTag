"""Fetch pinned upstream Windows x64 distributions. Only extract required files."""
from pathlib import Path
from urllib.request import urlopen
from zipfile import ZipFile
import hashlib,io,shutil
out=Path(__file__).resolve().parent/'runtime'
out.mkdir(exist_ok=True)
def package(url,digest):
    with urlopen(url,timeout=90) as r:blob=r.read()
    if hashlib.sha256(blob).hexdigest()!=digest:raise RuntimeError('SHA256 mismatch '+url)
    return ZipFile(io.BytesIO(blob))
def put(z,name,to):
    (out/to).write_bytes(z.read(name))
if __name__=='__main__':
    with package('https://nodejs.org/dist/v24.24.0/node-v24.24.0-win-x64.zip','97cde0e6f2bfc44422cdb37ea507ca06f257b8bd70852ee532d44684e46561fc') as z:
        root='node-v24.24.0-win-x64/'
        put(z,root+'node.exe','node.exe')
        put(z,root+'LICENSE','Node-LICENSE.txt')
    with package('https://curl.se/windows/dl-8.24.0_1/curl-8.24.0_1-win64-mingw.zip','12ebcfb9d525207a0857bebbaa06e7d5864cce0c862ea8b26aaa58ee70698d4a') as z:
        root='curl-8.24.0_1-win64-mingw/'
        put(z,root+'bin/curl.exe','curl.exe')
        put(z,root+'bin/libcurl-x64.dll','libcurl-x64.dll')
        for n in z.namelist():
            if Path(n).stem.upper() in ('COPYING','LICENSE','NOTICE'):
                put(z,n,'curl-'+n[len(root):].replace('/','-'))
    print('Verified runtime files:',len(list(out.iterdir())))
