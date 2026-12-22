import tempfile,os,sys,shutil,time
from pathlib import Path
from unittest.mock import patch
import MeowTag as m
from test_all import children
from discover import filter_hits, pair, infer

def check(samples,d):
    os.environ['LOCALAPPDATA']=str(d)
    paths=[d/'01 - Band - Alpha.flac',d/'02.flac']
    for p in paths:
        shutil.copyfile(samples/'a.flac',p)
        m.write(p,dict(TITLE=[],ARTIST=[],ALBUM=[],TRACKNUMBER=[],DISCNUMBER=[]),b'')
    assert infer(paths[0])['artist']=='Band' and infer(paths[0])['title']=='Alpha'
    m.Image.new('RGB',(96,96),'blue').save(d/'cover.jpg')
    app=m.App();app.geometry('1100x750+5000+5000')
    errors=[]
    app.report_callback_exception=lambda *e:errors.append(e)
    m.mb.showerror=lambda *a,**k:errors.append(a)
    m.mb.showwarning=lambda *a,**k:print(a[0])
    m.mb.showinfo=lambda *a,**k:print(a[0])
    m.mb.askyesno=lambda *a,**k:True
    def pump():
        app.update()
        assert not errors,errors
    def choose(i):
        app.tree.selection_set(str(i));pump()
    def change(v):
        box=app.entry['TITLE'];box.delete(0,'end');box.insert(0,v)
    app.scan(paths)
    while app.busy:pump();time.sleep(.02)
    choose(0)
    assert '外置' in app.details['text']
    change('Alpha');choose(1);change('Beta');choose(0)
    assert len(app.drafts)==2 and app.entry['TITLE'].get()=='Alpha'
    assert app.tree.item('1','values')[0].startswith('●')
    app.history(False);assert len(app.drafts)==1
    app.history(True);assert len(app.drafts)==2
    m.mb.askyesnocancel=lambda *a,**k:None
    app.clear();assert len(app.db)==2
    assert not m.info(paths[0])[0]
    m.mb.askyesnocancel=lambda *a,**k:True
    real=m.drafts.write
    def broken(p,*args):
        if p==paths[1]:raise OSError('模拟文件被占用')
        real(p,*args)
    with patch.object(m.drafts,'write',broken):
        app.clear()
    assert len(app.db)==2 and list(app.drafts)==paths[1:] and m.info(paths[0])[0]=='Alpha'
    assert app.save(True) and m.info(paths[1])[0]=='Beta'
    app.all();pump();app.embed();assert app.save(True)
    app.purge();pump()
    app.history(False);assert not app.drafts
    app.history(True);assert app.save(True)
    for p in paths:
        with m.taglib.File(str(p)) as f:
            assert not f.tags and m.cover(f)==(d/'cover.jpg').read_bytes()
    links=pair(paths[::-1],app.db,[dict(trackNumber=i,trackName=str(i)) for i in (1,2)])
    assert [i for i,_ in links]==[1,0]
    choose(0);change('discarded');m.mb.askyesnocancel=lambda *a,**k:False
    app.clear();assert not app.db and not m.info(paths[0])[0]
    pump();app.destroy()
    q=dict(title='Archive',artist='Sakuzyo',album='test',duration=123000)
    hits=[dict(q,title=t,rating=95) for t in ['Arhive','Arhive','Archive (Live)','zzz']]
    assert len(filter_hits(q,hits,'标准'))==1
    assert not filter_hits(q,hits,'严格')
    assert len(filter_hits(q,hits,'宽松'))==3
    print('Drafts, direct save, partial failure, undo, covers, clear, pairing, modes passed')
if __name__=='__main__':
    with tempfile.TemporaryDirectory() as tmp:check(Path(sys.argv[1]),Path(tmp))
