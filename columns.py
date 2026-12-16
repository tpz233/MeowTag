import json
import tkinter as tk

def install(tree,path,sort):
    defaults=list(tree['displaycolumns'])
    try:
        order=json.loads(path.read_text('utf8'))
        if isinstance(order,list) and sorted(order)==sorted(defaults):
            tree.configure(displaycolumns=order)
    except (ValueError,TypeError,OSError):pass

    def save(order):
        tree.configure(displaycolumns=order)
        try:
            path.parent.mkdir(exist_ok=True,parents=True)
            path.write_text(json.dumps(order,ensure_ascii=False),'utf8')
        except OSError:pass

    indicator=tk.Frame(tree,bg='#5688ff')
    drag={}
    def press(e):
        if tree.identify_region(e.x,e.y)!='heading' or tree.instate(['disabled']):return
        drag.update(start=e.x,index=int(tree.identify_column(e.x)[1:])-1,moved=False)
        return 'break'

    def move(e):
        if not drag:return
        if not drag['moved'] and abs(e.x-drag['start'])<5:return 'break'
        drag['moved']=True
        if drag.get('timer'):tree.after_cancel(drag.pop('timer'))
        width=tree.winfo_width()
        if e.x<14 or e.x>width-14:
            tree.xview_scroll(-18 if e.x<14 else 18,'units')
            drag['timer']=tree.after(35,lambda:move(e))
        cols=list(tree['displaycolumns'])
        sizes=[tree.column(k,'width') for k in cols]
        x=1-round(sum(sizes)*tree.xview()[0])
        for j,size in enumerate(sizes):
            if e.x<x+size:break
            x+=size
        else:x-=sizes[-1]
        drag['target']=j
        if j>=drag['index']:x+=sizes[j]
        indicator.place(x=max(0,min(width-3,x-1)),y=0,width=3,relheight=1)
        tree.config(cursor='sb_h_double_arrow')
        return 'break'

    def release(e):
        if not drag:return
        if drag.get('timer'):tree.after_cancel(drag['timer'])
        indicator.place_forget()
        tree.config(cursor='')
        i=drag['index'];j=drag.get('target',i);moved=drag['moved']
        drag.clear()
        order=list(tree['displaycolumns'])
        if moved:
            order.insert(j,order.pop(i))
            save(order)
        elif tree.identify_region(e.x,e.y)=='heading':
            sort(list(tree['columns']).index(order[i]))
        return 'break'

    menu=tk.Menu(tree,tearoff=0)
    menu.add_command(label='恢复默认列顺序',command=lambda:save(defaults))
    def popup(e):
        if tree.identify_region(e.x,e.y)=='heading':menu.tk_popup(e.x_root,e.y_root)
    tree.bind('<Button-3>',popup)
    return press,move,release
