"""maliang controls integrated with the existing Tk layout and keyboard actions."""
import tkinter as tk
from tkinter import ttk, font
import maliang as ml


def canvas(parent, **kw):
    if not hasattr(parent, 'canvases'):
        parent.canvases = []
    return ml.Canvas(parent, auto_update=False, highlightthickness=0, **kw)


class Button(ttk.Button):
    def __init__(self, parent, **kw):
        super().__init__(parent, **kw)
        self.surface = canvas(self, width=100, height=32)
        self.surface.place(x=0, y=0, relwidth=1, relheight=1)
        self.control = ml.Button(self.surface, (1, 1), (98, 30),
                                 text=kw.get('text', ''), family='Microsoft YaHei UI',
                                 fontsize=13, command=self.invoke,
                                 gradient_animation=False, auto_update=False)
        self.surface.bind('<Configure>', self.resize, add='+')
        self.surface.bind('<Enter>', lambda e:self.event_generate('<Enter>'), add='+')
        self.surface.bind('<Leave>', lambda e:self.event_generate('<Leave>'), add='+')
        self.surface.bind('<ButtonPress-1>', lambda e:(self.focus_set(),self.event_generate('<ButtonPress-1>')), add='+')
        self.bind('<FocusIn>', lambda e:self.paint(), add='+')
        self.bind('<FocusOut>', lambda e:self.paint(), add='+')
        self.paint()

    def resize(self, event):
        self.control.resize((max(12,event.width-2), max(12,event.height-2)))

    def configure(self, cnf=None, **kw):
        result = super().configure(cnf, **kw)
        if hasattr(self,'control'):
            if 'text' in kw:
                self.control.set(kw['text'])
            self.paint()
        return result

    config = configure

    def paint(self):
        style = ttk.Style(self)
        name = self.cget('style') or 'TButton'
        bg = style.lookup(name, 'background') or '#f4f5fa'
        fg = style.lookup(name, 'foreground') or '#182035'
        line = style.lookup('.', 'bordercolor') or '#9aa7c0'
        self.surface.configure(bg=style.lookup('.', 'background') or bg)
        self.control.style.set(bg=(bg,bg,bg),fg=(fg,fg,fg),ol=(line,'#8294ff','#5269dd'))
        if not self.control.state:
            self.control.update('normal',gradient_animation=False)
        disabled=str(self.cget('state'))=='disabled'
        if disabled != bool(self.control.state_before_disabled):
            self.control.disable(disabled)
        self.control.update(gradient_animation=False)


def top_dropdown(c):
    def reset():
        try:
            popup=c.tk.call('ttk::combobox::PopdownWindow',str(c))
            box=str(popup)+'.f.l'
            c.tk.call(box,'yview','moveto',0)
        except tk.TclError:
            pass
    c.configure(postcommand=lambda:c.after_idle(reset))
    return c


def repaint(root):
    for child in root.winfo_children():
        if isinstance(child,Button):
            child.paint()
        else:
            repaint(child)
