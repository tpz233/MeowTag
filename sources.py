from core import *
import portable
from lyrics import fmt
from difflib import SequenceMatcher
from urllib.parse import urlparse
sources={'网易云音乐':'netease','QQ 音乐':'qq','酷狗音乐':'kugou','酷我音乐':'kuwo','汽水音乐':'soda','Apple Music':'apple','MusicBrainz':'musicbrainz','LrcShare':'lrcshare','LRCLIB':'lrclib','Musixmatch':'musixmatch','AMLL':'amll','Unison':'unison','SimpMusic':'simpmusic','LunaBeat':'lunabeat','Binimum':'binimum','lrc.red':'lrcred','PetitLyrics':'petitlyrics','Spotify':'spotify','iTunes':'itunes'}
caps=['tlc']*6+['tc','tlc','tl','tlc','tl','tl','tl','tl','l','tlc','l','tl','tc']
def choices(k):return [n for n,c in zip(sources,caps) if k in c]
def invoke(name,op,song,cfg):
    req=dict(title=song['title'],artist=song.get('artist',''),album=song.get('album',''),keyword=(song['title']+' '+song.get('artist','')).strip(),duration=song.get('duration',0),cloudOnly=bool(song.get('cloud_only')),page=1,pageSize=12,separator=' / ',config=cfg.get(name,{}),song=song)
    r=portable.run_node(name,op,json.dumps(req).encode())
    if r.returncode:raise ValueError(name+' 插件执行失败，请检查网络与插件配置')
    return json.loads(r.stdout) or []
def norm(s):return re.sub(r'[\W_]','',str(s or '').casefold())
def score(q,x):
    nums=[]
    for k,w in [('title',55),('artist',30),('album',10)]:
        if not simple(q.get(k)):continue
        a,b=q[k],x.get(k)
        sim=near(a,b)
        if k=='title':sim=max(sim,near(clean_title(a),clean_title(b)))
        if k=='artist':sim=artist_similarity(a,b)
        nums.append((sim,w))
    if q.get('duration') and x.get('duration'):nums.append((max(0,1-abs(q['duration']-float(x['duration']))/12000),10))
    return round(100*sum(a*b for a,b in nums)/max(1,sum(b for a,b in nums)))
def netease(q):
    url='https://music.163.com/api/'
    data=json.loads(fetch(url+'search/get/web?'+urlencode(dict(s=(q['title']+' '+q['artist']).strip(),type=1,limit=15,offset=0))))
    if str(data.get('code'))!='200':raise ValueError('业务码 '+str(data.get('code','未知'))[:8])
    result=data.get('result')
    if not isinstance(result,dict) or ('songs' not in result and result.get('songCount')!=0):raise ValueError('响应异常')
    hits=result.get('songs') or []
    if not hits:return []
    try:
        ids=json.dumps([x['id'] for x in hits],separators=(',',':'))
        hits=json.loads(fetch(url+'song/detail/?'+urlencode({'ids':ids}))).get('songs') or hits
    except Exception:pass
    out=[]
    for x in hits:
        album=x.get('album') or {}
        stamp=album.get('publishTime') or 0
        out.append(dict(id=str(x['id']),title=x['name'],artist=' / '.join(a['name'] for a in x['artists']),album=album.get('name',''),duration=x.get('duration',0),picUrl=(album.get('picUrl') or '').replace('http:','https:'),date=time.strftime('%Y-%m-%d',time.localtime(stamp/1000)) if stamp>0 else '',public=True))
    return out
