#pragma once
#include <cstdint>
namespace bl {
// Values match CONFIG_BL_NETWORK_MODE. Ethernet takes priority only after DHCP.
enum class NetworkMode : uint8_t { Wifi=0, Ethernet=1, Fallback=2 };
enum class NetworkLink : uint8_t { None, Wifi, Ethernet };
inline NetworkLink preferred_link(NetworkMode mode, bool wifi_ip, bool eth_ip) {
 if(mode!=NetworkMode::Wifi && eth_ip) return NetworkLink::Ethernet;
 if(mode!=NetworkMode::Ethernet && wifi_ip) return NetworkLink::Wifi;
 return NetworkLink::None;
}
inline bool want_wifi(NetworkMode mode,bool eth_ip,uint32_t elapsed_without_eth) {
 return mode==NetworkMode::Wifi || (mode==NetworkMode::Fallback && !eth_ip && elapsed_without_eth>=10000);
}
inline bool reset_session(NetworkLink previous,NetworkLink next,bool previous_lost,uint32_t old_ip,uint32_t new_ip) {
 return previous!=NetworkLink::None && (previous!=next || previous_lost || old_ip!=new_ip);
}
// Keep only an existing authenticated same-IP WLAN session alive through a
// short link event. The serial/heartbeat watchdogs still run independently.
// A different IP/interface, expired grace, or broken socket remains a fault.
enum class RoamAction : uint8_t { Keep, Wait, Reset };
struct WifiRoam {
 static constexpr uint32_t limit_ms=3000;
 bool waiting=false;
 uint32_t since=0;
 void clear(){waiting=false;since=0;}
 RoamAction decide(uint32_t now,NetworkLink previous,NetworkLink next,bool lost,uint32_t old_ip,uint32_t new_ip,bool authenticated){
  if(!authenticated||previous!=NetworkLink::Wifi||old_ip==0){
   clear();
   return reset_session(previous,next,lost,old_ip,new_ip)?RoamAction::Reset:RoamAction::Keep;
  }
  if(waiting&&uint32_t(now-since)>=limit_ms){clear();return RoamAction::Reset;}
  if(next==NetworkLink::Wifi&&new_ip==old_ip){clear();return RoamAction::Keep;}
  if(next==NetworkLink::None&&new_ip==0){
   if(!waiting){waiting=true;since=now;}
   return RoamAction::Wait;
  }
  clear();return RoamAction::Reset;
 }
};
}
