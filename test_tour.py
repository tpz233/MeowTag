import os, sys, shutil, time, tempfile
from pathlib import Path
import MeowTag as m

with tempfile.TemporaryDirectory() as tmp:
    os.environ['LOCALAPPDATA'] = tmp
    song = Path(tmp)/'Demo - Example.flac'
    shutil.copyfile(Path(sys.argv[1])/'a.flac', song)
    original = song.read_bytes()
    a = m.App()
    a.geometry('1100x740+5000+5000')
    t = a.tour
    errors = []
    a.report_callback_exception = lambda *e: errors.append(e)
    m.mb.showwarning = lambda *a, **k: None
    def pump(done=lambda:True):
        limit = time.monotonic()+8
        while True:
            a.update()
            assert not errors, errors
            if done(): return
            assert time.monotonic()<limit, t.step
            time.sleep(.025)
    def click(label):
        pump()
        b = t.target
        assert b['text']==label and b['style']=='Tour.TButton', (label,b['text'])
        assert b.winfo_viewable() and b.winfo_width()>30, label
        b.invoke()
        pump()
    a.guide()
    m.fd.askdirectory = lambda:''
    click('＋ 文件夹')
    assert t.step==1
    t.stop()
    assert a.folder_button['style']=='TButton'
    a.guide()
    m.fd.askdirectory = lambda:tmp
    click('＋ 文件夹')
    pump(lambda: not a.busy)
    click('全选')
    click('匹配')
    t.win.destroy()
    pump()
    assert t.step==3
    for found in (True,False):
        m.search = lambda src,q,cfg:[dict(q,rating=99)] if found else []
        a.guide()
        click('匹配')
        click('开始搜索')
        pump(lambda:t.step==5)
        click('全部展开' if found else '查询记录')
        if not found:
            next(w for w in t.win.winfo_children() if isinstance(w,m.tk.Toplevel)).destroy()
        click('关闭')
        assert not t.active and t.target is None
        assert song.read_bytes()==original
    a.destroy()
    print('Guide cancel, skip, resume, results, empty search, file preservation OK')
