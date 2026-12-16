from tracktext import parse,align
from pathlib import Path
import tempfile,os,shutil,time,traceback
sample="""Acid Inkind
- **DISC 1**
| 01 | Baptism | NONAKA+CHIN |
| -- | --- | ---: |
| 02 | Windshear | NONAKA+CHIN |
| 03 | Sublime Solid Sharpness | NONAKA+CHIN |
| 04 | Air-Layer | WILLHOUS3 |
| 05 | Backblast | NONAKA+CHIN |"""
credits="""⚪︎Track list
1.【48101】フラッシュラヴ
Music：吐息.
Vocal：EVO+
Mix：uHei
2.【48102】Higher Higher
Music ：RED
Vocal：yoei.
MIX：uHei
Jacket Illustration：つのさめ
All Produce：式浦躁吾
[X Post Button](https://example.com/)"""
listing="""E0ri4 - Seventh Heaven 04:36
K-forest - Continuum 03:01
HYPERLOCK - LOST 03:46
Hum - Overwrite (Feat. SELENA) 04:15
ZERO - My Perserving Star 05:15
Hugs - Fire Eyes 05:37
Capturelight - Cysec 03:32
AIKA - DISTORTION THERAPY 03:48
takehirotei vs nm-y - Farewell, Remembrance 02:33
Evin a'k - Defender 03:08
KθZyo - Eidolon 03:07
BilliumMoto - Petal Shelter 02:52
Kara - Loose Ends (Feat. Stardust) 05:13
Ludicin - Ilvaite 06:30
XH - To Feel Genuine (Feat. Hatsune Miku) 06:20""".splitlines()
wrapped='\r\n'.join(f'{i}.\r\n{line}' for i,line in enumerate(listing,1))
def test_parse():
    expected=[]
    for i,line in enumerate(listing,1):
        artist,title=line.rsplit(' ',1)[0].split(' - ',1)
        expected.append(dict(TRACKNUMBER=str(i),TITLE=title,ARTIST=artist))
    for value in (wrapped,wrapped.replace('.\r\n','. '),wrapped.replace('\r\n','\n\n').replace(':','：')):
        assert parse(value)==expected,parse(value)
    for mark in ('03:01','03：01','（03：01）','[03:01]','1:03:01','03:01:01'):
        for text in ('2.\nK-forest - Continuum '+mark,'2. K-forest - Continuum\n'+mark,
                     '2.\nK-forest - Continuum\t'+mark,'| 02 | Continuum | K-forest | '+mark+' |',
                     '02\tContinuum\t'+mark+'\tK-forest','02\tContinuum\tK-forest '+mark):
            assert parse(text)==expected[1:2],(text,parse(text))
    assert parse('1.\n2.\nK-forest - Continuum（03：01）')==expected[1:2]
    assert parse('1.\nK-forest - At 03:01 in Paris 04:10')[0]['TITLE']=='At 03:01 in Paris'
    assert parse('1. Song 03:99')[0]['TITLE']=='Song 03:99'
    assert parse('1.\nSong\n03:01\nMusic：A\nVocal：B')[0]['ARTIST']=='B'
    assert parse('No.\tDuration\tArtist\tTitle\n2\t03:01\tK-forest\tContinuum')==expected[1:2]
    print('15 wrapped tracks, time formats, tables, credit lines OK')

    r=parse(sample)
    assert len(r)==5 and r[2]==dict(ALBUM='Acid Inkind',DISCNUMBER='1',TITLE='Sublime Solid Sharpness',ARTIST='NONAKA+CHIN',TRACKNUMBER='3'),r
    c=parse(credits.replace('\n','\\\n'))
    assert len(c)==2 and c[0]==dict(TITLE='フラッシュラヴ',TRACKNUMBER='1',ARTIST='EVO+',COMPOSER='吐息.',MIXER='uHei'),c
    assert c[1]['TITLE']=='Higher Higher' and c[1]['ARTIST']=='yoei.',c
    plain="""TRACKLIST
00   s-don     Dionysos
03   Garden of Abundance Maozon
06   Aphrodite's Child RUQOA
07   Ares YUKIYANAGI feat. 小井诗KyOAO
08   Rondo of the Lionhearted  Normal1zer feat. Sawako碎花子 & 深水怠Darara
17   To The Stars  Halv + AiSS feat. 鸠奈kobato"""
    r=parse('| 00 | s-don | Dionysos |\n| -- | -- | -- |\n'+plain)
    assert [x['TITLE'] for x in r]==['s-don','Garden of Abundance',"Aphrodite's Child",'Ares','Rondo of the Lionhearted','To The Stars'],r
    assert r[0]['TRACKNUMBER']=='0'
    assert parse('No.\tArtist\tTitle\n01\tA\tB')[0]['TITLE']=='B'
    assert parse('01  Zeus Blacklolita')[0]['ARTIST']=='Blacklolita'
    assert 'ARTIST' not in parse('01. A Song Title')[0]
    files=[Path('02.mp3'),Path('01.mp3')]
    db={p:('','','',1,'','','') for p in files}
    assert align(files,db,parse(sample))[0][0]['TITLE']=='Windshear'
    assert align(files,db,parse('00  A  X\n01  B  Y'))[0][0]['TITLE']=='B'
    print('parser and alignment OK')