def nettext(x):
    data=json.loads(fetch('https://music.163.com/api/song/lyric?'+urlencode(dict(id=x['id'],lv=1,tv=1,rv=1))))
    if str(data.get('code'))!='200':raise ValueError('歌词接口业务码 '+str(data.get('code','未知'))[:8])
    main=(data.get('lrc') or {}).get('lyric','')
    if not main:return ''
    result=main.splitlines()
    for k,label in [('tlyric','译：'),('romalrc','音：')]:
        for line in ((data.get(k) or {}).get('lyric') or '').splitlines():
            m=re.match(r'^(\[\d+:\d+(?:\.\d+)?\])(.+)',line)
            if m:result.append(m[1]+label+m[2])
    def timestamp(line):
        m=re.match(r'^\[(\d+):([\d.]+)\]',line)
        return int(m[1])*60+float(m[2]) if m else -1
    return '\n'.join(sorted(result,key=timestamp))

def raw_search(src,q,cfg):
    name=sources[src]
    if name=='itunes':hits=lookup('iTunes',q['title'],q['artist'])
    elif name=='binimum':
        data=json.loads(fetch('https://lyrics-api.binimum.org/?'+urlencode(dict(track=q['title'],artist=q['artist']))))
        hits=[dict(title=x.get('track_name') or q['title'],artist=x.get('artist_name') or q['artist'],album=x.get('album_name',''),duration=(x.get('duration') or 0)*1000,link=x['lyricsUrl']) for x in data.get('results',[])]
    elif name=='petitlyrics':
        hits=[dict(q,lyric=y) for y in invoke(name,'getLyrics',q,cfg)]
    else:
        if name=='spotify' and not cfg.get(name,{}).get('sp_dc'):raise ValueError('Spotify 需要插件授权配置')
        hits=invoke(name,'searchSongs',q,cfg)
    if isinstance(hits,dict):hits=hits.get('items') or hits.get('songs') or hits.get('results') or []
    return hits

import unicodedata
class Results(list):
    def __init__(self,items,notes):
        super().__init__(items)
        self.notes=notes

def simple(s):
    return norm(unicodedata.normalize('NFKC',str(s or '')))
def clean_title(s):
    s=unicodedata.normalize('NFKC',str(s or '')).strip()
    s=re.sub(r'^(?:cd\d+[- ._]+)?\d{1,3}(?:[.、_-]\s*|\s+-\s+)(?=\D)', '',s,flags=re.I)
    s=re.sub(r'\s*[\[(【][^\])】]*(?:official|audio|video|live|ver\.?|remaster|mix|伴奏|现场|版|feat\.)[^\])】]*[\])】]\s*',' ',s,flags=re.I)
    return s.strip() or str(s or '')
def near(a,b):
    left,right=simple(a),simple(b)
    if not left or not right:return 0
    if left==right:return 1.
    short,long=sorted((left,right),key=len)
    if len(short)>=3 and short in long and len(short)*3>=len(long):return .88
    return SequenceMatcher(None,left,right,autojunk=False).ratio()
def performers(s):
    return [v.strip() for v in re.split(r'\s+(?:feat\.?|ft\.?|and|x|with)\s+|[、,，;；&＆|]|\s*/\s*',str(s or ''),flags=re.I) if simple(v)][:10]
def artist_similarity(a,b):
    value=near(a,b)
    if value>=.99:return value
    return max([value]+[near(l,r) for l in performers(a) for r in performers(b) if min(len(simple(l)),len(simple(r)))>=2])
def reasons(q,x):
    result=[]
    if near(clean_title(q.get('title')),clean_title(x.get('title')))>=.74:result.append('歌名')
    if artist_similarity(q.get('artist'),x.get('artist'))>=.72:result.append('艺人')
    if near(q.get('album'),x.get('album'))>=.70:result.append('专辑')
    return result

def lookup_net(q,cfg,notes):
    try:
        result=invoke('netease','meowSearch',dict(q,cloud_only=any('插件主搜索 业务码' in n for n in notes)),cfg)
        notes.extend(result['notes'])
        hits=result['items']
        if hits:return hits
    except InterruptedError:raise
    except Exception as e:notes.append('网易云插件异常 '+type(e).__name__)
    if any('公开搜索 业务码' in n or '公开搜索 HTTP' in n for n in notes):return []
    try:
        hits=netease(q)
        notes.append('公开搜索 '+str(len(hits))+' 条')
        return hits
    except Exception as e:
        notes.append('公开搜索 '+failure(e))
        return []
