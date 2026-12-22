import re,json
from difflib import SequenceMatcher
from urllib.parse import urlencode
from sources import simple,artist_similarity,clean_title
from core import fetch,info,Image,io

def infer(p):
    title,artist,album,seconds,*_=info(p)
    raw=re.sub(r'^(?:(?:cd|disc)\s*\d+[ ._-]+)?\d{1,3}[ .、_-]+','',p.stem,flags=re.I)
    parts=re.split(r'\s+[-–—]\s+',raw,1)
    if not title and len(parts)==2:artist=artist or parts[0]
    return dict(title=title or parts[-1] or p.stem,artist=artist,album=album,duration=round(seconds*1000))

def ratio(a,b):
    x,y=simple(a),simple(b)
    if not x or not y:return 0
    if x==y:return 1
    if min(len(x),len(y))<=2:return 0
    return SequenceMatcher(None,x,y,autojunk=False).ratio()

def versions(s):
    return set(re.findall(r'\b(?:live|remix|instrumental|karaoke|acoustic|remaster(?:ed)?|cover|edit|mix)\b|伴奏|现场|翻唱|纯音乐',s.casefold()))

def filter_hits(q,hits,mode):
    unique={}
    for h in hits:
        title=h.get('title') or ''
        if not title:continue
        try:dur=int(float(h.get('duration') or 0))
        except (TypeError,ValueError,OverflowError):continue
        ta=ratio(clean_title(q['title']),clean_title(title))
        ar=artist_similarity(q['artist'],h.get('artist',''))
        al=ratio(q['album'],h.get('album',''))
        gap=abs(dur-q['duration']) if dur and q.get('duration') else 0
        mismatch=versions(title)!=versions(q['title'])
        if mode!='宽松':
            strict=mode=='严格'
            if q['title']:
                if mismatch or ta<(.94 if strict else .76):continue
                if q['artist'] and ar<(.91 if strict else .66):continue
                if gap>(6000 if strict else 18000):continue
                if strict and q['album'] and al<.83:continue
                if ta<.94 and max(ar,al)<.72 and not (dur and q.get('duration') and gap<3000):continue
            elif max(ar,al)<(.9 if strict else .68) and not q.get('circle'):continue
        key=tuple(simple(h.get(k)) for k in ('title','artist','album'))+(round(dur/2000),)
        if key not in unique or h['rating']>unique[key]['rating']:unique[key]=h
    return sorted(unique.values(),key=lambda h:-h['rating'])

def external(p):
    for stem in ('cover','folder','front','album'):
        for ext in ('.jpg','.jpeg','.png','.webp'):
            f=p.parent/(stem+ext)
            if f.is_file() and f.stat().st_size<=16000000:
                try:
                    data=f.read_bytes()
                    with Image.open(io.BytesIO(data)) as im:
                        if im.width*im.height>36000000:continue
                        if im.format not in ('JPEG','PNG'):
                            out=io.BytesIO();im.convert('RGB').save(out,'PNG');data=out.getvalue()
                        else:im.verify()
                    return data
                except (OSError,ValueError,Image.DecompressionBombError):continue
    return b''

def itunes(op,**params):
    return json.loads(fetch('https://itunes.apple.com/'+op+'?'+urlencode(params)))['results']

def albums(term,country):
    return [r for r in itunes('search',term=term,entity='album',country=country,limit=35) if r.get('collectionId')]
def tracks(album,country):
    rows=itunes('lookup',id=album['collectionId'],entity='song',country=country,limit=200)
    return sorted([r for r in rows if r.get('trackName')],key=lambda r:(r.get('discNumber',1),r.get('trackNumber',0)))

def pair(paths,db,tracks):
    edges=[]
    for i,p in enumerate(paths):
        title,_,_,duration,_,track,disc,*_=db[p]
        m=re.match(r'(?:(?:cd|disc)?(\d+)[._-])?(\d{1,3})(?:\D|$)',p.stem,re.I)
        folder=re.fullmatch(r'(?:cd|disc|disk)\s*(\d+)',p.parent.name,re.I)
        num=track or (m[2] if m else '')
        cd=disc or (m[1] if m else '') or (folder[1] if folder else '')
        for j,x in enumerate(tracks):
            sim=ratio(title or clean_title(p.stem),x['trackName'])
            close=duration and x.get('trackTimeMillis') and abs(duration-x['trackTimeMillis']/1000)<=3
            number=bool(num and str(num).isdecimal() and int(num)==x.get('trackNumber'))
            if cd and cd.isdecimal() and int(cd)!=x.get('discNumber',1):continue
            score=(100*sim if sim>=.76 else 0)+45*number+25*bool(close)
            if score:edges.append((-score,i,j,'标题' if sim>=.76 else '音轨号' if number else '时长'))
    used=set();out={}
    for _,i,j,why in sorted(edges):
        if i not in out and j not in used:out[i]=(j,why);used.add(j)
    rest=iter(j for j in range(len(tracks)) if j not in used)
    return [out[i] if i in out else (next(rest,None),'按顺序，请核对') for i in range(len(paths))]
