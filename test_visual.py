import os,sys,time,ctypes
from ctypes import wintypes as w
from pathlib import Path
import MeowTag as m
from PIL import ImageGrab
import match_settings_ui

class Memory(ctypes.Structure):
    _fields_=[('cb',w.DWORD),('PageFaultCount',w.DWORD)]+[(x,ctypes.c_size_t) for x in ('PeakWorkingSetSize','WorkingSetSize','QuotaPeakPagedPoolUsage','QuotaPagedPoolUsage','QuotaPeakNonPagedPoolUsage','QuotaNonPagedPoolUsage','PagefileUsage','PeakPagefileUsage')]

def memory():
    count=Memory();count.cb=ctypes.sizeof(count)
    handle=ctypes.windll.kernel32.GetCurrentProcess
    handle.restype=w.HANDLE
    assert ctypes.windll.psapi.GetProcessMemoryInfo(handle(),ctypes.byref(count),count.cb)
    print('working_set_mb',round(count.WorkingSetSize/1048576,1))

a=m.App();a.geometry('1240x810+35+35')
a.update();a.after(600,a.quit);a.mainloop();memory()
def shot(win,name):
    win.update();x,y=win.winfo_rootx(),win.winfo_rooty()
    ImageGrab.grab(bbox=(x,y,x+win.winfo_width(),y+win.winfo_height())).save(Path('../qa153')/name)
shot(a,'main.png')
win=match_settings_ui.open_settings(a)
win.geometry('+100+90');a.update();a.after(700,a.quit);a.mainloop()
memory();shot(win,'settings.png')
a.destroy()