def test_app(samples):
    import MeowTag as m
    def walk(w):
        for x in w.winfo_children():
            yield x
            yield from walk(x)
    def button(name):
        return next(x for x in walk(app) if isinstance(x,m.t.Button) and x.cget('text')==name)
    def pump():
        until=time.monotonic()+10
        app.update()
        while app.busy and time.monotonic()<until:
            time.sleep(.02);app.update()
        assert not app.busy and not errors,errors
    with tempfile.TemporaryDirectory() as tmp:
        os.environ['LOCALAPPDATA']=tmp
        errors=[]
        def err(*a):errors.append(a);traceback.print_exception(*a)
        m.mb.showwarning=lambda *a,**kw:errors.append(a)
        m.mb.showinfo=m.mb.showwarning
        m.mb.askyesno=lambda *a,**kw:True
        app=m.App();app.report_callback_exception=err;app.geometry('1200x720+5000+5000')
        pump()
        tr=app.tree
        initial=list(tr['displaycolumns'])
        x=tr.column(initial[0],'width')+25
        for event,pos in [('ButtonPress-1',25),('B1-Motion',x),('ButtonRelease-1',x)]:
            tr.event_generate('<'+event+'>',x=pos,y=10);app.update()
        assert list(tr['displaycolumns'])[:2]==initial[:2][::-1],(errors,tr['displaycolumns'])
        for event in ['ButtonPress-1','ButtonRelease-1']:tr.event_generate('<'+event+'>',x=25,y=10)
        assert app.key==4
        app.destroy()
        app=m.App();app.report_callback_exception=err;app.geometry('1200x720+5000+5000')
        pump()
        assert list(app.tree['displaycolumns'])[:2]==initial[:2][::-1]
        ps=[]
        for i in (1,2):
            p=Path(tmp)/f'0{i}.flac'
            shutil.copyfile(samples/'a.flac',p)
            m.write(p,{'GENRE':['keep'],'ALBUM':['old']});ps.append(p)
        app.scan(ps);pump()
        app.all();pump()
        assert len(app.sel)==2
        def edit_cell(tree,col,value,action='Return'):
            tree.xview_moveto(0);pump()
            x,y,w,h=tree.bbox('0',col)
            if x+w>tree.winfo_width():
                tree.xview_scroll(x-30,'units');pump()
                x,y,w,h=tree.bbox('0',col)
            for _ in range(2):
                for event in ('ButtonPress-1','ButtonRelease-1'):
                    tree.event_generate('<'+event+'>',x=x+15,y=y+h//2)
                    pump()
            box=next((x for x in tree.winfo_children() if isinstance(x,m.t.Entry)),None)
            assert box is not None,(col,tree.selection(),tree.bbox('0',col),errors)
            box.focus_force();pump()
            box.delete(0,'end');box.insert(0,value)
            if action:
                box.event_generate('<'+action+'>');pump()
            return box
        tr=app.tree
        edit_cell(tr,'标题','temporary','Escape')
        assert app.entry['TITLE'].get()!='temporary'
        edit_cell(tr,'艺术家','Updated artist')
        assert app.sel==ps[:1] and tr.set('0','艺术家')=='Updated artist'
        assert m.info(ps[0])[1]!='Updated artist'
        box=edit_cell(tr,'音轨','9/13')
        assert box.winfo_exists()
        box.delete(0,'end');box.insert(0,'09');box.event_generate('<Return>');pump()
        assert app.entry['TRACKNUMBER'].get()=='9'
        edit_cell(tr,'CD号','2','Control-s')
        assert m.info(ps[0])[5:7]==('9','2'),m.info(ps[0])
        assert m.info(ps[0])[1]=='Updated artist' and m.info(ps[1])[1]!='Updated artist'
        print('main inline keyboard, validation, single-track save OK')
        app.all();pump()
        app.online();pump()
        button('从文字中导入').invoke();pump()
        win=app.grab_current()
        next(x for x in walk(win) if isinstance(x,m.tk.Text)).insert('1.0',credits)
        button('识别并预览').invoke();pump()
        table=next(x for x in walk(win) if isinstance(x,m.t.Treeview))
        edit_cell(table,'ARTIST','preview artist')
        edit_cell(table,'DISCNUMBER','3')
        edit_cell(table,'TRACKNUMBER','77','Escape')
        assert table.set('0','TRACKNUMBER')=='1'
        assert table.set('0','ARTIST')=='preview artist'
        button('↓ 下移').invoke();button('↑ 上移').invoke()
        assert m.info(ps[0])[2]=='old'
        m.mb.askyesno=lambda *a,**kw:False
        button('确认写入').invoke();pump()
        assert app.grab_current()==win and m.info(ps[0])[0]!='フラッシュラヴ'
        m.mb.askyesno=lambda *a,**kw:True
        button('确认写入').invoke();pump()
        expected=parse(credits)
        expected[0].update(ARTIST='preview artist',DISCNUMBER='3')
        for p,row in zip(ps,expected):
            with m.taglib.File(str(p)) as f:
                assert f.tags['ALBUM']==['old'] and f.tags['GENRE']==['keep']
                assert all(f.tags[k]==[v] for k,v in row.items()),f.tags
            assert app.db[p][0]==row['TITLE']
        more=[]
        for i,line in enumerate(listing,1):
            songname=line.rsplit(' ',1)[0].split(' - ',1)[1]
            path=Path(tmp)/f'{i:02}.{songname}.flac'
            shutil.copyfile(samples/'a.flac',path)
            more.append(path)
        app.clear();pump()
        app.scan(more);pump()
        app.all();pump()
        assert len(app.sel)==15
        app.online();pump()
        button('从文字中导入').invoke();pump()
        win=app.grab_current()
        next(x for x in walk(win) if isinstance(x,m.tk.Text)).insert('1.0',wrapped.replace(':','：'))
        button('识别并预览').invoke();pump()
        table=next(x for x in walk(win) if isinstance(x,m.t.Treeview))
        assert len(table.get_children())==15
        for i,row in enumerate(parse(wrapped)):
            assert all(table.set(str(i),k)==v for k,v in row.items())
        button('确认写入').invoke();pump()
        for path,row in zip(more,parse(wrapped)):
            with m.taglib.File(str(path)) as f:
                assert all(f.tags[k]==[v] for k,v in row.items()),f.tags
        print('15 FLAC files preview, write and readback OK')
        app.destroy()
        print('column drag, sorting, persistence, preview, cancel, confirmed FLAC write and reload OK')
if __name__=='__main__':
    test_parse()
    import sys
    if len(sys.argv)>1:test_app(Path(sys.argv[1]))
