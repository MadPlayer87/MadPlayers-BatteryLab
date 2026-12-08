#pragma once
#include <cstdint>
#include <cstddef>
#include <cstring>
namespace bl {
constexpr uint8_t STOP[10]={0xfa,2,0,0,0,0,0,0,2,0xf8};
constexpr uint8_t CLEAR[10]={0xfa,8,0,0,0,0,0,0,8,0xf8};
constexpr uint8_t CONNECT[10]={0xfa,5,0,0,0,0,0,0,5,0xf8};
constexpr uint8_t DISCONNECT[10]={0xfa,6,0,0,0,0,0,0,6,0xf8};
inline uint32_t elapsed(uint32_t now,uint32_t then){return now-then;}
inline unsigned value(const uint8_t* f,int i){return unsigned(f[i])*240+f[i+1];}
inline bool idle(const uint8_t* f){return f[1]<=2&&value(f,2)<=5;}
inline bool model(const uint8_t* f){return (f[16]&15)==10;}
inline bool start_valid(const uint8_t* f){
 if(f[1]!=1&&f[1]!=0x21)return false;
 for(int i=2;i<=7;i++)if(f[i]>=240)return false;
 unsigned a=value(f,2),v=value(f,4),end=value(f,6);
 if(a<10||a>5000||a%10||v==0||v>500)return false;
 return f[1]==1?end<=999:end>=10&&end<=1000&&end<a&&end%10==0;
}
template<size_t N> struct Parser {
 uint8_t b[N]{};size_t len=0;
 template<class F,class B> void feed(uint8_t v,F frame,B beat){
   if(!len&&v!=0xfa){if(v==0)beat();return;}
   b[len++]=v;if(len<N)return;
   uint8_t crc=0;for(size_t i=1;i<N-2;i++)crc^=b[i];
   if(b[N-1]==0xf8&&crc%240==b[N-2]){frame(b);len=0;return;}
   size_t i=1;while(i<N&&b[i]!=0xfa)i++;len=N-i;if(len)std::memmove(b,b+i,len);
 }
};
// Pure watchdog state machine. STOP is attempted by the caller when a fault is raised.
struct Gate {
 bool have=false, ready=false, last_idle=false, identified=false, authenticated=false;
 unsigned idle_count=0;uint32_t last_rx=0,last_beat=0;
 void reset(){*this=Gate{};}
 void sample(const uint8_t* f,uint32_t now){if(f[1]==100)return;if(!fresh(now)){ready=false;idle_count=0;}have=true;last_rx=now;identified=model(f);last_idle=identified&&idle(f);if(!last_idle){idle_count=0;ready=false;}else{if(idle_count<2)++idle_count;ready=idle_count>=2;}}
 void heartbeat(uint32_t now){last_beat=now;}
 bool fresh(uint32_t now) const {return have&&elapsed(now,last_rx)<=5000;}
 bool fault(uint32_t now) const {return authenticated&&(!have||!identified||elapsed(now,last_beat)>5000||elapsed(now,last_rx)>8000);}
 bool can_accept(uint32_t now) const {return ready&&last_idle&&identified&&fresh(now);}
 bool can_start(uint32_t now) const {return authenticated&&can_accept(now)&&elapsed(now,last_beat)<=5000;}
 void started(){last_idle=false;idle_count=0;ready=false;}
};
inline int unhex(char c){return c>='0'&&c<='9'?c-'0':c>='a'&&c<='f'?c-'a'+10:c>='A'&&c<='F'?c-'A'+10:-1;}
inline bool decode_hex(const char* s,uint8_t* b,size_t n){if(std::strlen(s)!=n*2)return false;for(size_t i=0;i<n;i++){int x=unhex(s[2*i]),y=unhex(s[2*i+1]);if(x<0||y<0)return false;b[i]=uint8_t(x*16+y);}return true;}
inline void hex(const uint8_t* b,size_t n,char* out){const char* h="0123456789abcdef";for(size_t i=0;i<n;i++){out[i*2]=h[b[i]>>4];out[i*2+1]=h[b[i]&15];}out[n*2]=0;}
inline bool equal(const uint8_t* a,const uint8_t* b,size_t n){uint8_t diff=0;for(size_t i=0;i<n;i++)diff|=a[i]^b[i];return diff==0;}
}
