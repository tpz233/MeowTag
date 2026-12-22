import MeowTag as M
from MeowTag import *
import tempfile,traceback
def children(w):
 for x in w.winfo_children():
    yield x
    yield from children(x)
def test():
 app=App();app.geometry('1200x720+5000+5000')
 errors=[];calls=[];written=[]
 def err(*a):errors.append(a);traceback.print_exception(*a)
 app.report_callback_exception=err
 mb.showwarning=lambda *args,**kw:None
 mb.askyesno=lambda *args,**kw:True
 M.song=lambda p:dict(title='test',artist='demo',album='',duration=100000)
 def fake(src,q,cfg):
    calls.append(src)
    if src=='Spotify':raise ValueError('offline')
    return [dict(q,rating={'QQ 音乐':99,'Binimum':100}.get(src,95),album=src)]
 M.search=fake
 M.preparematch=lambda plan,cfg:({k:x[0] for k,x in plan.items()},None,'')
 app.apply_plans=lambda plans,win:written.append(next(iter(plans.values()))[0]) or True
 app.run=lambda name,paths,fn:[fn(p) for p in paths]
 app.sel=[Path('test.mp3')]
 app.online();app.update()
 win=next(w for w in app.winfo_children() if isinstance(w,tk.Toplevel));win.geometry('1200x700+5000+5000')
 combos=[w for w in children(win) if isinstance(w,t.Combobox)]
 buttons={w.cget('text'):w for w in children(win) if isinstance(w,t.Button)}
 tree=next(w for w in children(win) if isinstance(w,t.Treeview))
 combos=combos[:3]
 assert len(combos)==3
 for k,w in zip('tlc',combos):
    assert '全部' in w['values']
    print(k,len(choices(k)))
    assert list(source_plan({k:'全部'}))==choices(k)
 def start(opt):
    calls.clear()
    for cb,x in zip(combos,opt):cb.set(x)
    buttons['开始搜索'].invoke()
    for _ in range(500):
        app.update();time.sleep(.005)
        if 'disabled' not in buttons['开始搜索'].state():break
    assert 'disabled' not in buttons['开始搜索'].state()
    assert len(calls)==len(set(calls))
    return {tree.item(i,'text'):i for i in tree.get_children('f0')}
 a=start(['全部','不匹配','不匹配']);assert set(calls)==set(choices('t'))
 a=start(['不匹配','全部','不匹配']);assert set(calls)==set(choices('l'))
 a=start(['不匹配','不匹配','全部']);assert set(calls)==set(choices('c'))
 a=start(['全部']*3)
 assert len(calls)==19 and len(a)==18
 print('auto',tree.set(a['QQ 音乐'],'use'),tree.set(a['Binimum'],'use'))
 assert tree.set(a['QQ 音乐'],'use')=='✓ 信息·封面'
 assert tree.set(a['Binimum'],'use')=='✓ 词'
 tree.see(a['酷狗音乐']);app.update()
 x,y,w,h=tree.bbox(a['酷狗音乐'],'#0')
 menu=next(w for w in win.winfo_children() if isinstance(w,tk.Menu))
 orig=tk.Menu.tk_popup;tk.Menu.tk_popup=lambda *a:None
 tree.event_generate('<Button-3>',x=x+45,y=y+5);app.update()
 tk.Menu.tk_popup=orig;menu.invoke(2);app.update()
 assert tree.set(a['酷狗音乐'],'use')=='✓ 封面'
 buttons['全部收起'].invoke();buttons['写入勾选结果'].invoke()
 assert written==[dict(t='QQ 音乐',l='Binimum',c='酷狗音乐')],written
 assert not errors
 print('PASS',written)
 app.destroy()
if __name__=='__main__':
 with tempfile.TemporaryDirectory() as d:
    os.environ['LOCALAPPDATA']=d;test()


