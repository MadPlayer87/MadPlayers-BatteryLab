#pragma once
#include <cstdint>
#include <cstring>
#include <cerrno>
#include <cstdio>
#include <sys/socket.h>
#include <netinet/in.h>
#include <arpa/inet.h>
#include <fcntl.h>
#include <unistd.h>
#include <netinet/tcp.h>
namespace blguard {
static constexpr uint8_t STOP[] = {0xfa,2,0,0,0,0,0,0,2,0xf8};
static constexpr uint8_t CLEAR[] = {0xfa,8,0,0,0,0,0,0,8,0xf8};
static constexpr uint8_t CONNECT[] = {0xfa,5,0,0,0,0,0,0,5,0xf8};
static constexpr char MAGIC[] = "BLBRIDGE1\n";
template<size_t N> struct Parser {
  uint8_t b[N]{}; size_t len=0;
  template<class F, class B> void feed(uint8_t v,F frame,B beat){
    if(!len && v!=0xfa){if(v==0)beat();return;}
    b[len++]=v;if(len<N)return;
    uint8_t crc=0;for(size_t i=1;i<N-2;i++)crc^=b[i];
    if(b[N-1]==0xf8 && crc%240==b[N-2]){frame(b);len=0;return;}
    size_t i=1;while(i<N && b[i]!=0xfa)i++;
    len=N-i;if(len)std::memmove(b,b+i,len);
  }
};
class Guard {
  int server=-1,client=-1; bool need_stop=true,ready=false,last_idle=false;
  uint32_t beat=0,last_rx=0,last_stop=0,last_listen=0; unsigned idle=0;
  Parser<10> tx;Parser<19> rx;
  static bool nonblock(int fd){int f=fcntl(fd,F_GETFL,0);return f>=0 && fcntl(fd,F_SETFL,f|O_NONBLOCK)==0;}
  bool send_all(const void* b,size_t n){return client>=0 && ::send(client,b,n,0)==static_cast<ssize_t>(n);}
  template<class U> void fault(U& u,uint32_t now){if(client>=0){::shutdown(client,SHUT_RDWR);::close(client);client=-1;}need_stop=true;ready=false;last_idle=false;idle=0;tx.len=rx.len=0;last_rx=0;u.write_array(STOP,sizeof STOP);last_stop=now;}
  void listen_at(uint32_t now){if(server>=0||uint32_t(now-last_listen)<1000)return;last_listen=now;
    int s=::socket(AF_INET,SOCK_STREAM,IPPROTO_TCP);if(s<0)return;int yes=1;setsockopt(s,SOL_SOCKET,SO_REUSEADDR,&yes,sizeof yes);
    sockaddr_in a{};a.sin_family=AF_INET;a.sin_port=htons(5000);a.sin_addr.s_addr=htonl(INADDR_ANY);
    if(!nonblock(s)||::bind(s,reinterpret_cast<sockaddr*>(&a),sizeof a)<0||::listen(s,1)<0){::close(s);return;}server=s;
  }
public:
  template<class U> void loop(U& u,uint32_t now,const char* allowed,const char* allowed2="0.0.0.0"){
    listen_at(now);
    if(client>=0&&(uint32_t(now-beat)>5000||uint32_t(now-last_rx)>8000))fault(u,now);
    // Drain fresh serial frames in a bounded loop. A valid idle sample counts only after STOP.
    for(int k=0;k<256&&u.available()>0;k++){uint8_t v;if(!u.read_byte(&v))break;
      rx.feed(v,[&](const uint8_t* f){
        if(f[1]!=100){last_rx=now;bool is_idle=f[1]<=2 && (unsigned(f[2])*240+f[3])<=5;
          last_idle=is_idle;
          if(need_stop || !ready){idle=is_idle?idle+1:0;if(idle>=2){need_stop=false;ready=true;idle=2;}}
          if(client<0&&!is_idle){need_stop=true;ready=false;idle=0;}
        }
        if(client>=0&&(ready||f[1]==100)&&!send_all(f,19))fault(u,now);
      },[](){});
    }
    if(client<0){
      if(!ready||uint32_t(now-last_rx)>5000){need_stop=true;ready=false;idle=0;}
      if(need_stop&&uint32_t(now-last_stop)>=1000){u.write_array(CONNECT,sizeof CONNECT);u.write_array(STOP,sizeof STOP);last_stop=now;}
      if(server>=0){sockaddr_in a{};socklen_t n=sizeof a;int c=::accept(server,reinterpret_cast<sockaddr*>(&a),&n);
        if(c>=0){if((a.sin_addr.s_addr!=inet_addr(allowed)&&a.sin_addr.s_addr!=inet_addr(allowed2))||!ready||need_stop||!nonblock(c)){::close(c);}else{
          client=c;int yes=1;setsockopt(c,IPPROTO_TCP,TCP_NODELAY,&yes,sizeof yes);beat=last_rx=now;ready=false;last_idle=false;idle=0;rx.len=tx.len=0;
          u.write_array(CONNECT,sizeof CONNECT);u.write_array(STOP,sizeof STOP);if(!send_all(MAGIC,sizeof MAGIC-1))fault(u,now);
        }}
      }
    }
    if(client<0)return;
    uint8_t buf[256];auto n=::recv(client,buf,sizeof buf,0);
    if(n==0){fault(u,now);return;}
    if(n<0){if(errno!=EAGAIN&&errno!=EWOULDBLOCK&&errno!=EINTR)fault(u,now);return;}
    for(ssize_t i=0;i<n&&client>=0;i++)tx.feed(buf[i],[&](const uint8_t* f){
      uint8_t cmd=f[1];if(cmd==6){fault(u,now);return;}
      if(cmd==1||cmd==0x21){if(!ready||uint32_t(now-beat)>5000||uint32_t(now-last_rx)>5000){fault(u,now);return;}}
      if(cmd==8){if(!ready||!last_idle||uint32_t(now-beat)>5000||uint32_t(now-last_rx)>5000||std::memcmp(f,CLEAR,10)!=0){fault(u,now);return;}u.write_array(f,10);last_idle=false;return;}
      if(cmd==1||cmd==0x21)last_idle=false;
      if(cmd==1||cmd==2||cmd==5||cmd==0x21)u.write_array(f,10);
    },[&](){beat=now;});
  }
};
inline Guard guard;
} // namespace
