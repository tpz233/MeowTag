"""Exercise first-use extraction in a private directory, without network access."""
import filecmp
import shutil
import sys
import tempfile
import threading
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
from unittest.mock import patch
import portable as rt

def test_runtime():
    original=rt.RUNTIME
    with tempfile.TemporaryDirectory() as tmp, patch.object(sys,'frozen',True,create=True):
        folder=Path(tmp)
        for name in ('node.exe.xz','curl.exe.xz'):
            shutil.copyfile(rt.ROOT/'build'/'plugin-runtime'/name,folder/name)
        with patch.object(rt,'NODE',folder/'node.exe'),patch.object(rt,'CURL',folder/'curl.exe'):
            with patch.object(rt,'cancelled',return_value=True):
                try:rt.ensure_runtime()
                except InterruptedError:pass
                else:raise AssertionError('cancel')
            assert not list(folder.glob('*.part')) and not rt.NODE.exists()
            with ThreadPoolExecutor(8) as pool:
                list(pool.map(lambda _:rt.ensure_runtime(),range(8)))
            for path in (rt.NODE,rt.CURL):
                assert filecmp.cmp(path,original/path.name,shallow=False)
            before=rt.NODE.stat().st_mtime_ns
            rt.ensure_runtime()
            assert rt.NODE.stat().st_mtime_ns==before
            assert not list(folder.glob('*.part'))
    print('cancel, retry, concurrent unpack, byte comparison, reuse OK')

if __name__=='__main__':test_runtime()
