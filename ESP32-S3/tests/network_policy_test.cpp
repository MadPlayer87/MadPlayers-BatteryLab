#include "../main/network_policy.hpp"
#include <cassert>
#include <cstdio>
int main(){using namespace bl;using M=NetworkMode;using L=NetworkLink;
 assert(preferred_link(M::Wifi,true,true)==L::Wifi);
 assert(preferred_link(M::Ethernet,true,false)==L::None);
 assert(preferred_link(M::Fallback,true,true)==L::Ethernet);
 assert(preferred_link(M::Fallback,true,false)==L::Wifi);
 assert(!want_wifi(M::Fallback,false,9999));assert(want_wifi(M::Fallback,false,10000));assert(!want_wifi(M::Fallback,true,20000));
 assert(!want_wifi(M::Ethernet,false,20000));assert(want_wifi(M::Wifi,false,0));
 assert(reset_session(L::Ethernet,L::Wifi,false,1,2));assert(reset_session(L::Wifi,L::Ethernet,false,1,2));assert(reset_session(L::Ethernet,L::None,true,1,0));
 assert(reset_session(L::Wifi,L::Wifi,true,1,1));assert(reset_session(L::Wifi,L::Wifi,false,1,2));assert(!reset_session(L::Ethernet,L::Ethernet,false,1,1));assert(!reset_session(L::None,L::Ethernet,false,0,1));
 WifiRoam r;using A=RoamAction;
 assert(r.decide(100,L::Wifi,L::None,true,1,0,true)==A::Wait);
 assert(r.decide(2000,L::Wifi,L::None,true,1,0,true)==A::Wait);
 assert(r.decide(2999,L::Wifi,L::Wifi,true,1,1,true)==A::Keep&&!r.waiting);
 assert(r.decide(4000,L::Wifi,L::None,true,1,0,true)==A::Wait);
 assert(r.decide(7000,L::Wifi,L::Wifi,false,1,1,true)==A::Reset);
 assert(r.decide(7100,L::Wifi,L::None,true,1,0,true)==A::Wait);
 assert(r.decide(7200,L::Wifi,L::Wifi,false,1,2,true)==A::Reset);
 assert(r.decide(7300,L::Wifi,L::Ethernet,false,1,1,true)==A::Reset);
 assert(r.decide(7400,L::Wifi,L::None,true,1,0,false)==A::Reset);
 assert(r.decide(7500,L::Ethernet,L::None,true,1,0,true)==A::Reset);
 assert(r.decide(7600,L::Wifi,L::Wifi,true,1,1,true)==A::Keep);
 assert(r.decide(7700,L::Wifi,L::Wifi,true,1,1,false)==A::Reset);
 // Unsigned millisecond wrap cannot extend the window.
 assert(r.decide(0xffffff00u,L::Wifi,L::None,true,1,0,true)==A::Wait);
 assert(r.decide(0xffffff00u+3000u,L::Wifi,L::None,true,1,0,true)==A::Reset);
 puts("network policy tests passed");}
