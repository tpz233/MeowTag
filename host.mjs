import fs from 'node:fs'
import path from 'node:path'
import {loadPlugin} from './plugins/tools/plugin-devkit/src/plugin-loader.js'
import {createRuntime} from './plugins/tools/plugin-devkit/src/runtime.js'
const name=process.argv[2]
if(!/^[a-z]+$/.test(name))throw Error('source')
const plugin=await loadPlugin(path.join(import.meta.dirname,'plugins',name))
const rt=await createRuntime(plugin,{locales:['zh-CN','en']})
const req=JSON.parse(fs.readFileSync(0,'utf8'))
const cfg=Object.fromEntries((plugin.manifest.configFields||[]).map(f=>[f.key,f.defaultValue??'']))
req.config={...cfg,metadata_details:'false',enrich:'false',...req.config}
const op=process.argv[3]
if(op==='check')process.stdout.write('[]')
else if(name==='netease' && op==='meowSearch'){
 const notes=[]
 const ctx=rt.context
 let items=[]
 for (const [label,fn,method] of [['云搜索','searchSongsByCloudSearchFallback','postForm'],['插件主搜索','searchSongsByEapi','eapiRequest']]){
   if(req.cloudOnly && method==='eapiRequest')continue
   const original=ctx[method]
   let status='',valid=false
   ctx[method]=(...args)=>{
     const root=original(...args)
     status=String(root?.code??'')
     const result=method==='postForm'?root?.result:root?.data
     valid=!!result && (Array.isArray(result.songs)||Array.isArray(result.resources)||Number(result.songCount)===0||Number(result.totalCount)===0)
     return root
   }
   try{
     const data=await rt.call(fn,req)
     let hits=JSON.parse(data.raw)
     if(status && status!=='200')notes.push(label+' 业务码 '+status.slice(0,8))
     else if(!Array.isArray(hits)||(!hits.length&&!valid))notes.push(label+' 响应异常')
     else {
       items=hits
       notes.push(label+' '+items.length+' 条')
     }
   }catch(e){notes.push(label+' 请求失败')}
   finally{ctx[method]=original}
   if(items.length)break
 }
 if(items.length && req.config.metadata_details==='true'){
   try{items=ctx.enrichMetadata(items,req,Date.now())||items}catch(e){notes.push('详情补充失败')}
 }
 process.stdout.write(JSON.stringify({items,notes}))
}

else {
 const data=await rt.call(op,req)
 process.stdout.write(data.raw)
}
