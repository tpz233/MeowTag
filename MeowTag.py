from cell_editor import CellEditor
import columns, textimport_ui
import match_config, match_settings_ui, modern_ui
from sources import *
from concurrent.futures import ThreadPoolExecutor,as_completed
def source_plan(options,enabled=None):
    use={}
    for k,src in options.items():
        if src=='不匹配':continue
        for name in choices(k) if src=='全部' else [src]:
            if name in choices(k) and (enabled is None or name in enabled):
                use.setdefault(name,[]).append(k)
    return use

import ctypes,webbrowser
try:ctypes.windll.user32.SetProcessDPIAware()
except Exception:pass
from lyrics import formats,convert
import tkinter as tk
from tkinter import ttk as t, filedialog as fd, messagebox as mb, simpledialog
from tkinterdnd2 import TkinterDnD,DND_FILES
from PIL import ImageTk
import threading,queue,collections
keys='TITLE ARTIST ALBUM ALBUMARTIST DATE TRACKNUMBER DISCNUMBER GENRE COMPOSER COMMENT'.split()
labels='标题 艺术家 专辑 专辑艺术家 日期 音轨号 碟号 流派 作曲 评论'.split()
def btn(w,text,fn,primary=False):
    return modern_ui.Button(w,text=text,command=fn,style='Go.TButton' if primary else 'TButton')
def pack(w,side='left',**kw):
    w.pack(side=side,padx=3,**kw);return w
def bar(w):
    f=t.Frame(w);f.pack(fill='x',pady=5);return f
def combo(w,values,width):
    c=t.Combobox(w,values=values,state='readonly',width=width);c.current(0);modern_ui.top_dropdown(c);return pack(c)
def settext(w,s):
    w.delete('1.0','end');w.insert('1.0',s);w.edit_reset()
