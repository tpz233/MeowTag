"""The persistent source settings window, rendered with maliang."""
import copy
import tkinter as tk
from tkinter import ttk, messagebox
import maliang as ml
import match_config
from sources import sources, choices
from modern_ui import canvas, top_dropdown


def open_settings(app):
    if getattr(app,'settings_window',None) is not None and app.settings_window.winfo_exists():
        app.settings_window.lift()
        return
    cfg=match_config.load(app.matchfile)
    win=tk.Toplevel(app)
    app.settings_window=win
    win.title('匹配设置 · MeowTag')
    win.transient(app)
    win.grab_set()
    win.resizable(False,False)
    s=app.dpi
    win.geometry(f'{round(720*s)}x{round(655*s)}')
    cv=canvas(win,width=round(720*s),height=round(655*s))
    cv.pack(fill='both',expand=True)
    dark=app.dark
    bg,fg,dim=('#181e2b','#edf1fa','#a6b3ca') if dark else ('#f3f5fc','#1b2943','#586988')
    cv.configure(bg=bg)
    def text(x,y,value,size=13,bold=False):
        cv.create_text(round(x*s),round(y*s),text=value,anchor='nw',fill=fg,
                       font=('Microsoft YaHei UI',round(size*s),'bold' if bold else 'normal'))
    text(25,18,'匹配设置',20,True)
    text(25,57,'设置会保存到本机，同时作用于「一键匹配」和「匹配」。',10)
    text(25,100,'默认来源',13,True)
    text(168,102,'歌曲信息',11)
    text(342,102,'歌词',11)
    text(516,102,'封面',11)
    selections={}
    def options(k):return ['不匹配','全部']+[n for n in choices(k) if n in cfg['enabled']]
    for row,(group,title) in enumerate((('quick','一键匹配'),('match','匹配'))):
        text(25,145+row*47,title,11)
        for col,k in enumerate(match_config.CATEGORIES):
            cb=top_dropdown(ttk.Combobox(cv,state='readonly',values=options(k)))
            value=cfg[group][k]
            cb.set(value if value in options(k) else '不匹配')
            cv.create_window(round((168+col*174)*s),round((141+row*47)*s),window=cb,
                             width=round(155*s),height=round(31*s),anchor='nw')
            selections[group,k]=cb
    text(25,243,'启用搜索来源',13,True)
    text(25,275,'取消勾选后，该来源不会参与搜索，也不会出现在来源下拉列表。',10)
    checks={}
    def changed(name,on):
        cfg['enabled']=[n for n in sources if (on if n==name else checks[n].get())]
        for (group,k),cb in selections.items():
            old=cb.get();values=options(k);cb.configure(values=values)
            if old not in values:cb.set('不匹配')
    for i,name in enumerate(sources):
        x,y=25+(i%3)*229,314+(i//3)*33
        check=ml.CheckBox(cv,(round(x*s),round(y*s)),length=round(23*s),
                           default=name in cfg['enabled'],command=lambda on,n=name:changed(n,on),
                           gradient_animation=False,auto_update=False)
        check.style.set(fg='#5269dd',bg=(bg,bg,bg),ol='#8294b0')
        checks[name]=check
        text(x+33,y+2,name,10)
    def close():
        if win.winfo_exists():
            win.after_idle(lambda:(win.destroy(), setattr(app,'settings_window',None)))
    def save():
        for group,k in selections:cfg[group][k]=selections[group,k].get()
        try:match_config.save(app.matchfile,cfg)
        except OSError as ex:
            messagebox.showerror('设置保存失败',str(ex),parent=win);return
        close()
    def button(x,label,cmd):
        b=ttk.Button(win,text=label,command=cmd)
        cv.create_window(round(x*s),round(590*s),window=b,
                         width=round(105*s),height=round(37*s),anchor='nw')
        return b
    button(465,'取消',close);button(585,'保存设置',save)
    win.protocol('WM_DELETE_WINDOW',close)
    win.bind('<Escape>',lambda e:close())
    win.bind('<Control-s>',lambda e:save())
    win.controls=selections
    win.source_checks=checks
    win.save_settings=save
    return win
