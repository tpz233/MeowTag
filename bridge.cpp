#include <fileref.h>
#include <tpropertymap.h>
#include <tvariant.h>
#include <vector>
#include <string>
#include <stdexcept>
using namespace TagLib;
struct Media {
 FileRef f;
 PropertyMap tags;
 List<VariantMap> pics;
 std::vector<std::string> fields;
 ByteVector bytes;
 bool changed=false;
 Media(const wchar_t *path): f(path) {
  if(f.isNull()||!f.file()->isValid())throw std::runtime_error("file");
  tags=f.properties();
  for(auto &entry:tags){
   fields.push_back(entry.first.to8Bit(true));
   fields.push_back(entry.second.toString(" | ").to8Bit(true));
  }
  pics=f.complexProperties("PICTURE");
  for(auto it=pics.begin();it!=pics.end();++it)
   if((*it).value("pictureType").toString()=="Front Cover"){
    if(it!=pics.begin()){auto front=*it;pics.erase(it);pics.prepend(front);}break;
   }
 }
};
extern "C" {
Media* mt_open(const wchar_t *path,int *props) try {
 auto m=new Media(path);
 if(auto a=m->f.audioProperties()){props[0]=a->lengthInSeconds();props[1]=a->sampleRate();props[2]=a->bitrate();}
 return m;
} catch(...){return nullptr;}
void mt_close(Media *m){delete m;}
const char *mt_text(Media*m,unsigned i){return i<m->fields.size()?m->fields[i].c_str():nullptr;}
const char *mt_pic(Media*m,unsigned i,int *n) try{
 if(i>=m->pics.size())return nullptr;
 m->bytes=m->pics[i].value("data").toByteVector();
 *n=m->bytes.size();return m->bytes.data();
}catch(...){*n=-1;return nullptr;}
int mt_change(Media*m,const char*k,const char*v,int append) try{
 String key(k,String::UTF8);
 if(!append)m->tags.erase(key);
 if(v)m->tags[key].append(String(v,String::UTF8));
 m->changed=true;return 1;
}catch(...){return 0;}
int mt_save(Media*m,const char*pic,int len) try{
 if(m->changed&&!m->f.setProperties(m->tags).isEmpty())return 0;
 if(len>=0){
  if(!m->pics.isEmpty())m->pics.erase(m->pics.begin());
  if(len){
   VariantMap v;
   v["data"]=ByteVector(pic,len);
   v["pictureType"]=String("Front Cover");
   v["description"]=String("");
   v["mimeType"]=String((unsigned char)*pic==137?"image/png":"image/jpeg");
   m->pics.prepend(v);
  }
  if(!m->f.setComplexProperties("PICTURE",m->pics))return 0;
 }
 return m->f.save();
}catch(...){return 0;}
}
