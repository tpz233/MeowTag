import tkinter as tk
from tkinter import ttk, messagebox
from cell_editor import CellEditor
from tracktext import parse, align, FIELDS
from core import write

def open_import(app,parent,paths):
    win=tk.Toplevel(parent)
    win.title('从文字中导入  ·  MeowTag')
    win.transient(parent)
    win.grab_set()
    win.geometry(f'{min(win.winfo_screenwidth()-60,int(1110*app.dpi))}x{min(win.winfo_screenheight()-110,int(610*app.dpi))}')
    def cancel():
        win.destroy()
        parent.grab_set()
    win.protocol('WM_DELETE_WINDOW',cancel)
    def button(frame,label,action,primary=False,side='left'):
        b=ttk.Button(frame,text=label,command=action,style='Go.TButton' if primary else 'TButton')
        b.pack(side=side,padx=3)
        return b
    entry=ttk.Frame(win,padding=14)
    entry.pack(fill='both',expand=True)
    ttk.Label(entry,text=f'已选 {len(paths)} 个文件    /    粘贴专辑介绍或曲目表，在本机识别，无需联网。').pack(anchor='w')
    ttk.Label(entry,text='支持分行编号、艺术家 - 标题、表格和多行署名。自动忽略末尾时长，请在下一步核对。').pack(anchor='w',pady=6)
    actions=ttk.Frame(entry)
    actions.pack(side='bottom',fill='x',pady=(10,0))
    button(actions,'识别并预览',lambda:preview(),True,'right')
    button(actions,'取消',cancel,side='right')
    button(actions,'粘贴',lambda:text.event_generate('<<Paste>>'))
    button(actions,'清空',lambda:text.delete('1.0','end'))
    text=tk.Text(entry,wrap='word',undo=True,width=1,height=1,padx=10,pady=10,relief='flat',
                 **{k:app.ly.cget(k) for k in ('bg','fg','insertbackground','selectbackground','selectforeground')})
    y=ttk.Scrollbar(entry,command=text.yview)
    y.pack(side='right',fill='y')
    text.configure(yscrollcommand=y.set)
    text.pack(fill='both',expand=True)
    text.focus_set()

    def preview():
        rows=parse(text.get('1.0','end-1c'))
        if not rows:
            messagebox.showinfo('没有识别到曲目','请检查曲目前的编号，例如 01  Baptism  NONAKA+CHIN。',parent=win)
            return
        slots=align(paths,app.db,rows)
        enabled=[bool(data) for data,_ in slots]
        entry.pack_forget()
        page=ttk.Frame(win,padding=12)
        page.pack(fill='both',expand=True)
        status=ttk.Label(page)
        status.pack(anchor='w')
        ttk.Label(page,text='单击首列切换写入，双击原地编辑，Enter 接受，Esc 取消。空白保留原值。上下移只移动曲目，文件顺序固定。').pack(anchor='w',pady=6)
        bottom=ttk.Frame(page)
        bottom.pack(side='bottom',fill='x',pady=(10,0))
        table=ttk.Treeview(page,columns=['use','file','match',*FIELDS],show='headings',selectmode='browse')
        for k,label in dict(use='写入',file='文件名',match='匹配依据',**FIELDS).items():
            table.heading(k,text=label,anchor='w')
            width={'use':52,'file':205,'match':88,'TRACKNUMBER':65,'DISCNUMBER':55,'TITLE':195,'ARTIST':155,'ALBUM':145}.get(k,120)
            table.column(k,width=int(width*app.dpi),stretch=False)
        for axis,side in [('x','bottom'),('y','right')]:
            scroll=ttk.Scrollbar(page,orient='horizontal' if axis=='x' else 'vertical',command=getattr(table,axis+'view'))
            scroll.pack(side=side,fill=axis)
            table.configure(**{axis+'scrollcommand':scroll.set})
        table.pack(fill='both',expand=True)
        table.tag_configure('muted',foreground='#929db4' if app.dark else '#66728b')
        def draw(i):
            data,reason=slots[i]
            active=i<len(paths) and enabled[i] and bool(data)
            vals=['✓' if active else '—',paths[i].name if i<len(paths) else '无对应文件',reason,*[data.get(k,'') for k in FIELDS]]
            if not table.exists(str(i)):table.insert('','end',iid=str(i))
            table.item(str(i),values=vals,tags=() if active else ('muted',))
        def update():
            count=sum(enabled[i] and bool(slots[i][0]) for i in range(len(paths)))
            status.config(text=f'识别 {len(rows)} 首    /    已选 {len(paths)} 个文件    /    将写入 {count} 个    ·    请核对编号、文件名和按列表顺序匹配的行')
            save.config(state='normal' if count else 'disabled')
        def select(i):
            table.selection_set(str(i))
            table.focus(str(i))
            table.see(str(i))
        cells=CellEditor(table,lambda msg:status.config(text=msg))
        def click(e):
            cells.finish()
            row=table.identify_row(e.y)
            if row and table.identify_column(e.x)=='#1' and int(row)<len(paths):
                i=int(row)
                enabled[i]=not enabled[i]
                select(i);draw(i);update()
                return 'break'
        def edit(e):
            row=table.identify_row(e.y)
            col=table.identify_column(e.x)
            if not row or not col or int(col[1:])<4:return
            k=list(FIELDS)[int(col[1:])-4]
            i=int(row);data=slots[i][0]
            def apply(v):
                if v:
                    if not data:enabled[i]=True
                    data[k]=v
                else:data.pop(k,None)
                slots[i]=(data,'手动调整')
                draw(i);update()
            select(i)
            return cells.start(row,col,k,data.get(k,''),apply)
        def move(step):
            if not cells.finish(keep_invalid=True):return
            if not table.selection():return
            i=int(table.selection()[0]);j=i+step
            if 0<=j<len(slots):
                slots[i],slots[j]=(slots[j][0],'手动调整'),(slots[i][0],'手动调整')
                enabled[i],enabled[j]=enabled[j],enabled[i]
                draw(i);draw(j);select(j);update()
        def swap(all_rows=False):
            if not cells.finish(keep_invalid=True):return
            for i in range(len(slots)) if all_rows else map(int,table.selection()):
                data=slots[i][0]
                title,artist=data.pop('TITLE',''),data.pop('ARTIST','')
                if title:data['ARTIST']=title
                if artist:data['TITLE']=artist
                draw(i)
        def back():
            page.destroy()
            entry.pack(fill='both',expand=True)
            text.focus_set()
        def confirm():
            if not cells.finish(keep_invalid=True):return
            plans={p:{k:[v] for k,v in slots[i][0].items() if v} for i,p in enumerate(paths) if enabled[i] and slots[i][0]}
            if not plans or not messagebox.askyesno('确认写入',f'将覆盖 {len(plans)} 个文件中的非空预览字段。空白字段和未勾选文件保持原样。继续吗？',parent=win):return
            if not app.discard():return
            def apply(p):
                write(p,plans[p])
                return p
            win.destroy();parent.destroy()
            app.run('文字导入',list(plans),apply)
        save=button(bottom,'确认写入',confirm,True,'right')
        button(bottom,'取消',cancel,side='right')
        button(bottom,'返回文字',back)
        button(bottom,'↑ 上移',lambda:move(-1))
        button(bottom,'↓ 下移',lambda:move(1))
        button(bottom,'互换标题与艺术家',swap)
        button(bottom,'全部互换',lambda:swap(True))
        table.bind('<Button-1>',click)
        table.bind('<Double-1>',edit)
        for i in range(len(slots)):draw(i)
        select(0);update()
