import tkinter as tk
from tkinter import ttk,messagebox as mb
import io
from PIL import Image,ImageTk
from discover import albums,tracks,pair
from sources import imagebytes
from drafts import background

def open_browser(app,art_only=False):
    if not app.ready() or not app.hold():return
    paths=app.sel[:]
    win=tk.Toplevel(app);win.title('专辑与封面  ·  iTunes');win.transient(app);win.grab_set()
    win.geometry(f'{min(980,win.winfo_screenwidth()-50)}x{min(680,win.winfo_screenheight()-90)}')
    top=ttk.Frame(win,padding=10);top.pack(fill='x')
    ttk.Label(top,text='专辑 / 艺术家 / 社团  ').pack(side='left')
    query=ttk.Entry(top);query.pack(side='left',expand=True,fill='x')
    query.insert(0,app.entry['ALBUM'].get() or paths[0].parent.name)
    region=ttk.Combobox(top,values=['JP','CN','US','GB','TW','HK'],width=5,state='readonly')
    region.current(0);region.pack(side='left',padx=6)
    note=ttk.Label(win,text='输入关键词，选好地区后搜索。选中专辑即可预览封面。',padding=6)
    note.pack(fill='x')
    group=ttk.Frame(win,padding=8);group.pack(fill='x')
    box=tk.Listbox(group,height=9,exportselection=False,bg=app.ly['bg'],fg=app.ly['fg'])
    photo=ttk.Label(group,text='暂无封面',width=22,anchor='center')
    photo.pack(side='right',padx=10)
    scroll=ttk.Scrollbar(group,command=box.yview);scroll.pack(side='right',fill='y')
    box.config(yscrollcommand=scroll.set);box.pack(side='left',expand=True,fill='both')
    actions=ttk.Frame(win,padding=8);actions.pack(fill='x')
    view=ttk.Treeview(win,columns=('本地文件','配对依据','碟 / 轨','标题','艺术家'),show='headings',selectmode='browse')
    for col,width in zip(view['columns'],(245,138,76,226,150)):
        view.heading(col,text=col);view.column(col,width=width)
    sb=ttk.Scrollbar(win,command=view.yview);sb.pack(side='right',fill='y')
    view.config(yscrollcommand=sb.set);view.pack(fill='both',expand=True,padx=8,pady=6)
    results=[];rows=[];links=[];state={}
    def job(label,fn):
        try:return background(win,label,fn)
        except Exception as ex:note.config(text=f'{label}失败 · {ex}');return None
    def reset():
        rows.clear();links.clear();view.delete(*view.get_children())
        photo.config(image='',text='暂无封面');photo.image=None;state.clear()
    def search(e=None):
        term=query.get().strip()
        if not term:return note.config(text='请输入专辑名、艺术家或社团名')
        reset();results.clear();box.delete(0,'end')
        country=region.get().lower()
        results.extend(job('搜索专辑',lambda:albums(term,country)) or [])
        if not results:
            if '失败' not in note['text']:note.config(text='未找到专辑，请改用其他关键词或地区')
            return
        for x in results:box.insert('end',f"{x['collectionName']}   ·   {x['artistName']}   ·   {x.get('trackCount','?')} 首")
        state['country']=country
        note.config(text=f'找到 {len(results)} 张专辑，请选择一个版本')
    def select(e=None):
        if not box.curselection():return
        i=box.curselection()[0]
        if state.get('index')==i:return
        country=state['country'];reset();state.update(index=i,country=country)
        album=results[i];state['album']=album
        url=album.get('artworkUrl100','')
        note.config(text=album['collectionName'])
        if url:
            def get():
                try:return imagebytes(url.replace('100x100','1000x1000'))
                except Exception:return imagebytes(url)
            data=job('下载封面',get)
            if data:
                state['art']=data
                im=Image.open(io.BytesIO(data))
                note.config(text=f"{album['collectionName']}  ·  {im.width} × {im.height}  ·  {len(data)//1024} KB")
                im.thumbnail((150,150));photo.image=ImageTk.PhotoImage(im);photo.config(image=photo.image,text='')
    def draw():
        view.delete(*view.get_children())
        for i,(j,why) in enumerate(links):
            x=rows[j] if j is not None else {}
            view.insert('','end',iid=str(i),values=(paths[i].name,why if x else '跳过',f"{x.get('discNumber',1)} / {x.get('trackNumber','')}" if x else '',x.get('trackName',''),x.get('artistName','')))
    def match():
        if 'album' not in state:return note.config(text='先选中一张专辑')
        data=job('获取曲目',lambda:tracks(state['album'],state['country']))
        if data is None:return
        rows[:]=data;links[:]=pair(paths,app.db,rows);draw()
        note.config(text=f'本地 {len(paths)} 首，专辑 {len(rows)} 首。双击一行可更换曲目或跳过，顺序配对请仔细核对。')
    def adjust(e):
        rid=view.identify_row(e.y)
        if not rid:return
        i=int(rid);pop=tk.Toplevel(win);pop.transient(win);pop.grab_set();pop.title(paths[i].name)
        cb=ttk.Combobox(pop,state='readonly',width=54,values=['跳过']+[f"{j+1}  {x['trackName']} · {x.get('artistName','')}" for j,x in enumerate(rows)])
        cb.pack(padx=14,pady=10);cb.current(0 if links[i][0] is None else links[i][0]+1)
        def ok():
            j=cb.current()-1
            if j>=0:
                for u,v in enumerate(links):
                    if v[0]==j:links[u]=links[i];break
            links[i]=(j if j>=0 else None,'手动');draw();pop.destroy();win.grab_set()
        ttk.Button(pop,text='确定',command=ok).pack(pady=8)
        pop.protocol('WM_DELETE_WINDOW',lambda:(pop.destroy(),win.grab_set()))
    def apply(art):
        if art:
            if not state.get('art'):return note.config(text='请先选择有封面的专辑')
            plans={p:({},state['art']) for p in paths}
        else:
            plans={}
            for p,(j,_) in zip(paths,links):
                if j is None:continue
                x=rows[j]
                tags={key:[str(x[k])] for key,k in [('TITLE','trackName'),('ARTIST','artistName'),('ALBUM','collectionName'),('ALBUMARTIST','collectionArtistName'),('TRACKNUMBER','trackNumber'),('DISCNUMBER','discNumber')] if x.get(k)}
                plans[p]=(tags,None)
            if not plans:return note.config(text='请先配对曲目')
        app.push(plans);app.reload();app.stat.config(text=f'已暂存 {len(plans)} 首，保存全部前可继续编辑或撤销')
        win.destroy()
    ttk.Button(top,text='搜索专辑',command=search,style='Go.TButton').pack(side='left')
    query.bind('<Return>',search);box.bind('<<ListboxSelect>>',select);view.bind('<Double-1>',adjust)
    for text,cmd in [('使用此封面',lambda:apply(True)),('整专配对',match),('暂存配对标签',lambda:apply(False))]:
        ttk.Button(actions,text=text,command=cmd,style='Go.TButton' if text==('使用此封面' if art_only else '整专配对') else 'TButton').pack(side='left',padx=4)
    query.focus_set();query.selection_range(0,'end')
