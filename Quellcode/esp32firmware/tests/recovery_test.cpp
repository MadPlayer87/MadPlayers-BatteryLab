#include "../main/recovery.hpp"
#include <cassert>
#include <cstdio>
int main(){using namespace bl;using A=RecoveryAction;
 uint8_t sample[19]{};sample[16]=10;Gate g;Recovery r;
 // A previously active client closes: reset once, STOP externally, synchronize.
 g.sample(sample,100);g.sample(sample,200);g.authenticated=true;g.heartbeat(200);g.started();
 assert(!g.can_start(201));assert(g.fault(5201));g.reset();r.begin(5201);
 assert(r.next(5201,true,false,false,false,false,false)==A::Synchronize);
 // Sample spacing > original one-second retry: two frames must survive.
 g.sample(sample,6500);assert(!g.can_accept(6500));
 assert(r.next(8201,true,false,g.can_accept(8201),g.have,g.fresh(8201),g.last_idle)==A::None);
 g.sample(sample,9000);assert(g.can_accept(9000));assert(r.next(9000,true,false,true,true,true,true)==A::None&&!r.active);
 // Stale data must never make the bridge ready on a single new sample.
 g.sample(sample,15000);assert(!g.can_accept(15000));g.sample(sample,16000);assert(g.can_accept(16000));
 // A non-idle frame revokes readiness, and two new idle frames are required.
 sample[2]=1;g.sample(sample,16100);assert(!g.can_accept(16100));sample[2]=0;g.sample(sample,16200);assert(!g.can_accept(16200));g.sample(sample,16300);assert(g.can_accept(16300));
 // No measurements -> retry, reopen after 12 seconds. Never take over active client.
 r.begin(20000);assert(r.next(20000,true,false,false,false,false,false)==A::Synchronize);
 assert(r.next(22999,true,false,false,false,false,false)==A::None);
 assert(r.next(23000,true,false,false,false,false,false)==A::Synchronize);
 assert(r.next(26000,true,false,false,true,true,false)==A::Stop);
 assert(r.next(32000,true,false,false,false,false,false)==A::Reopen);
 assert(r.next(32001,true,true,false,false,false,false)==A::None&&!r.active);
 assert(r.next(33000,false,false,false,false,false,false)==A::None);
 // Timer rollover.
 r.begin(0xfffffff0u);assert(r.next(0xfffffff0u,true,false,false,false,false,false)==A::Synchronize);
 assert(r.next(0xfffffff0u+12000u,true,false,false,false,false,false)==A::Reopen);
 puts("Recovery, idle confirmation, heartbeat expiry, timeout and no takeover: PASS");
}
