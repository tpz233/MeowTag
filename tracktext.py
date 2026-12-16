"""Offline track list reader. Each record contains only nonempty tag values."""
import re
from collections import defaultdict, deque

FIELDS = dict(zip(
    'TRACKNUMBER DISCNUMBER TITLE ARTIST ALBUM COMPOSER MIXER ALBUMARTIST DATE GENRE COMMENT LYRICIST ARRANGER'.split(),
    '音轨号 碟号 标题 艺术家 专辑 作曲 混音 专辑艺术家 日期 流派 评论 作词 编曲'.split()))
aliases = {k.lower(): k for k in FIELDS}
aliases.update({v:k for k,v in FIELDS.items()})
for key, names in {
    'TRACKNUMBER':'no # tr track 曲序 曲目编号', 'DISCNUMBER':'disc cd disk 碟 CD号',
    'TITLE':'曲名 歌名 歌曲 tracktitle 曲目', 'ARTIST':'vocal vocals singer 歌手 演唱 歌唱 歌',
    'ALBUM':'专辑名 アルバム', 'COMPOSER':'music 作曲者', 'MIXER':'mix mixing',
    'DATE':'year 年份 发行日期', 'LYRICIST':'lyrics 作詞', 'ARRANGER':'arrange 編曲',
    'COMMENT':'注释 备注'
}.items():
    aliases.update({k.lower():key for k in names.split()})

def field(s):
    return aliases.get(re.sub(r'[\s._*]','',s.lower()))

def key(s):
    return re.sub(r'[\W_]','',s.casefold())

# Match separate duration tokens only. Leave embedded numbers and lyrics alone.
_time = r'(?:\d{1,2}[:：][0-5]\d|\d{1,3})[:：][0-5]\d'
_duration = re.compile(rf'(?:{_time}|[(（\[【]\s*{_time}\s*[)）\]】])')
_suffix = re.compile(rf'(?:\s{_time}|[(（\[【]\s*{_time}\s*[)）\]】])$')
_index = re.compile(r'(?i)(?:tr(?:ack)?\.?\s*)?(\d{1,3})\s*[.．、:：)）\-]?')
_dash = re.compile(r'\s+[-–—－]\s+')

def clean_duration(value):
    value=value.strip()
    if _duration.fullmatch(value):return ''
    return _suffix.sub('',value).rstrip()

def logical_lines(lines):
    pending=None
    for line in lines:
        if not line or _duration.fullmatch(line):continue
        number=_index.fullmatch(line)
        if number:
            pending=number[1]
            continue
        if pending is not None:
            # Never consume the next numbered track, heading or credit as a title.
            boundary=re.match(r'(?i)(?:\d{1,3}[.．、)）]|(?:disc|cd|disk)\s*\d|\W*track\s*list\b)',line)
            label=re.match(r'([^:：]{1,30})[:：]',line)
            if not boundary and not (label and field(label[1])) and '://' not in line:
                sep='|' if '|' in line else '\t' if '\t' in line else '. '
                line=pending+sep+line.lstrip('|')
            pending=None
        yield line

def split_song(text, tabular=False):
    text = re.sub(r'^【\d+】\s*','',text.strip())
    pair = _dash.split(text,1)
    if len(pair)==2:
        return dict(ARTIST=pair[0],TITLE=pair[1])
    parts = re.split(r'\s*[|\t]\s*|\s{2,}|\s+/\s+',text,1)
    if len(parts)==2:
        return dict(TITLE=parts[0],ARTIST=parts[1])
    # A single space is weak evidence. Keep artist collaborations together.
    m = re.search(r'\s+(?=\S+\s+(?:feat\.?|vs\.?|\+|&)\s+)',text,re.I)
    if not m and tabular:
        m = re.search(r'\s+(?=\S+$)',text)
    if m:
        return dict(TITLE=text[:m.start()],ARTIST=text[m.end():])
    return dict(TITLE=text)

