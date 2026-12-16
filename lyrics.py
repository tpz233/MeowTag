import re,xml.etree.ElementTree as ET
formats=['普通 LRC','逐字 LRC','增强 LRC','TTML']
def ms(s):
    if s.endswith('ms'):return int(float(s[:-2]))
    v=0
    for x in s.rstrip('s').split(':'):v=v*60+float(x)
    return round(v*1000)
def fmt(t):
    return '%02d:%02d.%03d'%(t//60000,t//1000%60,t%1000)
pat=r'\d+:\d+(?:[.:]\d+)?'
def parse(s):
    rows=[];meta=[]
    if s.lstrip('\ufeff \n\t\r').startswith('<'):
        for p in ET.fromstring(s.strip()).iter():
            if p.tag.split('}')[-1]!='p':continue
            words=[];extras=[];line=p.text or ''
            for c in p:
                text=''.join(c.itertext())
                role=next((v for k,v in c.attrib.items() if k.split('}')[-1]=='role'),'')
                if role in ('x-translation','x-roman','x-romanization'):extras.append((role,text))
                else:
                    line+=text+(c.tail or '')
                    if 'begin' in c.attrib:
                        a=ms(c.get('begin'))
                        words.append((a,ms(c.get('end')) if c.get('end') else a+ms(c.get('dur','0')),text+(c.tail or '')))
            t=ms(p.get('begin')) if p.get('begin') else words[0][0] if words else None
            if t is None:raise ValueError('TTML 缺少起始时间')
            end=ms(p.get('end')) if p.get('end') else t+ms(p.get('dur','0'))
            rows.append((t,line.strip(),words,end,''))
            for role,text in extras:rows.append((t,text,[],end,role))
    else:
        for line in s.splitlines():
            line=line.strip()
            if not line:continue
            if re.match(r'^\[[a-zA-Z]+:',line):meta.append(line);continue
            m=re.match(r'^\[(\d+),(\d+)\](.*)',line)
            if m:
                t,d,body=m.groups()
                w=[(int(a),int(a)+int(b),x) for a,b,x in re.findall(r'\((\d+),(\d+)(?:,\d+)?\)(.*?)(?=\(\d+,\d+|\Z)',body)]
                if not w:raise ValueError('逐字格式应为 [起始,时长](起始,时长,0)字')
                role=''
                if w[0][2] in ('译：','音：'):
                    role='x-translation' if w.pop(0)[2]=='译：' else 'x-roman'
                rows.append((int(t),''.join(x[2] for x in w),w,int(t)+int(d),role));continue
            stamps=[]
            while (m:=re.match(r'^\[('+pat+r')\]',line)):
                stamps.append(ms(re.sub(r'^(\d+:\d+):',r'\1.',m[1])))
                line=line[m.end():]
            if not stamps:raise ValueError('缺少时间戳：'+line[:40])
            role=''
            for prefix,r in [('译：','x-translation'),('音：','x-roman')]:
                if line.startswith(prefix):role=r;line=line[len(prefix):]
            parts=re.split(r'<('+pat+r')>',line)
            w=[]
            if len(parts)>1:
                if parts[0]:w.append((stamps[0],ms(parts[1]),parts[0]))
                for i in range(1,len(parts),2):
                    if parts[i+1]:w.append((ms(parts[i]),ms(parts[i+2]) if i+2<len(parts) else 0,parts[i+1]))
            for t in stamps:rows.append((t,''.join(parts[::2]),w,0,role))
    if not rows:raise ValueError('没有可转换的歌词')
    return meta,rows
def convert(s,mode,order=0,sort=True):
    meta,rows=parse(s)
    if sort:rows.sort(key=lambda r:r[0])
    lookup={}
    next_t=None
    for t in reversed(sorted({r[0] for r in rows})):
        lookup[t]=next_t or t+4000
        next_t=t
    out=meta[:] if mode!=3 else []
    root=ET.Element('tt',{'xmlns':'http://www.w3.org/ns/ttml','xmlns:ttm':'http://www.w3.org/ns/ttml#metadata','xml:lang':'und','xml:space':'preserve'})
    div=ET.SubElement(ET.SubElement(root,'body'),'div')
    times={}
    for t,line,w,end,role in rows:
        n=times.get(t,0);times[t]=n+1
        if order and not role and n in (1,2):role=['x-translation','x-roman'][n-1 if order==1 else 2-n]
        if end<=t:end=w[-1][1] if w and w[-1][1]>t else lookup[t]
        prefix='译：' if role=='x-translation' else '音：' if role else ''
        if not w and mode in (1,2) and line:
            w=[(t+i*(end-t)//len(line),t+(i+1)*(end-t)//len(line),c) for i,c in enumerate(line)]
        w=[(a,b if b>a else max(a+1,w[i+1][0] if i+1<len(w) else end),x) for i,(a,b,x) in enumerate(w)]
        if mode==3:
            if role and n and parent.get('begin')==str(t)+'ms':
                ET.SubElement(parent,'span',{'ttm:role':role}).text=line
                continue
            parent=ET.SubElement(div,'p',begin=str(t)+'ms',end=str(end)+'ms')
            if w:
                for a,b,x in w:ET.SubElement(parent,'span',begin=str(a)+'ms',end=str(b)+'ms').text=x
            else:parent.text=line
        elif mode==1:
            out.append(f'[{t},{end-t}]'+(f'({t},0,0){prefix}' if prefix else '')+''.join(f'({a},{b-a},0){x}' for a,b,x in w or [(t,end,'')]))
        else:
            if mode==2 and w:line=''.join('<'+fmt(a)+'>'+x for a,b,x in w)+'<'+fmt(w[-1][1])+'>'
            out.append('['+fmt(t)+']'+prefix+line)
    return ET.tostring(root,encoding='unicode') if mode==3 else '\n'.join(out)


