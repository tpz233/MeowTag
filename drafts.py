"""Per-file patches. A missing picture keeps existing artwork; b'' removes it."""
import tkinter as tk
from tkinter import ttk, messagebox as mb
import queue, threading
from core import taglib, info, write, numbers, normalized

def background(parent,label,work):
    win=tk.Toplevel(parent);win.transient(parent);win.title(label)
    win.protocol('WM_DELETE_WINDOW',lambda:None)
    ttk.Label(win,text=label+'…',padding=24).pack()
    bar=ttk.Progressbar(win,mode='indeterminate',length=300);bar.pack(padx=16,pady=10);bar.start()
    old=parent.grab_current();win.grab_set()
    result=queue.Queue()
    def run():
        try:result.put((True,work()))
        except Exception as ex:result.put((False,ex))
    def poll():
        if result.empty():win.after(40,poll)
        else:win.destroy()
    threading.Thread(target=run,daemon=True).start()
    win.after(40,poll);win.wait_window()
    if old and old.winfo_exists():old.grab_set()
    ok,value=result.get()
    if not ok:raise value
    return value

class Drafts:
    def init_drafts(self):
        self.drafts={};self.past=[];self.future=[]
        self.bind('<Control-Shift-S>',lambda e:self.save(True))
        self.bind('<Control-z>',lambda e:self.history(False))
        self.bind('<Control-y>',lambda e:self.history(True))
        for w in [*self.entry.values(),self.ly,self.extra]:
            w.bind('<Control-z>',lambda e:self.history(False))
            w.bind('<Control-y>',lambda e:self.history(True))
            w.bind('<FocusOut>',self.checkpoint,add='+')
            w.bind('<KeyRelease>',self.dirty_hint,add='+')
            for name in ('<<Paste>>','<<Cut>>'):
                w.bind(name,lambda e:self.after_idle(self.dirty_hint),add='+')
    def dirty_hint(self,e=None):
        if not self.sel or self.busy:return
        dirty=self.snapshot()!=self.original or self.pic is not None
        self.desc.config(text=('● 未保存  ·  ' if dirty or any(p in self.drafts for p in self.sel) else '')+
            (self.sel[0].name if len(self.sel)==1 else f'已选 {len(self.sel)} 首'))
        if len(self.sel)==1 and self.tree.selection():
            i=self.tree.selection()[0]
            if int(i)<len(self.visible) and self.visible[int(i)]==self.sel[0]:self.tree.set(i,self.tree['columns'][0],('● ' if dirty or self.sel[0] in self.drafts else '')+self.sel[0].name)
    def checkpoint(self,e=None):
        if not self.busy and self.sel and self.original:
            try:self.capture()
            except ValueError:pass
    def capture(self):
        if not self.sel or not self.original:return
        fields,pic=self.delta()
        if not fields and pic is None:return
        for key in numbers:
            if any(not x.isdecimal() for x in normalized(fields).get(key,[])):raise ValueError('音轨号和碟号只接受数字')
        self.push({p:(fields,pic) for p in self.sel})
        self.original=self.snapshot();self.pic=None
        self.custom={k:v for k,v in {**self.custom,**fields}.items() if k not in self.entry and k!='LYRICS' and v}
    def push(self,plans):
        after={};before={}
        for p,(fields,pic) in plans.items():
            tags,art=self.drafts.get(p,({},None))
            patch=({**tags,**fields},art if pic is None else pic)
            if patch!=(tags,art):
                after[p]=patch;before[p]=self.drafts.get(p)
        if not after:return
        self.past.append((before,after));del self.past[:-50];self.future.clear()
        self.drafts.update(after);self.repaint(after)
    def repaint(self,paths):
        for i,p in enumerate(self.visible):
            if p in paths and self.tree.exists(str(i)):self.tree.item(str(i),values=self.values(p))
        self.allbtn.config(text=f'保存全部 ({len(self.drafts)})')
        self.dirty_hint()
    def hold(self):
        if self.busy or not self.cells.finish(keep_invalid=True):return False
        try:self.capture()
        except Exception as ex:
            mb.showerror('检查当前编辑',str(ex),parent=self);return False
        return True
    def history(self,redo):
        if not self.hold():return 'break'
        stack,target=(self.future,self.past) if redo else (self.past,self.future)
        if stack:
            pair=stack.pop();target.append(pair)
            changes=pair[int(redo)]
            for p,v in changes.items():
                if v is None:self.drafts.pop(p,None)
                else:self.drafts[p]=v
            self.reload();self.repaint(changes)
            self.stat.config(text=('已重做' if redo else '已撤销')+f'  ·  {len(changes)} 首')
        else:self.stat.config(text='没有更多可恢复的编辑')
        return 'break'
    def purge(self):
        if not self.ready() or not self.hold():return
        if not mb.askyesno('清空标签',f'清空所选 {len(self.sel)} 首的全部文字标签（含歌词和自定义字段）？\n保留图片和音频。保存前可撤销。',default='no',parent=self):return
        plans={}
        for p in self.sel:
            with taglib.File(str(p)) as f:plans[p]=({k:[] for k in set(f.tags)|set(self.drafts.get(p,({},None))[0])},None)
        self.push(plans);self.reload()
        self.stat.config(text='清空已暂存，按 Ctrl+S 保存，或点击撤销')
    def discard(self):
        if not self.hold():return False
        if not self.drafts:return True
        answer=mb.askyesnocancel('尚未保存','是否保存当前编辑？',detail=f'共 {len(self.drafts)} 首待保存。选“否”将放弃所有草稿。',parent=self)
        if answer is None:return False
        if answer:return self.save(True)
        paths=set(self.drafts)
        self.drafts.clear();self.past.clear();self.future.clear()
        self.reload();self.repaint(paths)
        return True
    def save(self,all_files=False):
        if not self.hold():return False
        targets=list(self.drafts) if all_files else self.sel[:]
        plans={p:self.drafts[p] for p in targets if p in self.drafts}
        if not all_files:
            for p in targets:
                with taglib.File(str(p)) as f:
                    old=f.tags;clean=normalized(old)
                    extra={k:clean[k] for k in numbers if clean.get(k)!=old.get(k)}
                if extra:
                    fields,pic=plans.get(p,({},None));plans[p]=({**extra,**fields},pic)
        if not plans:
            self.stat.config(text='没有待保存的修改');return True
        return self.flush(plans)
    def flush(self,plans):
        try:
            stamps={p:p.stat().st_mtime_ns for p in plans}
        except Exception as ex:
            mb.showerror('无法读取文件',str(ex),parent=self);return False
        def commit():
            done={};errors=[]
            for p,(fields,pic) in plans.items():
                try:
                    if p.stat().st_mtime_ns!=stamps[p]:raise ValueError('保存期间文件已改变')
                    write(p,fields,pic);done[p]=info(p)
                except Exception as ex:errors.append(f'{p.name}  {ex}')
            return done,errors
        self.busy=True
        try:done,errors=background(self,'正在保存并校验',commit)
        finally:self.busy=False
        self.db.update(done)
        for p in done:self.drafts.pop(p,None)
        if done:
            for stack in (self.past,self.future):
                for pair in stack:
                    for change in pair:
                        for path in set(change).intersection(done):del change[path]
                stack[:]=[pair for pair in stack if pair[0]]
        self.original=None;self.reload();self.repaint(plans)
        self.stat.config(text=f'保存成功 {len(done)} 首  ·  失败 {len(errors)} 首  ·  剩余草稿 {len(self.drafts)} 首')
        if errors:mb.showwarning('未全部保存','\n'.join(errors[:12]),parent=self)
        return not errors
