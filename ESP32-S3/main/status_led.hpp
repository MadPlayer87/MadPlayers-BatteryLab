#pragma once
#include <cstdint>
namespace bl {
enum class LedState : uint8_t { Connecting, NoTester, Ready, Active };
struct LedInputs {
 bool boot_grace, usb, usb_error, fresh, identified, usb_grace;
 bool network, client, authenticated, syncing, idle_ready, watchdog_fault;
};
// Display only: no control or safety decision depends on this state.
inline LedState led_state(const LedInputs& s) {
 if(s.usb_error || s.watchdog_fault) return LedState::NoTester;
 if(!s.usb) return s.boot_grace ? LedState::Connecting : LedState::NoTester;
 if(!s.fresh || !s.identified) return s.usb_grace ? LedState::Connecting : LedState::NoTester;
 if(!s.network) return LedState::Connecting;
 if(s.client) return s.authenticated && !s.syncing ? LedState::Active : LedState::Connecting;
 return s.idle_ready ? LedState::Ready : (s.usb_grace ? LedState::Connecting : LedState::NoTester);
}
struct RGB { uint8_t r,g,b; };
// led_strip 2.5.5 sends G,R,B. Swap API arguments to emit R,G,B on RGB boards.
inline RGB driver_color(RGB c,bool rgb_order){return rgb_order?RGB{c.g,c.r,c.b}:c;}
inline RGB led_color(LedState s, uint32_t elapsed_ms) {
 switch(s){
 case LedState::Connecting: return {32,22,0};
 case LedState::NoTester: return elapsed_ms%1000<500 ? RGB{40,0,0}:RGB{0,0,0};
 case LedState::Ready: return {0,32,0};
 case LedState::Active: return elapsed_ms%500<250 ? RGB{0,40,0}:RGB{0,0,0};
 }
 return {0,0,0};
}
}
