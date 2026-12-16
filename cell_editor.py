"""Transient in-place tag editor shared by the library and import preview."""
from tkinter import ttk

class CellEditor:
    def __init__(self, table, report):
        self.table = table
        self.report = report
        self.box = None
        # Ttk buttons need not take keyboard focus on Windows.
        self.top = table.winfo_toplevel()
        self.click = self.top.bind('<ButtonPress-1>', self.outside, add='+')
        table.bind('<Destroy>', self.destroy, add='+')
        table.bind('<Configure>', self.position, add='+')
        for axis in ('xscrollcommand', 'yscrollcommand'):
            old = table.cget(axis)
            def scrolled(first, last, old=old):
                if old:
                    table.tk.call(*table.tk.splitlist(old), first, last)
                self.position()
            table.configure(**{axis:scrolled})

    def destroy(self, event):
        self.box = None
        self.top.unbind('<ButtonPress-1>', self.click)

    def outside(self, event):
        if self.box is not None and event.widget is not self.box:
            self.finish()

    def position(self, event=None):
        if self.box is None:
            return
        rect = self.table.bbox(self.row, self.col) if self.table.exists(self.row) else ()
        if not rect:
            self.finish()
            return
        x,y,w,h = rect
        left = max(0,x)
        right = min(self.table.winfo_width(),x+w)
        if right-left < 20:
            self.finish()
            return
        self.box.place(x=left,y=y,width=right-left,height=h)

    def start(self, row, col, key, value, apply):
        self.finish()
        self.row,self.col,self.key,self.apply = row,col,key,apply
        self.initial = value
        box = self.box = ttk.Entry(self.table,exportselection=False)
        box.insert(0,value)
        box.selection_range(0,'end')
        box.icursor('end')
        box.bind('<Return>',self.accept)
        box.bind('<KP_Enter>',self.accept)
        box.bind('<Escape>',self.cancel)
        box.bind('<FocusOut>',lambda e:self.finish() if self.box is box else None)
        self.position()
        if self.box is box:
            box.focus_set()
        return 'break'

    def accept(self, event):
        if self.finish(keep_invalid=True):
            self.table.focus_set()
        return 'break'

    def cancel(self, event):
        self.finish(cancel=True)
        self.table.focus_set()
        return 'break'

    def finish(self, cancel=False, keep_invalid=False):
        box = self.box
        if box is None:
            return True
        value = box.get().strip()
        changed = not cancel and value != self.initial
        invalid = changed and value and self.key in ('TRACKNUMBER','DISCNUMBER') and (
            not value.isdecimal() or len(value)>9)
        if invalid and keep_invalid:
            self.report('音轨号和碟号请填写纯数字，例如 9 或 1。按 Esc 取消。')
            box.selection_range(0,'end')
            box.bell()
            return False
        self.box = None
        box.destroy()
        if invalid:
            self.report('编号无效，已保留原值。音轨号和碟号请填写纯数字。')
            return False
        if changed:
            if value and self.key in ('TRACKNUMBER','DISCNUMBER'):
                value = str(int(value))
            self.apply(value)
        return True