def parse(text):
    lines=[line.strip().rstrip('\\').strip().strip('\ufeff') for line in text.splitlines()]
    lines=[re.sub(r'^(?:[-*•]\s+|#+\s+)','',x).replace('**','').strip() for x in lines if x]
    lines=list(logical_lines(lines))
    rows=[]; common={}; header=None; current=None; seen=set()
    tabular=any(re.match(r'^\d+\s{2,}',line) for line in lines)
    for i,line in enumerate(lines):
        if not line or '://' in line or re.fullmatch(r'[\s|:–-]+',line):continue
        disc=re.fullmatch(r'(?:disc|disk|cd)\s*[:：#-]?\s*(\d+)',line,re.I)
        if disc or re.fullmatch(r'\W*track\s*list\W*',line,re.I):
            if disc and len(disc[1])<=9:common['DISCNUMBER']=str(int(disc[1]))
            current=header=None
            continue
        if '|' in line or '\t' in line:
            cells=[x.strip() for x in line.strip('|').split('|' if '|' in line else '\t')]
            fields=[field(x) for x in cells]
            if 'TITLE' in fields and ('TRACKNUMBER' in fields or 'ARTIST' in fields):
                header=fields
                continue
            if not header:
                cells=[clean_duration(x) for x in cells if not _duration.fullmatch(x)]
                if not cells:continue
            if header:
                data={k:clean_duration(v) if k in ('TITLE','ARTIST') else v
                      for k,v in zip(header,cells) if k and v}
            elif (num:=_index.fullmatch(cells[0])) and len(cells)>=2:
                data={'TRACKNUMBER':num[1]}
                if len(cells)==2 or not any(cells[2:]):
                    data.update(split_song(cells[1]))
                else:
                    data.update(TITLE=cells[1],ARTIST=cells[2])
            elif not any(cells[1:]):
                single=re.fullmatch(r'(\d{1,3})[.．、)）]?\s+(.+)',cells[0])
                if not single:continue
                data=dict(split_song(single[2]),TRACKNUMBER=single[1])
            else:continue
        else:
            entry=re.fullmatch(r'([^:：]{1,30})[:：]\s*(.+)',line)
            if entry and field(entry[1]):
                k=field(entry[1])
                target=common if current is None or k=='DISCNUMBER' else current
                value=clean_duration(entry[2]) if k in ('TITLE','ARTIST') else entry[2].strip()
                if value:target[k]=value
                if k=='DISCNUMBER':current=None
                continue
            m=re.fullmatch(r'(?i)(?:tr(?:ack)?\.?\s*)?(\d{1,3})(?:\s*[.．、:：)）\-]\s*|\s+)(.+)',line)
            if not m:
                if i==0 and i+1<len(lines) and not entry and re.match(r'(?i)(disc|cd|track\s*list|\||\d{1,3}\W)',lines[i+1]):
                    common['ALBUM']=line
                continue
            title=clean_duration(re.sub(r'^【\d+】\s*','',m[2]))
            if not title:continue
            credits=i+1<len(lines) and field(re.split('[:：]',lines[i+1])[0]) in ('ARTIST','COMPOSER','MIXER','LYRICIST','ARRANGER')
            data={'TITLE':title} if credits or '【' in m[2] else split_song(title, tabular and title==m[2].strip())
            data['TRACKNUMBER']=m[1]
        current={**common,**{k:v for k,v in data.items() if v}}
        for k in ('TRACKNUMBER','DISCNUMBER'):
            if k in current:
                n=current.pop(k).split('/')[0].strip()
                if n.isdecimal() and len(n)<=9:current[k]=str(int(n))
        if current.get('TITLE'):rows.append(current)
    result=[]
    for row in rows:
        identity=tuple(key(row.get(k,'')) for k in ('ALBUM','DISCNUMBER','TRACKNUMBER','TITLE','ARTIST'))
        if identity in seen and 'TRACKNUMBER' in row:continue
        seen.add(identity);result.append(row)
    return result

def align(paths,db,rows):
    """Fixed file slots followed by surplus tracks. Never reuse a track."""
    slots=[None]*len(paths)
    remaining=set(range(len(rows)))
    indexes=defaultdict(deque)
    for j,row in enumerate(rows):
        n=row.get('TRACKNUMBER');d=row.get('DISCNUMBER')
        if n:
            indexes['number',n].append(j)
            if d:indexes['disc',d,n].append(j)
        if key(row['TITLE']):indexes['title',key(row['TITLE'])].append(j)
    hints=[]
    for p in paths:
        title,_,_,_,_,n,d,*_=db[p]
        prefix=re.match(r'^(\d{1,3})(?:\D|$)',p.stem)
        stem=re.sub(r'^\d{1,3}[\W_]+','',p.stem)
        hints.append((title,stem,n,d,str(int(prefix[1])) if prefix else ''))
    # If a zero-based list meets a one-based album, avoid shifting every file.
    offset=(len(paths)==len(rows) and bool(rows) and
            [r.get('TRACKNUMBER') for r in rows]==list(map(str,range(len(rows)))) and
            sorted(int(n or f or -1) for _,_,n,_,f in hints if (n or f).isdecimal())==list(range(1,len(rows)+1)))
    for mode in ('title','stem','disc','number','filename'):
        for i,(title,stem,n,d,f) in enumerate(hints):
            if slots[i]:continue
            num=f if mode=='filename' else n
            if offset and num.isdecimal() and (mode!='filename' or not n):num=str(int(num)-1)
            ident={'title':('title',key(title)),'stem':('title',key(stem)),
                   'disc':('disc',d,num),'number':('number',num),'filename':('number',num)}[mode]
            q=indexes.get(ident)
            if not q:continue
            while q and q[0] not in remaining:q.popleft()
            if not q or (mode in ('title','stem') and len(q)>1):continue
            j=q.popleft();remaining.remove(j)
            slots[i]=(rows[j],{'title':'标题','stem':'文件名','disc':'碟号+音轨','number':'音轨号','filename':'文件编号'}[mode])
    rest=iter(sorted(remaining))
    for i in range(len(slots)):
        if not slots[i]:
            j=next(rest,None)
            slots[i]=(rows[j],'列表顺序') if j is not None else ({},'未配对')
    return slots+[(rows[j],'多余曲目') for j in rest]
