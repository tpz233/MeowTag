"""Non-modal guide driven by the library and search window."""
import tkinter as tk


class Walkthrough:
    def __init__(self, app, main):
        self.app, self.main = app, main
        self.active = False
        self.win = self.banner = self.target = None
        self.step = 0
        app.s.configure('Tour.TButton', background='#ffcd55', foreground='#211800',
                        bordercolor='#f29700', lightcolor='#ffcd55', darkcolor='#f29700')
        app.s.map('Tour.TButton', background=[('pressed','#ffb92e'),('active','#ffe29a')],
                  foreground=[('!disabled','#211800')])

    def start(self):
        if self.win is None:
            self.active = True
            self.sync()

    def clear(self):
        if self.target is not None and self.target.winfo_exists():
            self.target.configure(style=self.original)
        if self.banner is not None and self.banner.winfo_exists():
            self.banner.destroy()
        self.target = self.banner = None

    def stop(self):
        self.active = False
        self.clear()
        self.win = self.panel = self.expand = self.log = self.close = None
        self.step = 0
        try:
            self.app.pref.parent.mkdir(parents=True, exist_ok=True)
            self.app.pref.with_name('guide-152.txt').write_text('seen')
        except OSError:
            pass

    def show(self, step, target, message):
        self.clear()
        self.step, self.target = step, target
        if target is not None:
            self.original = target.cget('style')
            target.configure(style='Tour.TButton')
        parent = self.panel if self.win else self.main
        first = parent.pack_slaves()[0]
        self.banner = tk.Frame(parent, bg='#293653', padx=9, pady=5)
        self.banner.pack(before=first, fill='x', pady=(2,4))
        tk.Label(self.banner, text=f'  {step} / 6  ', bg='#ffcd55', fg='#211800',
                 font=('Segoe UI',10,'bold')).pack(side='left')
        tk.Button(self.banner, text='结束引导' if step == 6 else '跳过引导',
                  command=self.stop, relief='flat', bg='#405174', fg='white',
                  padx=10, pady=1).pack(side='right')
        tk.Label(self.banner, text=message, bg='#293653', fg='white',
                 anchor='w').pack(side='left', padx=10, fill='x', expand=True)

    def sync(self):
        if not self.active or self.win is not None:
            return
        a = self.app
        if not a.db:
            self.show(1, a.folder_button, '点击「＋ 文件夹」，选择一个有音乐的文件夹。也可以直接拖入。')
        elif not a.visible:
            self.show(2, a.reset_button, '当前筛选没有歌曲，点击「重置」恢复列表。')
        elif not a.sel:
            self.show(2, a.select_button, '点击「全选」，或在列表里点一首想匹配的歌。')
        else:
            self.show(3, a.match_button, '点击「匹配」，选择歌曲信息、歌词和封面的来源。')

    def attach(self, win, panel, go, expand, log, close):
        if not self.active:
            return
        self.win, self.panel = win, panel
        self.expand, self.log, self.close = expand, log, close
        win.bind('<Destroy>', self.detached, add='+')
        self.show(4, go, '确认来源后点击「开始搜索」。会向所选来源发送歌曲信息，不会写入文件。')

    def detached(self, event):
        if event.widget is not self.win:
            return
        self.win = self.panel = self.expand = self.log = self.close = None
        if self.step >= 5:
            self.stop()
        else:
            self.sync()

    def searching(self):
        if self.win:
            self.show(4, None, '正在搜索，请稍候。可以点击「停止搜索」中断查询。')

    def results(self, found):
        if self.win:
            if found:
                self.show(5, self.expand, '点击「全部展开」查看候选。双击候选可勾选或取消。')
            else:
                self.show(5, self.log, '没有找到候选，点击「查询记录」查看本次搜索详情。')

    def finish_step(self, button):
        if self.step == 5 and self.target is button:
            self.show(6, self.close, '点击「关闭」结束练习。实际保存时，点「写入勾选结果」会直接写入。')
