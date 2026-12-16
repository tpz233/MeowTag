"""MeowTag Windows plugin runtime. Keep plugin subprocesses scoped to their caller."""
import ctypes as ct
from ctypes import wintypes as wt
import os,subprocess,threading,time,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parent
RUNTIME=ROOT/'runtime'
NODE=RUNTIME/'node.exe'
CURL=RUNTIME/'curl.exe'
STOP=threading.Event()
current=threading.local()
class _Basic(ct.Structure):
    _fields_=[('processTime',ct.c_int64),('jobTime',ct.c_int64),('flags',wt.DWORD),
              ('minimum',ct.c_size_t),('maximum',ct.c_size_t),('limit',wt.DWORD),
              ('affinity',ct.c_size_t),('priority',wt.DWORD),('scheduling',wt.DWORD)]
class _Limits(ct.Structure):
    _fields_=[('basic',_Basic),('io',ct.c_uint64*6),('memory',ct.c_size_t*4)]
kernel=ct.WinDLL('kernel32',use_last_error=True)
def api(name,out,*args):
    fn=getattr(kernel,name);fn.argtypes=args;fn.restype=out;return fn
create=api('CreateJobObjectW',wt.HANDLE,ct.c_void_p,wt.LPCWSTR)
configure=api('SetInformationJobObject',wt.BOOL,wt.HANDLE,ct.c_int,ct.c_void_p,wt.DWORD)
attach=api('AssignProcessToJobObject',wt.BOOL,wt.HANDLE,wt.HANDLE)
close=api('CloseHandle',wt.BOOL,wt.HANDLE)
def cancelled():
    flag=getattr(current,'cancel',None)
    return STOP.is_set() or (flag is not None and flag.is_set())
_unpack_lock=threading.Lock()

def ensure_runtime():
    if not getattr(sys,'frozen',False):
        return
    import lzma
    with _unpack_lock:
        for target in (NODE,CURL):
            if target.is_file():
                continue
            archive=target.with_suffix('.exe.xz')
            partial=target.with_suffix('.exe.part')
            try:
                with lzma.open(archive,'rb') as src, partial.open('wb') as dst:
                    while chunk:=src.read(256*1024):
                        if cancelled():raise InterruptedError('已停止搜索')
                        dst.write(chunk)
                partial.replace(target)
            except (OSError,lzma.LZMAError,EOFError) as exc:
                if isinstance(exc,InterruptedError):raise
                raise RuntimeError(f'无法展开 {target.name}，请检查临时目录空间及程序完整性。') from exc
            finally:
                partial.unlink(missing_ok=True)

def run_node(name,op,payload):
    if cancelled():raise InterruptedError('已停止搜索')
    ensure_runtime()
    if cancelled():raise InterruptedError('已停止搜索')
    if not NODE.is_file() or not CURL.is_file():
        raise RuntimeError('缺少内置运行组件。源码运行请先执行 prepare_runtime.py，便携版请重新获取完整 EXE。')
    env=os.environ.copy()
    for key in ('NODE_OPTIONS','NODE_PATH','NODE_EXTRA_CA_CERTS','NODE_COMPILE_CACHE','CURL_CA_BUNDLE','SSL_CERT_FILE','SSL_CERT_DIR'):
        env.pop(key,None)
    env['PATH']=str(RUNTIME)
    args=[str(NODE),'--experimental-vm-modules',str(ROOT/'host.mjs'),name,op]
    job=create(None,None)
    if not job:raise ct.WinError(ct.get_last_error())
    proc=None
    try:
        limits=_Limits();limits.basic.flags=0x2000  # JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
        if not configure(job,9,ct.byref(limits),ct.sizeof(limits)):raise ct.WinError(ct.get_last_error())
        proc=subprocess.Popen(args,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,
                              env=env,cwd=str(ROOT),creationflags=subprocess.CREATE_NO_WINDOW)
        if not attach(job,int(proc._handle)):raise ct.WinError(ct.get_last_error())
        deadline=time.monotonic()+50
        while True:
            if cancelled():raise InterruptedError('已停止搜索')
            if time.monotonic()>=deadline:raise subprocess.TimeoutExpired(args,50)
            try:
                out,err=proc.communicate(payload,timeout=.25)
                return subprocess.CompletedProcess(args,proc.returncode,out,err)
            except subprocess.TimeoutExpired:payload=None
    finally:
        close(job)
        if proc is not None and proc.poll() is None:
            proc.kill()
            proc.communicate()