def failure(e):
    if isinstance(e,ValueError) and str(e).startswith('业务码'):return str(e)
    if hasattr(e,'code'):return 'HTTP '+str(e.code)
    if isinstance(e,(TimeoutError,subprocess.TimeoutExpired)):return '超时'
    return type(e).__name__

def search(src,q,cfg):
    notes=[];found={};attempted=set()
    orig_title=q.get('title','');title=clean_title(orig_title)
    artist=q.get('artist','');album=q.get('album','')
    def run(t,a,al,label,extra=False):
        if portable.cancelled():raise InterruptedError('已停止搜索')
        key=(simple(t),simple(a),simple(al))
        if key in attempted or not simple(t):return
        attempted.add(key)
        req=dict(q,title=t,artist=a,album=al)
        notes.append(label)
        try:
            hits=lookup_net(req,cfg,notes) if src=='网易云音乐' else raw_search(src,req,cfg)
        except Exception as ex:
            if not extra:raise
            notes.append(failure(ex));return
        if src!='网易云音乐':notes.append(str(len(hits))+' 条')
        for h in hits:
            if not isinstance(h,dict):continue
            x=dict(h);fields=x.get('fields') or {}
            if not isinstance(fields,dict):fields={}
            for k in ['title','artist','album']:
                x[k]=str(x.get(k) or fields.get(k) or '')
            if not x['title']:continue
            try:
                dur=int(float(x.get('duration') or 0))
                if dur<0:raise ValueError()
            except (ValueError,OverflowError,TypeError):continue
            x['duration']=dur
            why=reasons(q,x)
            if extra and not why:continue
            x['basis']='·'.join(why) or '来源推荐'
            x['rating']=score(q,x)
            x['picUrl']=x.get('picUrl') or fields.get('cover_url') or ''
            if src=='PetitLyrics':identity=('lyric',str(x.get('lyric')))
            else:identity=x.get('id') or x.get('link') or (simple(x['title']),simple(x['artist']),simple(x['album']),dur,x.get('picUrl'))
            found.setdefault(str(identity),x)
    keyword=orig_title or album or artist
    run(keyword, ' '.join(dict.fromkeys(v for v in (artist,q.get('circle')) if v and v!=keyword)),album,'原始查询')
    def good():
        return any('歌名' in x['basis'] and (not (artist or album) or '艺人' in x['basis'] or '专辑' in x['basis']) for x in found.values())
    if not good() and src not in ('PetitLyrics',) and not any('HTTP 429' in n or '业务码 429' in n for n in notes):
        if src=='Binimum':
            run(title,(performers(artist) or [artist])[0],album,'简化查询',True)
        else:
            if simple(title)!=simple(orig_title) and artist:
                run(title,performers(artist)[0] if performers(artist) else artist,'','简化歌名与艺人',True)
            if not good():run(title,'','','仅歌名',True)
            if not good() and album:
                run(album,'','','专辑补搜',True)
            if not good() and artist and len(attempted)<4:
                run((performers(artist) or [artist])[0],'','','艺人补搜',True)
    ordered=sorted(found.values(),key=lambda x:(x['basis']=='来源推荐',-x['rating']))
    if not ordered and src=='网易云音乐':
        error=any(any(k in n for k in ('异常','失败','业务码','HTTP','超时','Error','无效')) for n in notes)
        notes.append('部分请求异常，无法确认曲库是否收录' if error else '查询成功，本次未找到候选')
    return Results(ordered,notes)


