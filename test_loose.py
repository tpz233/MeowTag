import sources as s
from unittest.mock import patch
q=dict(title='01. Some Tune (Official Audio)',artist='Coldplay / Other',album='Parachutes',duration=235000)
assert s.clean_title(q['title'])=='Some Tune'
a=dict(id=1,title='AAA',artist='Coldplai',album='In the woods')
b=dict(id=2,title='BBB',artist='ZZZ',album='Parachutes (Deluxe)')
junk=dict(id=3,title='???',artist='',album='')
assert s.reasons(q,a)==['艺人']
assert s.reasons(q,b)==['专辑']
assert not s.reasons(q,junk)
with patch.object(s,'raw_search',side_effect=lambda src,r,cfg:[] if r==q else [a,b,junk]):
 hits=s.search('QQ 音乐',q,{})
 assert {h['id'] for h in hits}=={1,2} and len(hits)==2
with patch.object(s,'invoke',return_value=dict(notes=['云搜索 0 条'],items=[])),patch.object(s,'fetch',return_value=b'{"code":405}'):
 hits=s.search('网易云音乐',q,{})
 assert not hits and '无法确认' in hits.notes[-1] and str(hits.notes).count('405')==1
with patch.object(s,'invoke',return_value=dict(notes=['云搜索 0 条'],items=[])),patch.object(s,'fetch',return_value=b'{"code":200,"result":{"songCount":0}}'):
 hits=s.search('网易云音乐',q,{})
 assert not hits and '未找到' in hits.notes[-1]
print('OK: album OR artist, empty tags, deduplication, 405 vs empty')

