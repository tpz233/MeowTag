from pathlib import Path
import zipfile,sys,re
version=sys.argv[1]
assert re.fullmatch(r'\d+\.\d+\.\d+',version)
name='MeowTag-'+version
dest=(Path(sys.argv[2]) if len(sys.argv)>2 else Path('dist'))/name
exe=Path('dist')/(name+'.exe')
if not exe.is_file(): sys.exit('Build the EXE first')
dest.mkdir(exist_ok=False,parents=True)
import shutil
shutil.copyfile(exe,dest/exe.name)
shutil.copyfile('MeowTag.ico',dest/'MeowTag.ico')
text=Path('README.md').read_text('utf8')
assert name+'.exe' in text
notes=Path('Update.MD')
if not notes.is_file() or not re.fullmatch(
        rf'# MeowTag {re.escape(version)} 更新说明\n\s*\S.*',
        notes.read_text('utf-8-sig').strip(),re.S):
    sys.exit(f'请先编写 Update.MD，首行应为「# MeowTag {version} 更新说明」，并填写当版更新内容。')
docs=['README.md','Update.MD','OPEN_SOURCE.md','THIRD_PARTY_NOTICES.md','BUILD.md']
for file in docs:(dest/file).write_bytes(Path(file).read_bytes())
files=docs[1:]+['modern_ui.py','match_config.py','match_settings_ui.py','test_settings.py','walkthrough.py','test_tour.py','test_151.py','drafts.py','discover.py','album_ui.py','pack_runtime.py','test_runtime.py','cell_editor.py','tracktext.py','textimport_ui.py','columns.py','test_import.py','check_about.py','plugins/README.md','prepare_runtime.py','portable.py','README.md','MeowTag.py','core.py','lyrics.py','sources.py','host.mjs','MeowTag.ico','test_loose.py',name+'.spec','test_search.py','test_all.py','release.py','plugins/LICENSE']
dirs=[Path('licenses'),Path('third_party_sources')]+[p.parent for p in Path('plugins').glob('*/manifest.json')]+[Path('plugins/tools/plugin-devkit')]
archive=dest/(name+'-source.zip')
with zipfile.ZipFile(archive,'w',zipfile.ZIP_DEFLATED) as z:
 for f in files:z.write(f)
 for root in dirs:
    for p in sorted(root.rglob('*')):
        if p.is_file() and "__pycache__" not in p.parts:z.write(p)
with zipfile.ZipFile(archive) as z:
 assert z.testzip() is None
 for file in docs:assert z.read(file)==(dest/file).read_bytes()
 print(len(z.namelist()),'files verified')



