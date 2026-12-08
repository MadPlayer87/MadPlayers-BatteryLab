#pragma once
#include <cstdint>
#include "protocol.hpp"
namespace bl {
// No session takeover: recovery is only run with no TCP client.
// A retry never clears the already collected idle confirmation frames.
// Only restart once per verified healthy episode. An unplugged USB device
// never triggers a restart. A reboot starts disarmed until READY is observed.
struct RestartPolicy {
 bool armed=false, timing=false, seen_usb=false;
 uint32_t since=0,last_usb=0;
 bool tick(uint32_t now,bool usb_present,bool client,bool ready){
  if(usb_present){seen_usb=true;last_usb=now;}
  if(ready){armed=true;timing=false;return false;}
  // Allow short driver reopen gaps, but never reboot without a current USB handle.
  if(client||!armed||!seen_usb||elapsed(now,last_usb)>5000){timing=false;return false;}
  if(!timing){timing=true;since=now;}
  if(!usb_present||elapsed(now,since)<60000)return false;
  armed=false;timing=false;return true;
 }
};
enum class RecoveryAction { None, Synchronize, Stop, Reopen };
struct Recovery {
 bool active=false, attempted=false;
 uint32_t since=0,last_attempt=0;
 void begin(uint32_t now){active=true;attempted=false;since=now;last_attempt=now;}
 void finish(){active=false;attempted=false;}
 RecoveryAction next(uint32_t now,bool usb,bool client,bool ready,bool have,bool fresh,bool idle){
  if(!usb||client){finish();return RecoveryAction::None;}
  if(ready){finish();return RecoveryAction::None;}
  if(!active)begin(now);
  if(elapsed(now,since)>=12000)return RecoveryAction::Reopen;
  if(!attempted){attempted=true;last_attempt=now;return RecoveryAction::Synchronize;}
  // Allow the tester's normal sample cadence to deliver two independent frames.
  if(elapsed(now,last_attempt)<3000)return RecoveryAction::None;
  if(have&&fresh&&idle)return RecoveryAction::None;
  last_attempt=now;
  return have&&fresh?RecoveryAction::Stop:RecoveryAction::Synchronize;
 }
};
}
