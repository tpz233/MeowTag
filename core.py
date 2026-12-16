import os, sys, re, json, tempfile, shutil, subprocess, io, time
from pathlib import Path
import taglib
from PIL import Image
from urllib.request import Request,urlopen
from urllib.parse import urlencode
EXT='.mp3 .flac .m4a .mp4 .ogg .opus .wav .aiff .aif'.split()
def files(paths):
    for v in paths:
        p=Path(v).absolute()
        if p.is_dir():
            for d,dirs,names in os.walk(p):
                dirs[:]=[x for x in dirs if not os.path.isjunction(os.path.join(d,x))]
                for n in names:
                    if Path(n).suffix.lower() in EXT:yield Path(d)/n
        elif p.suffix.lower() in EXT:yield p
numbers=('TRACKNUMBER','DISCNUMBER')
def number(v):
    m=re.fullmatch(r'\s*(\d+)(?:\s*[/／]\s*\d+)?\s*',str(v))
    return str(int(m[1])) if m else v
def normalized(tags):
    out=dict(tags)
    for k in numbers:
        if k in out:out[k]=[number(x) for x in out[k]]
    return out
def first(tags,k):
    v=(tags.get(k) or [''])[0]
    return number(v) if k in numbers else v
def info(p):
    with taglib.File(str(p)) as f:
        return tuple(first(f.tags,k) for k in ('TITLE','ARTIST','ALBUM'))+(f.length,)+tuple(first(f.tags,k) for k in ('ALBUMARTIST','TRACKNUMBER','DISCNUMBER','DATE','GENRE','COMPOSER'))+(f.bitrate,f.sampleRate,time.strftime('%Y-%m-%d %H:%M',time.localtime(p.stat().st_mtime)))
def picture(data):
    with Image.open(io.BytesIO(data)) as im:
        if im.format not in ('PNG','JPEG') or im.width*im.height>36000000:raise ValueError('请使用 3600 万像素以内的 PNG / JPEG')
        im.verify()
        return taglib.Picture(data,'image/'+im.format.lower(),width=im.width,height=im.height)
def write(p,changes,pic=None,strip_totals=False):
    changes=normalized(changes)
    for k in numbers:
        if any(not x.isdecimal() for x in changes.get(k,[])):raise ValueError('音轨号和碟号请填写数字')
    if strip_totals:
        with taglib.File(str(p)) as original:
            clean=normalized(original.tags)
            for k in numbers:
                if k not in changes and clean.get(k)!=original.tags.get(k):changes[k]=clean[k]
    if not changes and pic is None:return
    stamp=p.stat().st_mtime_ns
    with tempfile.NamedTemporaryFile(dir=p.parent,suffix=p.suffix,delete=False) as tmp:q=Path(tmp.name)
    try:
        shutil.copy2(p,q)
        with taglib.File(str(q)) as f:
            for k,v in changes.items():
                if v:f.tags[k]=v
                else:f.tags.pop(k,None)
            if pic is not None:
                pics=list(f.pictures)
                if pics:pics.pop(next((i for i,a in enumerate(pics) if a.picture_type=='Front Cover'),0))
                f.pictures=([picture(pic)] if pic else [])+pics
            bad=f.save()
            if bad:raise ValueError('格式不支持 '+', '.join(bad))
        with taglib.File(str(q)) as f:
            for k,v in changes.items():
                if f.tags.get(k,[])!=v:raise ValueError('格式不支持或写入值变化 '+k)
            if pic and not any(x.data==pic for x in f.pictures):raise ValueError('封面写入失败')
            if pic==b'' and len(f.pictures)!=len(pics):raise ValueError('封面删除失败')
        if stamp!=p.stat().st_mtime_ns:raise ValueError('文件已被修改')
        os.replace(q,p)
    finally:q.unlink(missing_ok=True)
def cover(f):
    pics=f.pictures
    return next((x.data for x in pics if x.picture_type=='Front Cover'),pics[0].data if pics else b'')
def fetch(url):
    with urlopen(Request(url,headers={'User-Agent':'MeowTag/1.0 (Lyrico-Plugins; https://github.com/Replica0110/Lyrico-Plugins)'}),timeout=12) as r:
        data=r.read(16000001)
        if len(data)>16000000:raise ValueError('响应过大')
        return data
def lookup(source,title,artist):
    if source=='iTunes':
        items=json.loads(fetch('https://itunes.apple.com/search?'+urlencode(dict(term=title+' '+artist,entity='song',limit=15,country='us'))))['results']
        return [dict(title=x['trackName'],artist=x['artistName'],album=x.get('collectionName',''),date=x.get('releaseDate','')[:10],picUrl=x.get('artworkUrl100','').replace('100x100','1000x1000'),duration=x.get('trackTimeMillis',0)) for x in items]
