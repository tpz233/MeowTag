import os,tempfile,time,traceback
from pathlib import Path
import MeowTag as M
import tkinter as tk
from tkinter import ttk
def children(w):
 for x in w.winfo_children():
    yield x
    yield from children(x)
def run():
 errors=[];warnings=[]
 app=M.App();app.withdraw()
 app.report_callback_exception=lambda typ,ex,tb:errors.append(ex)
 M.mb.showwarning=lambda *a,**kw:warnings.append(a)
 M.song=lambda p:dict(title=p.stem,artist='demo',album='test',duration=180000)
 app.sel=[Path(f'{i}.mp3') for i in range(3)]
 cases=[(65,180000),(99,180000),(99,190000)]
 M.search=lambda src,q,cfg:[dict(q,rating=cases[int(q['title'])][0],duration=cases[int(q['title'])][1])]
 app.online();app.update()
 w=next(x for x in app.winfo_children() if isinstance(x,tk.Toplevel))
 for box in [x for x in children(w) if isinstance(x,ttk.Combobox)][1:]:box.current(0)
 b={x.cget('text'):x for x in children(w) if isinstance(x,ttk.Button)}
 table=next(x for x in children(w) if isinstance(x,ttk.Treeview))
 def check():
    b['开始搜索'].invoke()
    for _ in range(200):
        app.update();time.sleep(.005)
        if 'disabled' not in b['开始搜索'].state():break
    print('error',list(map(str,errors)),'busy','disabled' in b['开始搜索'].state(),'status',[table.set(i,'title') for i in table.get_children()])
    assert not errors and 'disabled' not in b['开始搜索'].state() and 'disabled' not in b['写入勾选结果'].state()
    assert table.set('f2','title')=='1 条候选'
 check()
 assert [bool(table.set(i,'use')) for i in table.get_children()]==[False,True,False]
 cases[1]=(99,'invalid')
 check()
 assert not table.set('f1','use')
 cases[1]=(99,None)
 check()
 assert table.set('f1','use')
 app.destroy()
if __name__=='__main__':
 with tempfile.TemporaryDirectory() as d:
    os.environ['LOCALAPPDATA']=d;run()