def textof(y):
    if isinstance(y,str):return y
    for k in ('rawTtml','rawPlainLrc','rawLrc','raw','text'):
        if isinstance(y.get(k),str) and y[k].strip():return y[k]
    lines=[]
    for k,prefix in [('original',''),('translated','译：'),('romanization','音：')]:
        for row in y.get(k) or []:
            if not isinstance(row,list) or len(row)<3:continue
            a,b,v=row[:3]
            if isinstance(v,list):
                v=''.join('<'+fmt(int(t))+'>'+str(txt) for t,e,txt in v)+'<'+fmt(int(b))+'>'
            if v:lines.append((int(a),'['+fmt(int(a))+']'+prefix+str(v)))
    return '\n'.join(x[1] for x in sorted(lines,key=lambda x:x[0]))
def remote(url):
    if urlparse(url).scheme not in ('http','https'):raise ValueError('需要 HTTP(S) 图片或歌词地址')
    return fetch(url)
def getly(src,x,cfg):
    return clean_lyrics(_lyrics(src,x,cfg))
def _lyrics(src,x,cfg):
    if src=='网易云音乐':
        if not x.get('public'):
            try:
                for y in invoke('netease','getLyrics',x,cfg):
                    text=textof(y)
                    if text:return text
            except Exception:pass
        return nettext(x)
    if src=='Binimum':return remote(x['link']).decode('utf-8-sig')
    if 'lyric' in x:return textof(x['lyric'])
    for y in invoke(sources[src],'getLyrics',x,cfg):
        text=textof(y)
        if text:return text
    return ''
def imagebytes(url):
    data=remote(url)
    with Image.open(io.BytesIO(data)) as im:
        if im.width*im.height>36000000:raise ValueError('图片尺寸过大')
        if im.format not in ('JPEG','PNG'):
            buf=io.BytesIO();im.convert('RGB').save(buf,'PNG');data=buf.getvalue()
    picture(data)
    return data
def song(p):
    from discover import infer
    return infer(p)
def preparematch(plan,cfg):
    changes={};pic=None;warn=[]
    for k,(src,x) in plan.items():
        try:
            if k=='t':
                vals={**(x.get('fields') or {}),**x}
                for key in ('title','artist','album','date','album_artist','track_number','disc_number','genre','composer'):
                    if vals.get(key):changes[key.replace('_','').upper()]=[str(vals[key])]
            if k=='l':
                s=getly(src,x,cfg)
                if not s:raise ValueError('没有歌词')
                changes['LYRICS']=[s]
            if k=='c':
                if not x.get('picUrl'):
                    covers=invoke(sources[src],'searchCovers',x,cfg)
                    if not covers:raise ValueError('没有封面')
                    valid=[a for a in covers if '专辑' in reasons(x,a) or ('艺人' in reasons(x,a) and '歌名' in reasons(x,a))]
                    if not valid:raise ValueError('没有与所选版本相符的封面')
                    hit=max(valid,key=lambda a:score(x,a))
                    x={**x,'picUrl':hit.get('picUrl') or hit.get('url')}
                pic=imagebytes(x['picUrl'])
        except Exception as e:warn.append(src+' '+str(e)[:100])
    if not changes and not pic:raise ValueError(' / '.join(warn) or '无可写内容')
    return changes,pic,' / '.join(warn)
def applymatch(p,plan,cfg):
    changes,pic,warn=preparematch(plan,cfg)
    write(p,changes,pic,strip_totals="t" in plan)
    return p,warn


# Strip only auxiliary labels at line starts, after timing marks or in TTML text.
def clean_lyrics(text):
    if not text:return ''
    if text.lstrip('\ufeff \r\n\t').startswith('<'):
        return re.sub(r'(<(?:[\w.-]+:)?(?:p|span)\b[^>]*>[ \t\r\n]*)[音译][：:][ \t\u3000]*',r'\1',text)
    marks=r'(?:\[\d+:\d+(?:[.:]\d+)?\]|\[\d+,\d+\]|<\d+:\d+(?:[.:]\d+)?>|\(\d+,\d+(?:,\d+)?\))'
    return re.sub(r'(?m)^(\ufeff?[ \t]*(?:'+marks+r'[ \t]*)*)[音译][：:][ \t\u3000]*',r'\1',text)
