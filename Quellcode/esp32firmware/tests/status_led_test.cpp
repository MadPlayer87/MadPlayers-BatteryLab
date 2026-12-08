#include "../main/status_led.hpp"
#include <cassert>
#include <cstdio>
int main(){using namespace bl;
 LedInputs s{};
 s.boot_grace=true; assert(led_state(s)==LedState::Connecting);
 s.boot_grace=false; assert(led_state(s)==LedState::NoTester);
 s.usb=true;s.usb_grace=true;assert(led_state(s)==LedState::Connecting);
 s.usb_grace=false;assert(led_state(s)==LedState::NoTester);
 s.fresh=true;s.identified=true;assert(led_state(s)==LedState::Connecting);
 s.network=true;s.idle_ready=true;assert(led_state(s)==LedState::Ready);
 s.client=true;assert(led_state(s)==LedState::Connecting);
 s.authenticated=true;s.syncing=true;assert(led_state(s)==LedState::Connecting);
 s.syncing=false;assert(led_state(s)==LedState::Active);
 s.idle_ready=false;assert(led_state(s)==LedState::Active);
 s.watchdog_fault=true;assert(led_state(s)==LedState::NoTester);
 s.watchdog_fault=false;s.fresh=false;assert(led_state(s)==LedState::NoTester);
 s.fresh=true;s.usb_error=true;assert(led_state(s)==LedState::NoTester);
 s.usb_error=false;s.client=false;s.authenticated=false;assert(led_state(s)==LedState::NoTester);
 assert(led_color(LedState::Connecting,0).r>0&&led_color(LedState::Connecting,600).g>0);
 assert(led_color(LedState::NoTester,499).r>0&&led_color(LedState::NoTester,500).r==0);
 assert(led_color(LedState::Active,249).g>0&&led_color(LedState::Active,250).g==0);
 assert(led_color(LedState::Ready,5000).g>0);
 puts("RGB state transitions and blink timing: PASS");
 auto r=bl::driver_color({40,0,0},true);assert(r.r==0&&r.g==40&&r.b==0);
 auto g=bl::driver_color({0,40,0},true);assert(g.r==40&&g.g==0&&g.b==0);
 auto grb=bl::driver_color({40,0,0},false);assert(grb.r==40&&grb.g==0&&grb.b==0);
}
