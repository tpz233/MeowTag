import tempfile,os,hashlib
from pathlib import Path
import tkinter as tk
from tkinter import ttk
from MeowTag import App
def walk(w):
 for c in w.winfo_children():
    yield c
    yield from walk(c)
with tempfile.TemporaryDirectory() as tmp:
 os.environ['LOCALAPPDATA']=tmp
 app=App();app.withdraw();app.about();app.update()
 win=next(w for w in app.winfo_children() if isinstance(w,tk.Toplevel))
 text=next(w for w in walk(win) if isinstance(w,tk.Text))
 picker=next(w for w in walk(win) if isinstance(w,ttk.Combobox))
 assert '禁止用于任何商业用途' in text.get('1.0','end')
 for i,label in enumerate(picker['values']):
    picker.current(i);picker.event_generate('<<ComboboxSelected>>');app.update()
    assert len(text.get('1.0','end'))>100,label
 print('About: verified',len(picker['values']),'documents')
 app.destroy()
for line in Path('third_party_sources/SHA256SUMS.txt').read_text().splitlines():
 h,filename=line.split('  ');assert hashlib.sha256((Path('third_party_sources')/filename).read_bytes()).hexdigest()==h
print('source hashes OK')
