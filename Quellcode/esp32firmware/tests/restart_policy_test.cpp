#include "../main/recovery.hpp"
#include <cassert>
int main(){
 bl::RestartPolicy p;
 assert(!p.tick(0,true,false,false));
 assert(!p.tick(65000,true,false,false)); // no prior ready
 assert(!p.tick(66000,true,false,true));
 assert(!p.tick(67000,true,false,false));
 for(unsigned t=68000;t<127000;t+=1000)assert(!p.tick(t,t%12000!=0,false,false));
 assert(p.tick(127000,true,false,false));
 assert(!p.tick(190000,true,false,false)); // no loop
 assert(!p.tick(191000,true,false,true));
 assert(!p.tick(192000,false,false,false));
 assert(!p.tick(260000,false,false,false)); // unplugged
 assert(!p.tick(261000,true,true,false)); // client connected
 assert(!p.tick(322000,true,true,false));
 bl::RestartPolicy q;assert(!q.tick(0,true,false,true));assert(!q.tick(1,true,false,false));assert(!q.tick(60001,false,false,false)); // no handle
}
