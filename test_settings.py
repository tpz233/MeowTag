import tempfile,os,time
from pathlib import Path
import MeowTag as m
import match_config,match_settings_ui

with tempfile.TemporaryDirectory() as temp:
    os.environ['LOCALAPPDATA']=temp
    a=m.App();a.geometry('1200x760+5000+5000')
    errors=[]
    a.report_callback_exception=lambda *e:errors.append(e)
    def pump():
        a.update()
        assert not errors,errors
    assert not a.settings_button.instate(['disabled'])
    cfg=match_config.load(a.matchfile)
    assert set(cfg['quick'].values())==set(cfg['match'].values())=={'网易云音乐'}
    win=match_settings_ui.open_settings(a);pump()
    assert len(win.source_checks)==len(m.sources)
    win.source_checks['Apple Music'].set(False,callback=True);pump()
    assert 'Apple Music' not in win.controls['match','t']['values']
    win.controls['quick','t'].set('全部')
    win.controls['match','l'].set('LRCLIB')
    win.save_settings();pump()
    cfg=match_config.load(a.matchfile)
    assert cfg['quick']['t']=='全部' and cfg['match']['l']=='LRCLIB'
    assert 'Apple Music' not in cfg['enabled']
    assert 'Apple Music' not in m.source_plan({'t':'全部','c':'Apple Music'},cfg['enabled'])
    assert m.source_plan({'t':'Apple Music'},[])=={}
    win=match_settings_ui.open_settings(a);pump()
    assert not win.source_checks['Apple Music'].get()
    cb=win.controls['quick','t']
    cb.set(cb['values'][-1])
    a.tk.call('ttk::combobox::Post',str(cb));pump()
    pop=a.tk.call('ttk::combobox::PopdownWindow',str(cb))
    assert float(a.tk.call(str(pop)+'.f.l','yview')[0])==0
    a.tk.call('ttk::combobox::Unpost',str(cb))
    win.destroy();a.settings_window=None
    calls=[]
    m.song=lambda p:dict(title='Example',artist='Demo',album='',duration=10000)
    m.search=lambda src,q,cfg:calls.append(src) or []
    a.sel=[Path('mock.flac')]
    a.online();pump()
    win=next(x for x in a.winfo_children() if isinstance(x,m.tk.Toplevel))
    def children(w):
        for c in w.winfo_children():
            yield c
            yield from children(c)
    combos=[w for w in children(win) if isinstance(w,m.t.Combobox)]
    assert [w.get() for w in combos[:3]]==['网易云音乐','LRCLIB','网易云音乐']
    assert all('Apple Music' not in w['values'] for w in combos[:3])
    buttons={w['text']:w for w in children(win) if isinstance(w,m.t.Button)}
    buttons['关闭'].invoke();pump()
    a.online('last');pump()
    end=time.monotonic()+10
    while len(set(calls))<2 and time.monotonic()<end:pump();time.sleep(.02)
    assert calls and 'Apple Music' not in calls,calls
    assert match_config.load(a.matchfile)==cfg
    a.destroy()
    print('Settings defaults, persistence, disable, source planning, popup at top, quick matching OK')