def content(w):return w.get('1.0','end-1c')
from walkthrough import Walkthrough
import drafts,discover,album_ui
class App(drafts.Drafts,TkinterDnD.Tk):
 def __init__(self):
    try:ctypes.windll.shell32.SetCurrentProcessExplicitAppUserModelID('MeowTag.Desktop')
    except Exception:pass
    super().__init__()
    icon=Path(__file__).with_name('MeowTag.ico')
    self.iconbitmap(default=str(icon))
    self.iconbitmap(str(icon))
    self.dpi=self.winfo_fpixels('1i')/96
    self.title('MeowTag 1.5.3 便携版   ·   音乐标签编辑器')
    self.geometry(f'{min(self.winfo_screenwidth()-40,int(1490*self.dpi))}x{min(self.winfo_screenheight()-86,int(900*self.dpi))}')
    self.minsize(max(950,int(810*self.dpi)),min(self.winfo_screenheight()-80,max(640,int(565*self.dpi))))
    self.option_add('*Font','{Microsoft YaHei UI} 9')
    self.s=t.Style();self.s.theme_use('clam')
    self.db={};self.visible=[];self.sel=[];self.busy=False;self.events=queue.Queue()
    base=Path(os.environ.get('LOCALAPPDATA','.'))
    self.pref=base/'MeowTag'/'theme.txt'
    legacy=base/'LyraTag'/'theme.txt'
    if not self.pref.exists() and legacy.is_file():
        try:self.pref.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(legacy,self.pref)
        except OSError:pass
    try:self.dark=self.pref.read_text()!='dark'
    except OSError:self.dark=False
    self.img=None;self.original=None;self.pic=None;self.pending=None;self.drag=None;self.cfg={}
    main=t.Frame(self,padding=(12,5));main.pack(fill='both',expand=True)
    h=bar(main)
    side=round(40*self.dpi)
    self.logo=pack(tk.Canvas(h,width=side,height=side,highlightthickness=0))
    with Image.open(icon) as im:self.cat=ImageTk.PhotoImage(im.ico.getimage(min(im.ico.sizes(),key=lambda v:abs(v[0]-side))))
    self.logo.create_image(side//2,side//2,image=self.cat)
    pack(t.Label(h,text='MeowTag',font=('Segoe UI',14,'bold')))
    def divider():t.Separator(h,orient='vertical').pack(side='left',fill='y',padx=8,pady=5)
    divider()
    self.theme=pack(btn(h,'',self.colors),'right')
    self.folder_button=pack(btn(h,'＋ 文件夹',lambda:self.scan([fd.askdirectory()])))
    pack(btn(h,'添加文件',lambda:self.scan(fd.askopenfilenames(filetypes=[('音频',' '.join('*'+x for x in EXT))]))))
    pack(btn(h,'清空列表',self.clear))
    pack(btn(h,'使用指南',self.guide),'right')
    self.settings_button=pack(btn(h,'匹配设置',lambda:match_settings_ui.open_settings(self)),'right')
    h=bar(main)
    self.actions=h
    self.quick=pack(btn(h,'一键匹配',lambda:self.online('last'),True))
    self.match_button=pack(btn(h,'匹配',self.online))
    pack(btn(h,'文字导入…',self.import_text))
    divider()
    self.matchfile=self.pref.with_name('match-sources.json')
    pack(btn(h,'替换封面',self.pick))
    pack(btn(h,'专辑与封面',lambda:album_ui.open_browser(self)))
    pack(btn(h,'清空标签',self.purge))
    pack(btn(h,'重命名',self.rename))
    self.exportmenu=tk.Menu(self,tearoff=0)
    for name,art in [('导出歌词',False),('导出封面',True)]:
        self.exportmenu.add_command(label=name,command=lambda art=art:self.export(art))
    exportbutton=pack(btn(h,'导出  ▾',lambda:self.exportmenu.tk_popup(exportbutton.winfo_rootx(),exportbutton.winfo_rooty()+exportbutton.winfo_height())))
    self.stat=t.Label(main,text='拖入文件或文件夹，选中歌曲后即可编辑或右键匹配',anchor='w')
    self.stat.pack(side='bottom',fill='x',pady=2)
    nav=bar(main);nav.pack_configure(side='bottom')
    self.mode=combo(nav,['歌曲','专辑','艺术家','文件夹'],8)
    self.group=combo(nav,['全部'],22)
    self.mode.bind('<<ComboboxSelected>>',lambda e:self.refresh(True))
    self.group.bind('<<ComboboxSelected>>',lambda e:self.refresh())
    pack(t.Label(nav,text='  搜索  '))
    self.query=pack(t.Entry(nav),fill='x',expand=True)
    self.query.bind('<KeyRelease>',self.delay)
    self.reset_button=pack(btn(nav,'重置',self.reset));self.select_button=pack(btn(nav,'全选',self.all))
    body=t.Frame(main);body.pack(fill='both',expand=True)
    right=t.Frame(body,width=max(370,int(385*self.dpi)));right.pack(side='left',fill='y',padx=(0,12));right.pack_propagate(False)
    left=t.Frame(body);left.pack(fill='both',expand=True)
    cols='文件名 长度 路径 格式 标题 艺术家 专辑艺术家 专辑 音轨 CD号 日期 流派 作曲 比特率 采样率 修改时间'.split()
    self.tree=t.Treeview(left,columns=cols,displaycolumns=[cols[j] for j in (0,4,5,7,1,3,8,10,6,9,11,12,13,14,2,15)],show='headings',selectmode='extended')
    for i,(n,l) in enumerate(zip(cols,[184,58,125,55,165,142,120,155,52,46,85,100,110,85,88,146])):
        self.tree.heading(n,text=n,anchor='w',command=lambda i=i:self.sort(i));self.tree.column(n,width=int(l*self.dpi),minwidth=35,stretch=False)
    x=t.Scrollbar(left,command=self.tree.xview,orient='horizontal');x.pack(side='bottom',fill='x')
    y=t.Scrollbar(left,command=self.tree.yview);y.pack(side='right',fill='y')
    self.tree.configure(yscrollcommand=y.set,xscrollcommand=x.set);self.tree.pack(fill='both',expand=True)
    self.colpress,self.colmove,self.colrelease=columns.install(self.tree,self.pref.with_name('columns.json'),self.sort)
    self.tree.bind('<<TreeviewSelect>>',self.select)
    self.tree.bind('<Button-3>',self.context,add='+')
    self.tree.bind('<Shift-F10>',self.context)
    self.bind('<Control-m>',lambda e:self.online('last'))
    self.tree.bind('<Control-a>',lambda e:self.all())
    self.cellkeys=dict(zip(cols[4:13], 'TITLE ARTIST ALBUMARTIST ALBUM TRACKNUMBER DISCNUMBER DATE GENRE COMPOSER'.split()))
    self.cells=CellEditor(self.tree,lambda msg:self.stat.config(text=msg))
    self.tree.bind('<Double-1>',self.edit_cell)
    self.tree.bind('<ButtonPress-1>',self.begin)
    self.tree.bind('<Control-B1-Motion>',self.motion)
    self.tree.bind('<Shift-ButtonPress-1>',self.begin)
    self.tree.bind('<Control-ButtonPress-1>',self.begin)
    self.tree.bind('<B1-Motion>',self.motion)
    self.tree.bind('<ButtonRelease-1>',self.end)
    self.edges=[tk.Frame(self.tree,bg='#339bf5') for _ in range(4)]
    self.empty=t.Frame(self.tree,style='Sheet.TFrame',padding=16)
    self.symbol=tk.Canvas(self.empty,width=88,height=76,highlightthickness=0);self.symbol.pack()
    self.prompt=t.Label(self.empty,text='拖入音乐文件或文件夹',style='Title.TLabel');self.prompt.pack(pady=(8,4))
    self.hint=t.Label(self.empty,text='拖入会替换列表，添加会保留现有歌曲',style='Hint.TLabel');self.hint.pack()
    t.Label(self.empty,text='选中歌曲后右键匹配，或粘贴曲目表导入标签',style='Hint.TLabel').pack(pady=4)
    btn(self.empty,'选择文件夹',lambda:self.scan([fd.askdirectory()]),True).pack(pady=16)
    self.empty.place(relx=.5,rely=.46,anchor='center')
    self.desc=t.Label(right,text='尚未选择歌曲',anchor='w');self.desc.pack(side='bottom',fill='x',pady=3)
    tail=bar(right);tail.pack_configure(side='bottom')
    pack(btn(tail,'撤销',lambda:self.history(False)))
    pack(btn(tail,'重做',lambda:self.history(True)))
    self.allbtn=pack(btn(tail,'保存全部 (0)',lambda:self.save(True)))
    pack(btn(tail,'保存选中',self.save,True),fill='x',expand=True)
    self.tabs=t.Notebook(right);self.tabs.pack(fill='both',expand=True)
    a,b,c,d=[t.Frame(self.tabs,padding=8) for i in range(4)]
    for tab,n in zip((a,b,c,d),['标签','歌词','封面','自定义']):self.tabs.add(tab,text=n)
    self.entry={}
    for i in range(4):a.columnconfigure(i,weight=1,uniform='field')
    for i,(k,n) in enumerate(zip(keys,labels)):
        row,col,span=[(0,0,4),(1,0,4),(2,0,4),(4,0,2),(3,0,1),(3,1,1),(3,2,1),(3,3,1),(4,2,2),(5,0,4)][i]
        t.Label(a,text=n,style='Field.TLabel').grid(row=row*2,column=col,columnspan=span,sticky='w',padx=2)
        self.entry[k]=t.Entry(a,width=4);self.entry[k].grid(row=row*2+1,column=col,columnspan=span,sticky='ew',padx=2,pady=(0,3))
        self.entry[k].bind('<KeyRelease>',lambda e:self.paint_draft())
    a.rowconfigure(12,weight=1)
    self.mini=t.Label(a,text='拖入封面图片',anchor='center',width=1,style='Hint.TLabel')
    self.mini.grid(row=12,column=0,columnspan=2,sticky='nsew',padx=2,pady=(7,0))
    self.mini.bind('<Button-1>',lambda e:self.tabs.select(2))
    self.coverbox=t.Frame(a);self.coverbox.grid(row=12,column=2,columnspan=2,sticky='ew',padx=9)
    self.details=t.Label(self.coverbox,text='主封面',anchor='center',style='Field.TLabel');self.details.pack(fill='x',pady=3)
    btn(self.coverbox,'替换封面',self.pick).pack(fill='x',pady=2)
    self.mini.bind('<Configure>',self.fitart)
    self.smallimg=None
    line=bar(b);self.fmt=combo(line,formats,10)
    pack(btn(line,'转换',self.convert));pack(btn(line,'导入',self.importlyric));pack(btn(line,'另存',self.savelyric))
    line=bar(b);self.order=combo(line,['同刻原顺序','原文 / 译 / 音','原文 / 音 / 译'],13)
    pack(btn(line,'按时间整理',lambda:self.convert(True)))
    for txt,step in [('↑',-1),('↓',1)]:pack(btn(line,txt,lambda step=step:self.move(step)))
    line=bar(b)
    pack(btn(line,'去掉「音：」「译：」',self.striplabels))
    pack(t.Label(line,text='无逐字时间时按字符均分',style='Field.TLabel'))
    self.ly=tk.Text(b,undo=True,wrap='word',padx=9,pady=8,width=1);self.ly.pack(fill='both',expand=True)
    self.art=t.Label(c,anchor='center',text='无封面');self.art.pack(fill='both',expand=True)
    line=bar(c);pack(btn(line,'替换封面',self.pick,True));pack(btn(line,'移除主封面',lambda:self.stage(b'')))
    pack(btn(line,'撤销替换',self.undoart))
    artbar=bar(c)
    pack(btn(artbar,'嵌入目录封面',self.embed))
    pack(btn(artbar,'在线搜索封面',lambda:album_ui.open_browser(self,True)))
    row=bar(c);pack(btn(row,'Music Hoarders 搜索',self.coversearch));pack(btn(row,'粘贴图片或链接',self.pasteart))
    t.Label(d,text='每行一个 字段名=值，可重复字段名以写入多值。\n删除整行可移除字段。多选时显示共同字段。').pack(anchor='w',pady=8)
    self.extra=tk.Text(d,undo=True,width=1,padx=9,pady=8);self.extra.pack(fill='both',expand=True)
    self.colors()
    self.drop_target_register(DND_FILES)
    self.dnd_bind('<<Drop>>',self.drop)
    self.bind('<F1>',self.about)
    self.logo.config(cursor='hand2');self.logo.bind('<Button-1>',self.about)
    self.bind('<Control-s>',lambda e:self.save())
    self.protocol('WM_DELETE_WINDOW',self.leave)
    self.thumbjob=None;self.thumbside=None
    self.init_drafts()
    self.enable_actions()
    self.tour=Walkthrough(self,main)
    self.tip=None
    for w,note in zip([w for w in self.actions.winfo_children() if isinstance(w,t.Button)],[
        'Ctrl+M · 按上次的来源联网搜索，搜索不会写入','选择歌曲信息、歌词和封面的来源，或调整单曲关键词',
        '粘贴专辑曲目表，在本地识别并预览','选择本地图片，按 Ctrl+S 写入','搜索整张专辑，自动配对并获取封面','暂存删除文字标签，保留音频和图片','预览批量重命名模板','导出已保存的歌词或封面']):
        w.bind('<Enter>',lambda e,n=note:self.explain(n))
        w.bind('<Leave>',lambda e:self.hide_tip())
        w.bind('<ButtonPress-1>',lambda e:self.hide_tip())
 def explain(self,note):
    self.hide_tip()
    if self.busy:return
    self.tip=t.Label(self.actions,text=note if self.sel else '请先在列表选中歌曲，Ctrl+A 可全选',style='Field.TLabel')
    self.tip.pack(side='left',padx=8)
 def hide_tip(self):
    if self.tip is not None:self.tip.destroy();self.tip=None
 def enable_actions(self):
    for w in self.actions.winfo_children():
        if isinstance(w,t.Button):w.configure(state='normal' if self.sel and not self.busy else 'disabled')
 def guide(self):
    self.tour.start()
 def import_text(self):
    if self.ready():textimport_ui.open_import(self,self,self.sel[:])
 def context(self,e):
    if self.busy or self.drag:return
    if e.keysym=='F10':
        x,y=self.tree.winfo_rootx()+30,self.tree.winfo_rooty()+45
        if not self.sel:return self.stat.config(text='请先选择歌曲')
    else:
        if self.tree.identify_region(e.x,e.y)!='cell':return
        i=self.tree.identify_row(e.y)
        if not i:return
        if i not in self.tree.selection():self.tree.selection_set(i)
        self.select()
        if i not in self.tree.selection():return 'break'
        self.tree.focus(i)
        x,y=e.x_root,e.y_root
    menu=tk.Menu(self,tearoff=0)
    for opt in ('bg','fg','activebackground','activeforeground'):menu[opt]=self.exportmenu[opt]
    for title,k in [('一键匹配','last'),('只匹配歌曲信息','t'),('只匹配歌词','l'),('只匹配封面','c')]:
        menu.add_command(label=title,command=lambda k=k:self.online(k))
    menu.add_command(label='匹配',command=self.online)
    menu.add_command(label='专辑与封面…',command=lambda:album_ui.open_browser(self))
    menu.add_command(label='嵌入目录封面',command=self.embed)
    menu.add_command(label='清空标签…',command=self.purge)
    menu.add_separator()
    for title,fn in [('从文字中导入…',self.import_text),('替换封面…',self.pick),('批量重命名…',self.rename),('导出歌词…',lambda:self.export(False)),('导出封面…',lambda:self.export(True))]:
        menu.add_command(label=title,command=fn)
    if hasattr(self,'rowmenu'):self.rowmenu.destroy()
    self.rowmenu=menu
    menu.tk_popup(x,y)
    return 'break' 
 def paint_draft(self,restore=False):
    if len(self.sel)!=1 or self.sel[0] not in self.db:return
    p=self.sel[0]
    selected=self.tree.selection()
    if len(selected)==1 and int(selected[0])<len(self.visible) and self.visible[int(selected[0])]==p:
        row=selected[0]
    elif restore:
        try:row=str(self.visible.index(p))
        except ValueError:return
    else:return
    if not self.tree.exists(row):return
    self.tree.item(row,values=self.values(p))
    if restore or not self.original:return
    for col,key in self.cellkeys.items():
        value=self.entry[key].get()
        if value!=self.original[0][keys.index(key)]:self.tree.set(row,col,value)
 def edit_cell(self,e):
    tr=self.tree
    if self.busy:return 'break'
    if tr.identify_region(e.x,e.y)!='cell':return self.begin(e)
    row=tr.identify_row(e.y)
    pos=tr.identify_column(e.x)
    if not row or not pos:return 'break'
    col=tr['displaycolumns'][int(pos[1:])-1]
    key=self.cellkeys.get(col)
    if not key:return self.begin(e)
    p=self.visible[int(row)]
    if self.sel!=[p] or tr.selection()!=(row,):return 'break'
    field=self.entry[key]
    def apply(value):
        if self.sel!=[p]:return
        field.delete(0,'end');field.insert(0,value)
        self.paint_draft();self.dirty_hint()
        self.stat.config(text='已修改 '+col+'    ·    Ctrl+S 保存到文件')
    self.stat.config(text='编辑 '+col+'    ·    Enter 接受    ·    Esc 取消    ·    Ctrl+S 保存到文件')
    return self.cells.start(row,col,key,field.get(),apply)
 def begin(self,e):
    self.cells.finish()
    tr=self.tree
    if self.busy:return 'break'
    if tr.identify_region(e.x,e.y) in ('heading','separator'):return self.colpress(e)
    tr.focus_set()
    row=tr.identify_row(e.y)
    if e.state&1 and row and tr.focus():
        lo,hi=sorted((int(row),int(tr.focus())))
        tr.selection_set([str(i) for i in range(lo,hi+1)])
        return 'break'
    self.drag=(e.x,e.y,int(row) if row else len(self.visible),set(tr.selection()) if e.state&4 else set(),tr.yview()[0])
    self.moved=False;self.timer=None
    return 'break'
 def motion(self,e):
    if not self.drag:return self.colmove(e)
    if self.timer:self.after_cancel(self.timer);self.timer=None
    tr=self.tree
    x,y,start,old,scroll=self.drag
    if not self.moved and abs(e.x-x)+abs(e.y-y)<4:return 'break'
    self.moved=True
    h=tr.winfo_height();top=int(32*self.dpi)
    if e.y>=h-12 or e.y<=top:
        tr.yview_scroll(1 if e.y>=h-12 else -1,'units')
        self.timer=self.after(60,lambda:self.motion(e))
    a=max(1,min(e.x,x));b=max(top,min(h-1,e.y))
    y0=max(top,min(h-1,y+round((scroll-tr.yview()[0])*len(self.visible)*self.rh)))
    w=abs(e.x-x)+1
    for edge,pos in zip(self.edges,[(a,b,w,1),(a,y0,w,1),(a,min(y0,b),1,abs(b-y0)+1),(a+w,min(y0,b),1,abs(b-y0)+1)]):
        edge.place(x=pos[0],y=pos[1],width=pos[2],height=pos[3])
    end=tr.identify_row(b)
    if not end and b<=top+2:end=str(round(tr.yview()[0]*len(self.visible)))
    end=int(end) if end else len(self.visible)
    lo,hi=sorted((start,end))
    tr.selection_set(list(old|{str(i) for i in range(lo,min(len(self.visible),hi+1))}))
    return 'break'
 def end(self,e):
    if not self.drag:return self.colrelease(e)
    x,y,i,old,_=self.drag
    self.drag=None
    if self.timer:self.after_cancel(self.timer)
    for edge in self.edges:edge.place_forget()
    if i<len(self.visible):self.tree.focus(str(i))
    if not self.moved:
        if i<len(self.visible):old.symmetric_difference_update([str(i)])
        self.tree.selection_set(list(old))
    self.select()
    return 'break'
 def drop(self,e):
    paths=self.tk.splitlist(e.data)
    if self.busy or not paths:return 'refuse_drop'
    if len(paths)==1 and Path(paths[0]).suffix.lower() in ('.jpg','.jpeg','.png','.webp','.bmp') and Path(paths[0]).is_file():
        if not self.ready():return 'refuse_drop'
        self.stage(Path(paths[0]).read_bytes());return 'copy'
    if not self.discard():return 'refuse_drop'
    self.db.clear();self.sel=[];self.enable_actions();self.original=None;self.reset();self.reload()
    self.scan(paths);return 'copy'
 def values(self,p):
    a,b,c,d,aa,track,disc,date,genre,composer,br,sr,mod=self.db[p]
    patch=self.drafts.get(p,({},None))[0]
    a,b,aa,c,track,disc,date,genre,composer=[(' | '.join(patch[k]) if k in patch else v) for k,v in zip('TITLE ARTIST ALBUMARTIST ALBUM TRACKNUMBER DISCNUMBER DATE GENRE COMPOSER'.split(),(a,b,aa,c,track,disc,date,genre,composer))]
    return (('● ' if p in self.drafts else '')+p.name,'%02d:%02d'%(int(d)//60,int(d)%60),str(p.parent),p.suffix[1:].upper(),a,b,aa,c,track,disc,date,genre,composer,str(br)+' kb/s',str(sr)+' Hz',mod)
 def sort(self,k):
    if self.busy:return
    self.rev=not getattr(self,'rev',False) if getattr(self,'key','')==k else False;self.key=k
    def val(p):
        if k in (1,13,14):return self.db[p][{1:3,13:10,14:11}[k]]
        return tuple((0,int(n)) if n.isdecimal() else (1,n) for n in re.split(r'(\d+)',self.values(p)[k].casefold()))
    self.db={p:self.db[p] for p in sorted(self.db,key=val,reverse=self.rev)}
    self.refresh()
 def coversearch(self):
    if not self.ready():return
    artist=self.entry['ALBUMARTIST'].get() or self.entry['ARTIST'].get()
    album=self.entry['ALBUM'].get()
    if not album:
        album=simpledialog.askstring('Music Hoarders','请输入专辑名',initialvalue=self.entry['TITLE'].get())
        if not album:return
    self.tabs.select(2)
    webbrowser.open('https://covers.musichoarders.xyz/?'+urlencode(dict(artist=artist,album=album)))
 def pasteart(self):
    if not self.ready():return
    from PIL import ImageGrab
    im=ImageGrab.grabclipboard()
    if isinstance(im,Image.Image):
        b=io.BytesIO();im.save(b,'PNG');self.stage(b.getvalue());return
    if isinstance(im,list) and im:
        data=Path(im[0]).read_bytes();self.stage(data);return
    url=self.clipboard_get().strip()
    if not url.startswith(('https://','http://')):raise ValueError('请复制封面图片或图片地址')
    self.stage(imagebytes(url))

 def colors(self):
    self.dark=not self.dark
    if getattr(self,'initialized',False):
        self.pref.parent.mkdir(parents=True,exist_ok=True);self.pref.write_text('dark' if self.dark else 'light')
    self.initialized=True
    bg,fg,surf,accent,sel,dim,line,alt,head=('#14171e','#edf1fa','#1d212b','#5269dd','#334783','#a6b3ca','#333a4b','#202530','#282f3d') if self.dark else ('#f0f3f9','#1b2943','#ffffff','#405bc7','#dbe6ff','#586988','#d6deed','#f7f9fd','#e5ebf6')
    self.theme.config(text='浅色模式' if self.dark else '深色模式')
    s=self.s
    font=('Microsoft YaHei UI',9)
    bold=(*font,'bold')
    s.configure('.',background=bg,foreground=fg,fieldbackground=surf,bordercolor=line,lightcolor=bg,darkcolor=bg,arrowcolor=dim,font=font,focuscolor=accent)
    s.configure('Field.TLabel',foreground=dim,padding=(0,2))
    s.configure('Title.TLabel',foreground=fg,background=surf,font=('Microsoft YaHei UI',13,'bold'))
    s.configure('Hint.TLabel',background=surf,foreground=dim)
    s.configure('Sheet.TFrame',background=surf)
    s.configure('TNotebook',borderwidth=0,tabmargins=0)
    s.configure('TNotebook.Tab',background=bg,foreground=dim,padding=(12,6),borderwidth=0)
    s.map('TNotebook.Tab',background=[('selected',surf),('active',head)],foreground=[('selected',fg)])
    s.configure('TButton',width=0,borderwidth=0,background=surf,lightcolor=surf,darkcolor=surf,padding=(9,6),relief='flat')
    s.map('TButton',background=[('active',sel)],foreground=[('disabled',dim)])
    s.configure('Go.TButton',background=accent,foreground='white',font=bold)
    s.map('Go.TButton',background=[('active','#5975ec')])
    self.rh=round(31*self.dpi)
    s.configure('Treeview',background=surf,rowheight=self.rh,borderwidth=0,fieldbackground=surf)
    s.configure('Treeview.Heading',background=head,foreground=dim,font=bold,padding=(7,7),relief='flat',lightcolor=head,darkcolor=head)
    s.map('Treeview.Heading',background=[('active',sel)])
    s.map('Treeview',background=[('selected',sel)],foreground=[('selected',fg)])
    self.tree.tag_configure('odd',background=alt);self.tree.tag_configure('even',background=surf)
    s.configure('TScrollbar',background=line,troughcolor=bg,borderwidth=0,arrowsize=12)
    self.exportmenu.config(bg=surf,fg=fg,activebackground=sel,activeforeground=fg)
    for k in ['TEntry','TCombobox']:
        s.configure(k,padding=(6,4),insertcolor=fg,lightcolor=surf,darkcolor=surf)
        s.map(k,bordercolor=[('focus',accent)],fieldbackground=[('readonly',surf)],foreground=[('readonly',fg)])
    for w in [self.ly,self.extra]:w.config(bg=surf,fg=fg,insertbackground=fg,relief='flat',selectbackground=sel,selectforeground=fg)
    self.logo.config(bg=bg)
    c=self.symbol;c.config(bg=surf);c.delete('all')
    c.create_oval(15,5,81,71,fill=head,outline='')
    c.create_oval(7,5,73,71,fill=accent,outline='')
    for r in [17,23,28]:c.create_oval(40-r,38-r,40+r,38+r,outline='#738bee')
    c.create_oval(30,28,50,48,fill=surf,outline='')
    c.create_oval(37,35,43,41,fill=accent,outline='')
    self.stat.config(foreground=dim)
    self.desc.config(foreground=dim)

    modern_ui.repaint(self)
 def delay(self,e):
    if self.pending:self.after_cancel(self.pending)
    self.pending=self.after(220,self.refresh)
 def reset(self):
    self.query.delete(0,'end');self.refresh(True)
 def clear(self):
    if not self.busy and self.discard():self.db.clear();self.sel=[];self.enable_actions();self.reset();self.reload()
 def all(self):
    if not self.busy:self.tree.selection_set(self.tree.get_children())
 def refresh(self,groups=False):
    m=self.mode.current()
    def group(p,v):return (str(p.parent) if m==3 else v[3-m] if m else '') or '未知'
    if groups:
        self.group.config(values=['全部']+sorted({group(p,v) for p,v in self.db.items()}) if m else ['全部']);self.group.current(0)
    g=self.group.get();q=self.query.get().casefold().split()
    visible=[p for p,v in self.db.items() if (self.group.current()==0 or group(p,v)==g) and all(x in (' '.join(v[:3])+' '+str(p)).casefold() for x in q)]
    selected=set(self.sel)
    if not selected.issubset(set(visible)) and not self.hold():
        self.mode.current(0);self.query.delete(0,'end');return self.refresh(True)
    self.tree.delete(*self.tree.get_children());self.visible=visible
    ids=[]
    for i,p in enumerate(visible):
        self.tree.insert('','end',iid=str(i),values=self.values(p),tags=('odd' if i%2 else 'even',))
        if p in selected:ids.append(str(i))
    self.tree.selection_set(ids)
    self.paint_draft()
    if not visible:
        self.prompt.config(text='没有符合条件的歌曲' if self.db else '拖入音乐文件或文件夹')
        self.hint.config(text='请调整搜索内容或重置筛选' if self.db else '拖入会替换列表，添加会保留现有歌曲')
    if visible:self.empty.place_forget()
    else:self.empty.place(relx=.5,rely=.46,anchor='center')
    self.stat.config(text=f'显示 {len(visible)} 首   /   共 {len(self.db)} 首    ·    选中歌曲后右键匹配，Ctrl+A 全选')
    self.tour.sync()
 def select(self,e=None):
    if self.drag or self.busy:return
    paths=[self.visible[int(i)] for i in self.tree.selection()]
    if paths==self.sel or self.busy:return
    if not self.hold():
        old=set(self.sel);self.tree.selection_set([str(i) for i,p in enumerate(self.visible) if p in old]);return
    self.paint_draft(restore=True)
    self.sel=paths;self.enable_actions();self.reload()
    self.stat.config(text=f'已选 {len(paths)} 首    ·    列表 {len(self.visible)} 首    ·    总时长 {int(sum(self.db[p][3] for p in paths))//60} 分钟    ·    Ctrl 拖动追加框选')
    self.tour.sync()
 def snapshot(self):
    return ([x.get() for x in self.entry.values()],content(self.ly),content(self.extra))
 def about(self,event=None):
    win=tk.Toplevel(self);win.title('MeowTag 1.5.3  ·  便携版');win.transient(self)
    f=t.Frame(win,padding=15);f.pack(fill='both',expand=True)
    t.Label(f,text='MeowTag 1.5.3   /   Windows x64',font=('Segoe UI',14,'bold')).pack(anchor='w')
    t.Label(f,text='内置 Node.js 24.24.0 和 curl 8.24.0   ·   无需另行安装').pack(anchor='w',pady=8)
    t.Label(f,text='搜索插件与开发工具来自 Replica0110 及 Lyrico-Plugins 贡献者。',wraplength=635).pack(anchor='w')
    link=t.Label(f,text='github.com/Replica0110/Lyrico-Plugins  ↗',cursor='hand2',foreground='#679af2')
    link.pack(anchor='w',pady=3)
    link.bind('<Button-1>',lambda e:webbrowser.open('https://github.com/Replica0110/Lyrico-Plugins'))
    t.Label(f,text='上游声明限个人学习与技术交流，禁止商用。授权范围待澄清。',wraplength=635).pack(anchor='w')
    t.Label(f,text='主程序采用 GNU GPL 3.0。软件不附带担保。',wraplength=635).pack(anchor='w')
    root=portable.ROOT
    docs={'第三方组件及修改声明':root/'THIRD_PARTY_NOTICES.md','上游免责声明与插件说明':root/'plugins'/'README.md',
          'Lyrico-Plugins · Apache-2.0':root/'plugins'/'LICENSE','构建与对应源码':root/'BUILD.md'}
    docs.update({p.name:p for p in sorted((root/'licenses').iterdir()) if p.is_file()})
    files=list(docs.values())
    picker=combo(bar(f),list(docs),54)
    text=tk.Text(f,width=74,height=15,wrap='word',padx=10,pady=8,bg=self.ly.cget('bg'),fg=self.ly.cget('fg'))
    scroll=t.Scrollbar(f,command=text.yview);scroll.pack(side='right',fill='y');text.config(yscrollcommand=scroll.set);text.pack(fill='both',expand=True)
    def load_license(e=None):
        text.config(state='normal');text.delete('1.0','end')
        text.insert('end',files[picker.current()].read_text('utf8',errors='replace'));text.config(state='disabled')
    picker.bind('<<ComboboxSelected>>',load_license);load_license()
 def leave(self):
    if self.busy or self.grab_current() is not None:return
    if self.grab_current() is None and self.discard():self.destroy()
 def shared(self,read_tags=True):
    common={};data=b'';notice=''
    for i,p in enumerate(self.sel):
        with taglib.File(str(p)) as f:
            if read_tags:
                tags=normalized(f.tags)
                for k,v in self.drafts.get(p,({},None))[0].items():
                    if v:tags[k]=v
                    else:tags.pop(k,None)
                if not i:common=tags
                elif common:common={k:v for k,v in common.items() if tags.get(k)==v}
            if not notice:
                draft=self.drafts.get(p,({},None))[1]
                current=cover(f) if draft is None else draft
                kind='草稿' if draft is not None else '内嵌'
                if not current and draft is None:
                    current=discover.external(p)
                    if current:kind='目录外置'
                if not i:self.artkind=kind
                elif kind!=self.artkind:self.artkind='多种来源'
                if not i:data=current
                elif current!=data:
                    notice='部分歌曲没有封面' if not current or not data else '所选歌曲的封面不同'
                    data=b''
                del current
        if notice and not common:break
    if not data and not notice and len(self.sel)>1:notice='所选歌曲均无封面'
    return common,data,notice
 def reload(self):
    try:common,data,notice=self.shared()
    except Exception as ex:
        self.sel=[];self.enable_actions();common={};data=b'';notice='';mb.showerror('读取失败',str(ex))
    self.desc.config(text=(self.sel[0].name if len(self.sel)==1 else f'已选择 {len(self.sel)} 首歌曲'))
    for k,x in self.entry.items():
        x.delete(0,'end');x.insert(0,' | '.join(common.pop(k,[])))
    settext(self.ly,first(common,'LYRICS'));common.pop('LYRICS',None)
    self.custom={k:v for k,v in common.items() if all('\n' not in a and '\r' not in a for a in v)}
    settext(self.extra,'\n'.join(k+'='+a for k,v in self.custom.items() for a in v))
    self.showpic(data,notice);self.pic=None;self.original=self.snapshot()
    if data:self.details.config(text=self.artkind+'  ·  '+self.details['text'])
    self.dirty_hint()
 def showpic(self,data,notice=''):
    if self.thumbjob:self.after_cancel(self.thumbjob);self.thumbjob=None
    self.thumbside=None
    self.pic=data;self.img=None;self.thumb=None;self.smallimg=None
    self.mini.config(image='',text=notice or '拖入封面图片');self.details.config(text='主封面')
    self.art.config(image='',text=notice or '无封面')
    if data:
        try:
            with Image.open(io.BytesIO(data)) as im:
                size=im.size
                self.details.config(text=f'{im.format}   ·   {len(data)//1024} KB\n{size[0]} × {size[1]}')
                im.draft('RGB',(320,320));im.thumbnail((335,350));self.img=ImageTk.PhotoImage(im);self.art.config(image=self.img)
                self.smallimg=im.copy();self.fitart()
        except Exception:self.art.config(text='无法预览')
 def fitart(self,e=None):
    if self.smallimg is None:return
    side=max(1,min(int(170*self.dpi),self.mini.winfo_height()-6,self.mini.winfo_width()-6))
    if self.thumbjob:self.after_cancel(self.thumbjob);self.thumbjob=None
    if side==self.thumbside:return
    if e is not None:
        self.thumbjob=self.after(85,self.fitart);return
    self.thumbside=side
    im=self.smallimg.copy();im.thumbnail((side,side),Image.Resampling.LANCZOS)
    self.thumb=ImageTk.PhotoImage(im);self.mini.config(image=self.thumb)
 def stage(self,data):
    if not self.ready():return
    if data:
        with Image.open(io.BytesIO(data)) as im:
            if im.width*im.height>36000000:raise ValueError('图片尺寸过大')
            if im.format not in ('JPEG','PNG'):
                out=io.BytesIO();im.convert('RGBA').save(out,'PNG');data=out.getvalue()
        picture(data)
    if not self.hold():return
    self.showpic(data,'' if data else '主封面待移除')
    self.capture()
    if self.tabs.index('current')!=0 or self.mini.winfo_height()<80:self.tabs.select(2)
    action='替换' if data else '移除'
    self.stat.config(text=f'已预览    ·    将{action} {len(self.sel)} 首歌曲的主封面    ·    按 Ctrl+S 保存')
 def undoart(self):
    if not self.ready() or not self.hold():return
    before={p:self.drafts[p] for p in self.sel if p in self.drafts and self.drafts[p][1] is not None}
    after={p:((tags,None) if tags else None) for p,(tags,_) in before.items()}
    if not before:return self.stat.config(text='没有待撤销的封面修改')
    for p,v in after.items():
        if v:self.drafts[p]=v
        else:self.drafts.pop(p,None)
    self.past.append((before,after));self.future.clear();self.reload();self.repaint(after)
 def embed(self):
    if not self.ready() or not self.hold():return
    images={folder:discover.external(folder/'track') for folder in {p.parent for p in self.sel}}
    plans={p:({},images[p.parent]) for p in self.sel if images[p.parent]}
    if not plans:return mb.showinfo('未找到封面','请在歌曲目录放置 cover、folder、front 或 album 图片。')
    self.push(plans);self.reload()
    self.stat.config(text=f'已暂存目录封面 {len(plans)} 首，跳过 {len(self.sel)-len(plans)} 首。保存后嵌入。')
 def pick(self):
    if not self.ready():return
    p=fd.askopenfilename(title='替换所选歌曲的主封面',filetypes=[('封面图片','*.jpg *.jpeg *.png *.webp *.bmp')])
    if p:self.stage(Path(p).read_bytes())
 def convert(self,organize=False):
    s=content(self.ly)
    mode=self.fmt.current()
    if organize:mode=3 if s.lstrip().startswith('<') else 1 if re.search(r'\[\d+,\d+\]',s) else 2 if re.search(r'<\d+:',s) else 0
    new=convert(s,mode,self.order.current())
    self.ly.edit_separator();self.ly.replace('1.0','end',new);self.ly.edit_separator()
 def move(self,d):
    i=int(self.ly.index('insert').split('.')[0])-1
    lines=content(self.ly).split('\n')
    if 0<=i+d<len(lines):
        lines[i],lines[i+d]=lines[i+d],lines[i];self.ly.replace('1.0','end','\n'.join(lines));self.ly.mark_set('insert',f'{i+d+1}.0');self.ly.see('insert')
 def striplabels(self):
    old=content(self.ly);new=clean_lyrics(old)
    if new!=old:
        self.ly.edit_separator();self.ly.replace('1.0','end',new);self.ly.edit_separator()
        self.stat.config(text='已清除歌词行首标记，按 Ctrl+S 保存')
    else:self.stat.config(text='当前歌词没有可清除的行首标记')
 def importlyric(self):
    p=fd.askopenfilename()
    if p:
        try:s=Path(p).read_text('utf-8-sig')
        except UnicodeError:s=Path(p).read_text('gb18030')
        settext(self.ly,s)
 def savelyric(self):
    s=content(self.ly);p=fd.asksaveasfilename(defaultextension='.ttml' if s.lstrip().startswith('<') else '.lrc')
    if p:Path(p).write_text(s,'utf8')
 def report_callback_exception(self,typ,value,tb):mb.showerror('操作失败',str(value))
 def ready(self):
    if self.busy:self.stat.config(text='请等待当前任务完成');return False
    if not self.sel:self.stat.config(text='请先在列表选中歌曲，Ctrl+A 可全选');return False
    return True
 def scan(self,paths):
    paths=[v for v in paths if v]
    if not paths:return
    if self.busy:return mb.showinfo('处理中','请等待当前任务完成后再添加')
    self.run('扫描',files(paths),lambda p:p)
 def run(self,name,paths,fn):
    self.busy=True
    if self.pending:self.after_cancel(self.pending);self.pending=None
    self.stat.config(text=name+'…')
    self.locked=[]
    def lock(w):
        for child in w.winfo_children():
            if isinstance(child,(t.Entry,t.Button,t.Treeview,tk.Text,t.Combobox)):
                self.locked.append((child,child.cget('state') if not isinstance(child,t.Treeview) else None))
                if isinstance(child,t.Treeview):child.state(['disabled'])
                else:child.config(state='disabled')
            elif isinstance(child,(t.Frame,t.Notebook)):lock(child)
    lock(self)
    def work():
        errors=[];count=0;skipped=0;failures=0;seen=set(self.db) if name=='扫描' else set()
        try:
            for p in paths:
                if p in seen:skipped+=1;continue
                seen.add(p)
                try:
                    result=fn(p)
                    if isinstance(result,tuple):
                        result,warn=result
                        if warn:errors.append(f'{p.name} 未匹配 {warn}')
                    if result is not None:self.events.put(('row',p,result,info(result)))
                    count+=1
                except Exception as ex:
                    if isinstance(ex,ValueError) and str(ex) in ('目标已存在','无内容'):skipped+=1
                    else:failures+=1
                    errors.append(f'{p.name}  {ex}')
                if (count+len(errors))%10==0 or name=='联网匹配':self.events.put(('status',f'{name}  {count}   ·   {p.name}'))
        except Exception as e:failures+=1;errors.append(str(e))
        finally:self.events.put(('end',name,count,errors,failures,skipped))
    threading.Thread(target=work,daemon=True).start()
    self.after(30,self.tick)
 def tick(self):
    try:
        deadline=time.perf_counter()+0.006
        while not self.events.empty() and time.perf_counter()<deadline:
            event,*a=self.events.get()
            if event=='row':
                p,q,v=a
                if p!=q:self.db.pop(p,None)
                self.db[q]=v
            elif event=='status':self.stat.config(text=a[0])
            else:
                name,n,errors,failures,skipped=a;self.busy=False
                for w,s in self.locked:
                    if s is None:w.state(['!disabled'])
                    else:w.config(state=s)
                if name in ('保存','联网匹配','文字导入','重命名'):
                    self.original=None;self.sel=[p for p in self.sel if p in self.db];self.reload()
                if name not in ('导出歌词','导出封面'):self.refresh(True)
                self.enable_actions()
                self.stat.config(text=f'{name}完成   ·   成功 {n}   ·   失败 {failures}   ·   跳过 {skipped}   ·   音乐库 {len(self.db)} 首'+('   ·   选中歌曲后右键匹配' if name=='扫描' and n else ''))
                if name=='扫描' and not n and not errors and not skipped:self.stat.config(text='没有新增歌曲，请检查文件格式或确认歌曲是否已在列表中')
                if errors:mb.showwarning(name,f'{len(errors)} 条提醒，最多显示前 12 条\n\n'+'\n'.join(errors[:12]))
    finally:
        if self.busy:self.after(35,self.tick)
 def delta(self):
    old,ly,extra=self.original
    fields,newly,newextra=self.snapshot()
    changes={k:[a.strip() for a in v.split(' | ') if a.strip()] for k,v,prev in zip(keys,fields,old) if v!=prev}
    if newly!=ly:changes['LYRICS']=[newly] if newly else []
    if extra!=newextra:
        new={}
        for line in newextra.splitlines():
            if not line.strip():continue
            k,sep,v=line.partition('=');k=k.strip().upper()
            if not sep or not k or k in keys+['LYRICS']:raise ValueError('自定义字段格式错误或重复：'+line)
            new.setdefault(k,[]).append(v)
        for k in self.custom.keys()|new.keys():
            if self.custom.get(k)!=new.get(k):changes[k]=new.get(k,[])
    return changes,self.pic
 def apply_plans(self,plans,parent):
    if not self.hold():return False
    merged={}
    for p,(fields,pic) in plans.items():
        prior,art=self.drafts.get(p,({},None))
        merged[p]=({**prior,**fields},art if pic is None else pic)
    self.push(plans);self.reload()
    return self.flush(merged)
 def export(self,art):
    if not self.ready():return
    folder=fd.askdirectory()
    if not folder:return
    def one(p):
        with taglib.File(str(p)) as f:
            if art:
                data=cover(f);ext='.png' if data.startswith(b'\x89PNG') else '.jpg' if data.startswith(b'\xff\xd8') else '.bin'
            else:
                s=first(f.tags,'LYRICS');data=s.encode();ext='.ttml' if s.lstrip().startswith('<') else '.lrc'
            if not data:raise ValueError('无内容')
            for i in range(10000):
                path=Path(folder)/(p.stem+(f' ({i})' if i else '')+ext)
                try:
                    with path.open('xb') as out:out.write(data)
                    return
                except FileExistsError:continue
            raise ValueError('同名文件过多')
    self.run('导出封面' if art else '导出歌词',self.sel[:],one)
 def rename(self):
    if not self.ready() or not self.hold():return
    pattern=simpledialog.askstring('批量重命名','可用 {艺术家} {标题} {专辑} {音轨号} {原名}\n自动保留扩展名，同名跳过',initialvalue='{艺术家} - {标题}')
    if not pattern:return
    def dest(p):
        with taglib.File(str(p)) as f:
            vals={l:first(f.tags,k) for l,k in zip(labels,keys)}
        vals['原名']=p.stem
        name=re.sub(r'[<>:"/\\|?*\x00-\x1f]','_',pattern.format(**vals)).strip(' .-')
        if not name:raise ValueError('缺少文件名')
        return p.with_name(name+p.suffix)
    def rename(p):
        q=dest(p)
        if q!=p:
            if q.exists():raise ValueError('目标已存在')
            p.rename(q)
        return q
    if self.drafts and not self.discard():return
    if mb.askyesno('确认重命名',f'共 {len(self.sel)} 个文件，预览前 6 项\n\n'+'\n'.join(dest(p).name for p in self.sel[:6])):self.run('重命名',self.sel[:],rename)
 def online(self,quick=None):
    if not self.ready() or not self.hold():return
    def query_for(p):
        q=song(p)
        patch=self.drafts.get(p,({},None))[0]
        for k in ('title','artist','album'):
            if k.upper() in patch:q[k]=first(patch,k.upper())
        return q
    if len(self.sel)==1:
        try:initial=query_for(self.sel[0])
        except Exception as ex:return mb.showerror('无法读取选中的歌曲',str(ex),parent=self)
    win=tk.Toplevel(self);win.title('联网匹配  ·  核对候选后写入');win.transient(self);win.grab_set()
    win.geometry(f'{min(self.winfo_screenwidth()-60,int(1150*self.dpi))}x{min(self.winfo_screenheight()-100,int(665*self.dpi))}')
    f=t.Frame(win,padding=10);f.pack(fill='both',expand=True)
    line=bar(f);controls={};paths=self.sel[:]
    importbtn=pack(btn(line,'从文字中导入',lambda:textimport_ui.open_import(self,win,paths),True),side='right')
    names=dict(t='歌曲信息',l='歌词',c='封面')
    cfg=match_config.load(self.matchfile)
    defaults=cfg['quick' if quick else 'match']
    for k,default in defaults.items():
        available=['不匹配','全部']+[n for n in choices(k) if n in cfg['enabled']]
        if default not in available:default='不匹配'
        if quick in defaults and quick!=k:default='不匹配'
        pack(t.Label(line,text=names[k]))
        cb=combo(line,available,14);cb.set(default);controls[k]=cb
    def get_plan():return source_plan({k:w.get() for k,w in controls.items()},cfg['enabled'])
    def config():
        dialog=tk.Toplevel(win);dialog.title('插件设置 · 仅本次运行有效');dialog.transient(win);dialog.grab_set()
        frame=t.Frame(dialog,padding=14);frame.pack()
        fields=[];options={}
        for src in get_plan():
            name=sources[src];p=Path(__file__).parent/'plugins'/name/'manifest.json'
            if not p.exists():continue
            opts=[opt for opt in json.loads(p.read_text('utf-8-sig')).get('configFields',[]) if not opt['key'].endswith('notice')]
            if opts:options[src]=opts
        def store_fields():
            for n,k,e in fields:self.cfg.setdefault(n,{})[k]=e.get()
        def draw(e=None):
            store_fields();fields.clear()
            for child in form.winfo_children():child.destroy()
            name=sources[picker.get()]
            for opt in options[picker.get()]:
                key=opt['key'];row=bar(form);pack(t.Label(row,text=key,width=26))
                private=key in ('sp_dc','cookies','usertoken','media_user_token')
                ent=pack(t.Entry(row,width=35,show='*' if private else ''))
                ent.insert(0,self.cfg.get(name,{}).get(key,opt.get('defaultValue','')))
                fields.append((name,key,ent))
        if options:
            picker=combo(bar(frame),list(options),24)
            form=t.Frame(frame);form.pack()
            picker.bind('<<ComboboxSelected>>',draw);draw()
        t.Label(frame,text='插件配置仅在本次运行有效。' if options else '所选插件无配置项').pack()
        def done():
            store_fields();dialog.destroy();win.grab_set()
        btn(frame,'确定',done,True).pack(pady=6)
        dialog.protocol('WM_DELETE_WINDOW',done)
    settings=pack(btn(line,'插件设置',config))
    line=bar(f);pack(t.Label(line,text=f'{len(paths)} 个文件'))
    edit=[]
    for k,label in zip(('title','artist','album'),('标题','艺术家','专辑')):
        pack(t.Label(line,text=label));ent=pack(t.Entry(line,width=15),fill='x',expand=True);edit.append(ent)
        if len(paths)==1:ent.insert(0,initial[k])
    options=bar(f)
    pack(t.Label(options,text='匹配模式'))
    mode=combo(options,['标准','严格','宽松'],6)
    pack(t.Label(options,text='社团'))
    circle=pack(t.Entry(options,width=14))
    pack(t.Label(options,text='多选时空白沿用各曲信息。仅有专辑名可用主界面「专辑与封面」。'))
    status=t.Label(f,text='① 选择来源 → ② 开始搜索 → ③ 展开歌曲，双击勾选 → ④ 写入勾选结果。搜索会发送歌曲信息。');status.pack(fill='x',pady=5)
    bottom=bar(f);bottom.pack_configure(side='bottom')
    table=t.Treeview(f,columns='use score basis title artist album date duration'.split(),show='tree headings',selectmode='browse')
    for col,n,w in zip(('#0',*table['columns']),['文件名 / 来源','写入','评分','相近项','标题','艺术家','专辑','日期','时长'],[185,106,55,117,155,120,150,95,65]):
        table.heading(col,text=n,anchor='w');table.column(col,width=int(w*self.dpi),minwidth=58 if col!='#0' else 155)
    table.tag_configure('file',background='#293346' if self.dark else '#e7edf9',font=('Microsoft YaHei UI',9,'bold'))
    table.tag_configure('picked',foreground='#91d7c5' if self.dark else '#006953')
    sb=t.Scrollbar(f,command=table.yview);sb.pack(side='right',fill='y');table.configure(yscrollcommand=sb.set);table.pack(fill='both',expand=True)
    rows={};manual=set();msg=queue.Queue();cancel=threading.Event();state={'busy':False,'previews':0}
    groups={};parents={};items={};loaded=set();selected={};pending=set()
    def summary(p):
        total=len(items[p]);num=len(set(selected[p].values()))
        label=f'{total} 条候选' if total else ('搜索中…' if p in pending else '无候选')
        if p in pending and total:label+='  ·  搜索中'
        firstpick=selected[p].get('t') or next(iter(selected[p].values()),None)
        x=rows[firstpick][2] if firstpick else {}
        table.item(groups[p],values=(f'✓ {num}' if num else '','','',label,x.get('artist',''),x.get('album',''),'',''))
    def fill(p):
        if p in loaded:return
        loaded.add(p)
        group=groups[p]
        table.delete(*table.get_children(group))
        for i in items[p]:insert(i)
        if p not in pending:group_duplicates(p)
    def duration_ms(item):
        raw=item.get('duration')
        if raw is None or raw=='':return 0
        value=int(float(raw))
        if value<0:raise ValueError('无效时长')
        return value
    def eligible(q,x):
        local=duration_ms(q);remote=duration_ms(x)
        return (x['rating']>=90 and norm(q['title'])==norm(x.get('title'))
                and norm(q['artist']) and norm(q['artist'])==norm(x.get('artist'))
                and (not local or not remote or abs(local-remote)<6000))
    def badge(i):
        p,src,x,ks=rows[i]
        tags={'t':'信息','l':'词','c':'封面'}
        keys=[k for k in ks if selected[p].get(k)==i]
        return '✓ '+'·'.join(tags[k] for k in keys) if keys else ''
    def insert(i):
        p,src,x,ks=rows[i]
        d=duration_ms(x)//1000
        yes=i in selected[p].values()
        table.insert(groups[p],'end',iid=i,text=src,tags=('picked',) if yes else (),values=(badge(i),x['rating'],x.get('basis',''),x.get('title',''),x.get('artist',''),x.get('album',''),x.get('date',''),'%02d:%02d'%(d//60,d%60) if d else ''))
    def group_duplicates(p):
        if p not in loaded:return
        leaders={}
        for i in sorted(items[p],key=lambda i:-rows[i][2]['rating']):
            _,src,x,ks=rows[i]
            key=tuple(simple(x.get(k)) for k in ('title','artist','album'))+(round(duration_ms(x)/2000),)
            if not key[1] or not key[2]:
                table.move(i,groups[p],'end');continue
            if key not in leaders:
                leaders[key]=i
                table.move(i,groups[p],'end');table.item(i,text=src)
            else:
                leader=leaders[key]
                table.move(i,leader,'end')
                table.item(leader,text=rows[leader][1]+'  +'+str(len(table.get_children(leader))),open=True)
    def opening(e):
        p=parents.get(table.focus())
        if p is not None:fill(p)
    table.bind('<<TreeviewOpen>>',opening)
    def expand(flag):
        for p,g in groups.items():
            if flag:fill(p)
            table.item(g,open=flag)
        if not flag and table.focus() in rows:
            g=groups[rows[table.focus()][0]];table.focus(g);table.selection_set(g)
    def mark(i,only=None,auto=False):
        if i not in rows:return
        p,src,x,ks=rows[i]
        keys=[only] if only else ks
        picks=selected[p];changed={i}
        remove=all(picks.get(k)==i for k in keys)
        for k in keys:
            prev=picks.get(k)
            if auto:
                if (p,k) in manual:continue
                if prev:
                    old=rows[prev]
                    if (x['rating'],-rank[src]) <= (old[2]['rating'],-rank[old[1]]):continue
            else:manual.add((p,k))
            if prev:changed.add(prev)
            if remove:picks.pop(k,None)
            else:picks[k]=i
        if p in loaded:
            for item in changed:
                table.set(item,'use',badge(item))
                table.item(item,tags=('picked',) if item in picks.values() else ())
        summary(p)
    rank={}
    menu=tk.Menu(win,tearoff=0,bg=self.ly.cget('bg'),fg=self.ly.cget('fg'))
    def choose_field(e):
        i=table.identify_row(e.y)
        if i not in rows:return
        table.selection_set(i);table.focus(i);menu.delete(0,'end')
        p,src,x,ks=rows[i]
        for k in ks:
            verb='取消' if selected[p].get(k)==i else '选用'
            menu.add_command(label=verb+names[k],command=lambda k=k:mark(i,k))
        menu.tk_popup(e.x_root,e.y_root)
    table.bind('<Button-3>',choose_field)
    def toggle(e=None):
        i=table.identify_row(e.y) if e and e.num==1 else next(iter(table.selection()),'')
        if i in rows:
            if e and e.num==1 and 'indicator' in table.identify_element(e.x,e.y):return
            mark(i)
        elif i in parents:
            if not e or e.num!=1 or 'indicator' not in table.identify_element(e.x,e.y):
                fill(parents[i]);table.item(i,open=not table.item(i,'open'))
        else:status.config(text='请先展开歌曲并选择候选')
        return 'break'
    table.bind('<Double-1>',toggle);table.bind('<space>',toggle)

    def show():
        if not table.selection() or table.selection()[0] not in rows:return status.config(text='请先展开歌曲并选中一条候选，再点预览')
        p,src,x,ks=rows[table.selection()[0]]
        state['previews']+=1;wake()
        preview=tk.Toplevel(win);preview.transient(win);preview.title(src+'  ·  '+p.name);preview.grab_set()
        preview.protocol('WM_DELETE_WINDOW',lambda:(preview.destroy(),win.grab_set()))
        pic=t.Label(preview);pic.pack(side='left')
        text=tk.Text(preview,width=52,height=23,padx=12,pady=10,bg=self.ly.cget('bg'),fg=self.ly.cget('fg'));text.pack(fill='both',expand=True)
        text.insert('end','    '.join(str(x.get(k,'') or '') for k in ['title','artist','album','date'])+'\n\n正在加载…')
        def worker():
            data=None;s=''
            portable.current.cancel=cancel
            if 'c' in ks and x.get('picUrl'):
                try:data=imagebytes(x['picUrl'])
                except Exception as e:s+=str(e)+'\n'
            if 'l' in ks:
                try:s+=getly(src,x,self.cfg) or '无歌词'
                except Exception as e:s+=str(e)
            msg.put(('preview',preview,pic,text,s,data))
        threading.Thread(target=worker,daemon=True).start()
    failed={}
    edit.append(circle)
    def start(retry=False):
        if state['busy']:return
        if retry and not failed:return
        if retry and (state['mode']!=mode.get() or state['criteria']!=([w.get() for w in controls.values()],[w.get().strip() for w in edit])):
            return mb.showinfo('搜索条件已变更','请点「开始搜索」重新查询，或恢复上次的关键词和来源再重试。',parent=win)
        if len(paths)==1 and not any(w.get().strip() for w in edit):
            status.config(text='请填写歌名、艺术家、专辑或社团');return
        state['mode']=mode.get()
        use=get_plan()
        if not use:return mb.showinfo('提示','请至少选择一项匹配内容',parent=win)
        rank.clear();rank.update({name:i for i,name in enumerate(use)})
        stop.config(state='normal');mode.config(state='disabled')
        for w in edit:w.config(state='disabled')
        settings.config(state='disabled');importbtn.config(state='disabled')
        query=[e.get().strip() for e in edit]
        state['criteria']=([w.get() for w in controls.values()],query)
        again.config(state='disabled')
        tasks=dict(failed) if retry else dict.fromkeys(paths,use)
        failed.clear()
        notices.clear()
        if not retry:records.clear()
        else:records.append('—— 重试失败的来源 ——')
        state['busy']=True;cancel.clear()
        if retry:
            pending.update(tasks)
            for p in tasks:summary(p)
        else:
            manual.clear();rows.clear();table.delete(*table.get_children())
            groups.clear();parents.clear();items.clear();selected.clear();loaded.clear();pending.clear()
            duplicates=collections.Counter(p.name for p in paths)
            for idx,p in enumerate(paths):
                label=p.name if duplicates[p.name]==1 else p.name+'  ·  '+str(p.parent)
                g=table.insert('','end',iid='f'+str(idx),text=label,tags=('file',),open=len(paths)==1)
                groups[p]=g;parents[g]=p;items[p]=[];selected[p]={};pending.add(p)
                if len(paths)==1:loaded.add(p)
                summary(p)
        wake()
        status.config(text='正在搜索…');go.config(state='disabled');save.config(state='disabled')
        self.tour.searching()
        for cb in controls.values():cb.config(state='disabled')
        def worker():
            errors=[]
            last_mb=0
            def query_one(src,q):
                nonlocal last_mb
                portable.current.cancel=cancel
                if cancel.is_set():return []
                if src=='MusicBrainz':
                    if cancel.wait(max(0,1.05-time.monotonic()+last_mb)):return []
                    last_mb=time.monotonic()
                return search(src,q,self.cfg)
            pool=ThreadPoolExecutor(max_workers=min(3,len(use)))
            try:
                for j,(p,sources_left) in enumerate(tasks.items(),1):
                    if cancel.is_set():break
                    try:q=query_for(p)
                    except Exception as ex:
                        failed[p]=sources_left.copy();errors.append(p.name+'  '+str(ex)[:100]);msg.put(('finished',p));continue
                    for key,value in zip(('title','artist','album'),query):
                        if value or len(paths)==1:q[key]=value
                    if query[3]:q['circle']=query[3]
                    if not q['title'] and not q['artist'] and query[3]:q['artist']=query[3]
                    msg.put(('status',f'{j}/{len(tasks)}  ·  正在查询 {len(sources_left)} 个来源  ·  {p.name}'))
                    jobs={pool.submit(query_one,src,q):src for src in sources_left}
                    for n,job in enumerate(as_completed(jobs),1):
                        if cancel.is_set():return
                        src=jobs[job]
                        msg.put(('status',f'{j}/{len(tasks)}  ·  {src}  {n}/{len(sources_left)}  ·  {p.name}'))
                        try:
                            raw=job.result()
                            filtered=discover.filter_hits(q,raw,state['mode'])
                            hits=Results(filtered,list(getattr(raw,'notes',[])))
                            if raw and not hits:hits.notes.append('相似度不足，可尝试宽松模式')
                            detail='  /  '.join(getattr(hits,'notes',[]))
                            msg.put(('record',f'{p.name}   ·   {src}   ·   {len(hits)} 条候选\n{detail}'))
                            if not hits:
                                if '部分请求异常' in detail:failed.setdefault(p,{})[src]=use[src]
                                errors.append(p.name+' · '+src+'  '+(hits.notes[-1] if getattr(hits,'notes',[]) else '未返回候选'))
                                continue
                            msg.put(('hits',p,src,use[src],q,hits))
                        except Exception as e:
                            if cancel.is_set():break
                            failed.setdefault(p,{})[src]=use[src]
                            reason=str(e)
                            if '授权' in reason or getattr(e,'code',None) in (401,403):kind='授权或访问受限'
                            elif isinstance(e,(OSError,subprocess.TimeoutExpired)):kind='网络或连接异常'
                            else:kind='查询失败'
                            note=kind+' · '+p.name+' · '+src+'  '+str(e)[:100]
                            errors.append(note);msg.put(('record',note))
                    msg.put(('finished',p))
            except Exception as e:errors.append(str(e))
            finally:
                pool.shutdown(wait=True,cancel_futures=True)
                msg.put(('done',errors))
        threading.Thread(target=worker,daemon=True).start()
    notices=[];records=[]
    def history():
        detail=tk.Toplevel(win);detail.title('查询记录 · 仅保留在当前窗口');detail.transient(win);detail.grab_set()
        detail.protocol('WM_DELETE_WINDOW',lambda:(detail.destroy(),win.grab_set()))
        box=tk.Text(detail,width=88,height=24,wrap='word',padx=12,pady=10,bg=self.ly.cget('bg'),fg=self.ly.cget('fg'))
        scroll=t.Scrollbar(detail,command=box.yview);scroll.pack(side='right',fill='y')
        box.config(yscrollcommand=scroll.set);box.pack(fill='both',expand=True)
        box.insert('end','\n\n'.join(records) or '尚无结果，查询完成后可查看每个来源的返回情况。')
        box.config(state='disabled')
    def wake():
        if not state.get('timer'):state['timer']=win.after(35,poll)
    def poll():
        state['timer']=None
        if not win.winfo_exists():return
        try:
            deadline=time.perf_counter()+0.007
            while not msg.empty() and time.perf_counter()<deadline:
                op,*a=msg.get()
                try:handle(op,a)
                except Exception as ex:
                    if not win.winfo_exists():return
                    notices.append(f'{op}  {type(ex).__name__}')
                    status.config(text='部分结果无法显示，已跳过该项')
                finally:
                    if op=='done' and win.winfo_exists():
                        settings.config(state='normal');importbtn.config(state='normal');state['busy']=False;go.config(state='normal');save.config(state='normal')
                        again.config(state='normal' if failed else 'disabled')
                        stop.config(state='disabled')
                        for cb in controls.values():cb.config(state='readonly')
                        mode.config(state='readonly')
                        for w in edit:w.config(state='normal')
                        self.tour.results(any(items.values()))
        finally:
            if win.winfo_exists() and (state['busy'] or state['previews'] or not msg.empty()):wake()
    def handle(op,a):
        if op=='record':records.append(a[0])
        elif op=='status':status.config(text=a[0])
        elif op=='finished':
            pending.discard(a[0]);group_duplicates(a[0]);summary(a[0])
        elif op=='preview':
            state['previews']-=1
            preview,pic,text,s,data=a
            if preview.winfo_exists():
                text.delete('2.0','end');text.insert('end','\n'+s)
                if data:
                    im=Image.open(io.BytesIO(data));im.thumbnail((330,330));pic.photo=ImageTk.PhotoImage(im);pic.config(image=pic.photo)
        elif op=='hits':
            p,src,ks,q,hits=a
            for j,x in enumerate(hits):
                try:
                    x=dict(x)
                    x['duration']=duration_ms(x)
                    x['rating']=int(x['rating'])
                    auto=j==0 and eligible(q,x)
                except (TypeError,ValueError,OverflowError,KeyError):
                    notices.append(f'{p.name} · {src} 第 {j+1} 条候选数据异常，已跳过')
                    continue
                i='c'+str(len(rows))
                rows[i]=(p,src,x,ks)
                items[p].append(i)
                if p in loaded:insert(i)
                elif len(items[p])==1:table.insert(groups[p],'end',text='载入候选…')
                if auto:mark(i,auto=True)
            summary(p)
        elif op=='done':
            for p in list(pending):
                pending.discard(p);summary(p)
                if not items[p] and cancel.is_set():table.set(groups[p],'title','已停止')
            a[0].extend(notices)
            found=sum(bool(v) for v in items.values())
            picked=sum(bool(v) for v in selected.values())
            result='已停止搜索' if cancel.is_set() else '搜索完成'
            status.config(text=f'{result}  ·  {found}/{len(paths)} 首有候选  ·  {picked} 首已勾选  ·  '+('展开歌曲，双击候选调整选择' if found else '请调整关键词或来源')+('  ·  详情见查询记录' if a[0] else ''))
            logged=set(records)
            records.extend(n for n in a[0] if n not in logged)
            if not found and not cancel.is_set() and a[0]:
                status.config(text='未取得候选  ·  '+str(a[0][0])[:57]+'  ·  详见查询记录')
    def commit():
        plans={}
        for p,picks in selected.items():
            for k,i in picks.items():
                _,src,x,_=rows[i]
                plans.setdefault(p,{})[k]=(src,x)
        if not plans:return mb.showinfo('提示','请双击候选行勾选结果',parent=win)
        def prepare():
            changes={};errors=[]
            for p,plan in plans.items():
                try:
                    fields,pic,warn=preparematch(plan,self.cfg)
                    changes[p]=(fields,pic)
                    if warn:errors.append(p.name+' '+warn)
                except Exception as ex:errors.append(p.name+' '+str(ex))
            return changes,errors
        changes,errors=drafts.background(win,'获取标签、歌词和封面',prepare)
        if errors:mb.showwarning('部分内容无法取得','\n'.join(errors[:12]),parent=win)
        if changes and self.apply_plans(changes,win):win.destroy()
    def close():cancel.set();win.destroy()
    win.protocol('WM_DELETE_WINDOW',close)
    go=pack(btn(line,'开始搜索',start,True))
    again=pack(btn(line,'重试失败来源',lambda:start(True)));again.config(state='disabled')
    log_button=pack(btn(bottom,'查询记录',lambda:(history(),self.tour.finish_step(log_button))))
    expand_button=pack(btn(bottom,'全部展开',lambda:(expand(True),self.tour.finish_step(expand_button))));pack(btn(bottom,'全部收起',lambda:expand(False)))
    pack(btn(bottom,'选用 / 取消',toggle));pack(btn(bottom,'预览',show))
    def halt():
        cancel.set();stop.config(state='disabled');status.config(text='正在停止搜索，请稍候…')
    stop=pack(btn(bottom,'停止搜索',halt));stop.config(state='disabled')
    close_button=pack(btn(bottom,'关闭',close),'right');save=pack(btn(bottom,'写入勾选结果',commit,True),'right')
    save.config(state='disabled')
    self.tour.attach(win,f,go,expand_button,log_button,close_button)
    if quick:start()

if __name__=='__main__':
 app=App()
 if sys.argv[1:]==['--portable-test']:
    app.withdraw()
    try:
        os.environ['PATH']=''
        for p in (portable.ROOT/'plugins').glob('*/manifest.json'):
            if invoke(p.parent.name,'check',dict(title='Test'),{})!=[]:raise RuntimeError()
        if len(list((portable.ROOT/'plugins').glob('*/manifest.json')))!=17:raise RuntimeError()
        app.about();app.update()
        for file in ['plugins/LICENSE','plugins/README.md','THIRD_PARTY_NOTICES.md','BUILD.md','licenses/GPL-3.0.txt','licenses/Node-LICENSE.txt']:
            if not (portable.ROOT/file).is_file():raise FileNotFoundError(file)
        hits=invoke('lrclib','searchSongs',dict(title='Yellow',artist='Coldplay'),{})
        if not hits:raise RuntimeError('LRCLIB')
    except Exception:
        sys.exit(7)
    app.destroy();sys.exit(0)
 elif sys.argv[1:]==['--smoke-test']:
    app.withdraw()
    app.initialized=False;app.colors()
    assert invoke('qq','check',dict(title='Test'),{})==[]
    assert taglib.taglib_version()
    app.after(150,app.destroy)
 elif len(sys.argv)>1:app.scan(sys.argv[1:])
 elif not app.pref.with_name('guide-152.txt').exists():app.after_idle(app.guide)
 try:app.mainloop()
 finally:portable.STOP.set()



