#include "sdkconfig.h"
#include <atomic>
#include <cstdio>
#include <cstring>
#include <cerrno>
#include <fcntl.h>
#include <unistd.h>
#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "freertos/queue.h"
#include "esp_log.h"
#include "esp_wifi.h"
#include "esp_event.h"
#include "esp_netif.h"
#include "esp_mac.h"
#include "esp_random.h"
#include "esp_timer.h"
#include "esp_system.h"
#include "esp_task_wdt.h"
#include "nvs_flash.h"
#include "lwip/sockets.h"
#include "lwip/inet.h"
#include "usb/usb_host.h"
#include "usb/cdc_acm_host.h"
#include "usb/vcp_ch34x.h"
#include "mbedtls/md.h"
#include "protocol.hpp"
#include "firmware_version.hpp"
#include "recovery.hpp"
#include "status_led_driver.hpp"
#include "network_driver.hpp"
static const char* TAG="BatteryLab";
static constexpr uint16_t TCP_PORT=5000, UDP_PORT=5001;
static std::atomic<bool> usb_error{false};
static bl::NetworkLink active_link=bl::NetworkLink::None;
static uint32_t active_ip=0;
static QueueHandle_t rx_queue=nullptr;
static cdc_acm_dev_hdl_t usb=nullptr;
static uint8_t key[32]{};
static char device_name[40]{};
static int tcp=-1,udp=-1,client=-1;
static uint32_t accepted=0,last_open=0,last_bind=0,last_close_attempt=0;
static bool stop_sent=false,initial_sync=false;
static bl::Recovery recovery;
static bl::RestartPolicy restart_policy;
static uint32_t session_losses=0,usb_reopens=0;
static bool task_watchdog=false;
static constexpr uint8_t RESTART[10]={0xfa,0x7e,0,0,0,0,0,0,0x7e,0xf8};
static uint32_t led_boot=0,led_usb_attached=0;
static void update_status_led(uint32_t now);
static bl::Gate gate;
static bl::WifiRoam roam;
static bl::Parser<19> rx;
static bl::Parser<10> tx;
static uint8_t nonce[32]{};
static char auth_buf[130]{};static size_t auth_len=0;
static uint32_t ms(){return uint32_t(esp_timer_get_time()/1000);}
static void closefd(int& fd){if(fd>=0){close(fd);fd=-1;}}
static bool nonblock(int fd){int f=fcntl(fd,F_GETFL,0);return f>=0&&fcntl(fd,F_SETFL,f|O_NONBLOCK)==0;}
static bool send_client(const void* p,size_t n){return client>=0&&send(client,p,n,0)==ssize_t(n);}
static bool serial_send(const uint8_t* p){if(!usb||usb_error.load())return false;esp_err_t e=cdc_acm_host_data_tx_blocking(usb,p,10,150);if(e!=ESP_OK){ESP_LOGW(TAG,"USB TX: %s",esp_err_to_name(e));usb_error=true;return false;}return true;}
static void fault(const char* why){
 if(client>=0){if(gate.authenticated&&strcmp(why,"Client abgemeldet")!=0&&strcmp(why,"Manueller Neustart")!=0)++session_losses;ESP_LOGW(TAG,"Session beendet: %s",why);shutdown(client,SHUT_RDWR);closefd(client);}
 gate.reset();roam.clear();initial_sync=false;rx.len=tx.len=auth_len=0;
 stop_sent=false;
 if(rx_queue)xQueueReset(rx_queue);
 recovery.begin(ms());
 if(usb&&!usb_error.load()) stop_sent=serial_send(bl::STOP);
}
static bool close_usb(uint32_t now){
 last_close_attempt=now;
 if(usb){auto e=cdc_acm_host_close(usb);if(e!=ESP_OK){ESP_LOGW(TAG,"USB close: %s; gesperrt, neuer Versuch",esp_err_to_name(e));usb_error=true;return false;}usb=nullptr;++usb_reopens;}
 xQueueReset(rx_queue);rx.len=tx.len=0;gate.reset();recovery.finish();stop_sent=false;usb_error=false;last_open=ms();return true;
}
static void usb_event(const cdc_acm_host_dev_event_data_t* e,void*){if(e->type==CDC_ACM_HOST_DEVICE_DISCONNECTED||e->type==CDC_ACM_HOST_ERROR)usb_error=true;}
static bool usb_rx(const uint8_t* data,size_t n,void*){for(size_t i=0;i<n;i++)if(xQueueSend(rx_queue,data+i,0)!=pdTRUE){usb_error=true;break;}return true;}
static void usb_events(void*){while(true){uint32_t events=0;usb_host_lib_handle_events(portMAX_DELAY,&events);if(events&USB_HOST_LIB_EVENT_FLAGS_NO_CLIENTS)usb_host_device_free_all();}}
static int bind_socket(int type,int port){int s=socket(AF_INET,type,0);if(s<0)return -1;int yes=1;setsockopt(s,SOL_SOCKET,SO_REUSEADDR,&yes,sizeof yes);sockaddr_in a{};a.sin_family=AF_INET;a.sin_port=htons(port);a.sin_addr.s_addr=type==SOCK_STREAM?active_ip:htonl(INADDR_ANY);if(!nonblock(s)||bind(s,reinterpret_cast<sockaddr*>(&a),sizeof a)<0||(type==SOCK_STREAM&&listen(s,2)<0)){close(s);return -1;}return s;}
// Read-only diagnostics over UDP; advisory, not a control authorization.
static void discovery(uint32_t now){
 if(udp<0)return;
 for(int i=0;i<8;i++){
  char b[128];sockaddr_in a{};socklen_t n=sizeof a;
  int l=recvfrom(udp,b,sizeof(b)-1,0,reinterpret_cast<sockaddr*>(&a),&n);
  if (l < 0) {
   break;
  }
  b[l] = 0;
  bool detail3=l==34&&memcmp(b,"BLSTATUS3 ",10)==0;
  bool detail2=detail3||(l==34&&memcmp(b,"BLSTATUS2 ",10)==0);
  bool detail=detail2||(l==34&&memcmp(b,"BLSTATUS1 ",10)==0);
  bool basic=l==36&&memcmp(b,"BLDISCOVER1 ",12)==0;
  if(!detail&&!basic)continue;
  const char* token=b+(detail?10:12);
  bool good=true;for(int j=0;j<24;j++)if(bl::unhex(token[j])<0)good=false;
  if(!good)continue;
  const char* state=tcp<0?"RECOVERING":client>=0?"BUSY":(usb&&!usb_error.load()?(gate.can_accept(now)?"READY":"RECOVERING"):"USB-WAIT");
  char out[256];int len;
  if(detail){
   // Heartbeat age is -1 without an authenticated session. Counters are since boot.
   long beat=gate.authenticated?long(bl::elapsed(now,gate.last_beat)):-1L;
   const char* ds=client>=0&&gate.authenticated?(initial_sync?"SYNC":"CONNECTED"):state;
   len=snprintf(out,sizeof out,"BLSTATUS1 %s %s %s %llu %ld %lu %lu %s %u",
    token,device_name,ds,(unsigned long long)(esp_timer_get_time()/1000000),beat,
    (unsigned long)session_losses,(unsigned long)usb_reopens,
    active_link==bl::NetworkLink::Ethernet?"LAN":"WLAN",tcp>=0&&gate.can_accept(now)?1u:0u);
   if(detail2 && len>0 && len<int(sizeof out)){
    // Only the active WLAN link has a meaningful RSSI. LAN and missing readings are NA.
    out[8]='2';
    wifi_ap_record_t ap{};
    if(active_link==bl::NetworkLink::Wifi && esp_wifi_sta_get_ap_info(&ap)==ESP_OK && ap.rssi<0 && ap.rssi>=-127){
     len+=snprintf(out+len,sizeof(out)-size_t(len)," %d",int(ap.rssi));
    }else{
     len+=snprintf(out+len,sizeof(out)-size_t(len)," NA");
    }
    if(detail3 && len>0 && len<int(sizeof out)){
     out[8]='3';
     len+=snprintf(out+len,sizeof(out)-size_t(len)," %s",BL_FIRMWARE_VERSION);
    }
   }
  }else len=snprintf(out,sizeof out,"BLDEVICE1 %s %s %s",token,device_name,state);
  if(len>0&&len<int(sizeof out))sendto(udp,out,len,0,reinterpret_cast<sockaddr*>(&a),n);
 }
}
static bool mac(const uint8_t* msg,size_t n,uint8_t* out){const mbedtls_md_info_t* info=mbedtls_md_info_from_type(MBEDTLS_MD_SHA256);return info&&mbedtls_md_hmac(info,key,sizeof key,msg,n,out)==0;}
static void accept_client(uint32_t now){if(tcp<0)return;sockaddr_in a{};socklen_t n=sizeof a;int c=accept(tcp,reinterpret_cast<sockaddr*>(&a),&n);if(c<0)return;if(client>=0||!usb||usb_error.load()||!gate.can_accept(now)||!nonblock(c)){close(c);return;}client=c;recovery.finish();int yes=1;setsockopt(c,IPPROTO_TCP,TCP_NODELAY,&yes,sizeof yes);accepted=now;auth_len=0;tx.len=0;gate.authenticated=false;esp_fill_random(nonce,sizeof nonce);char ch[65];bl::hex(nonce,sizeof nonce,ch);char hello[80];int l=snprintf(hello,sizeof hello,"BLBRIDGE2\n%s\n",ch);if(!send_client(hello,l))fault("Handshake TX");}
static bool authorize(uint32_t now){
 if(auth_len!=129||auth_buf[128]!='\n'||!gate.can_accept(now))return false;
 auth_buf[128]=0;uint8_t proof[32],expected[32],cn[32];if(!bl::decode_hex(auth_buf+64,proof,32))return false;auth_buf[64]=0;if(!bl::decode_hex(auth_buf,cn,32))return false;
 uint8_t msg[70];memcpy(msg,nonce,32);memcpy(msg+32,cn,32);memcpy(msg+64,"client",6);if(!mac(msg,sizeof msg,expected)||!bl::equal(proof,expected,32))return false;
 memcpy(msg+64,"server",6);if(!mac(msg,sizeof msg,expected))return false;
 char verify[66];bl::hex(expected,32,verify);verify[64]='\n';verify[65]=0;
 if(!send_client(verify,65)||!send_client("BLBRIDGE1\n",10))return false;
 gate.authenticated=true;gate.heartbeat(now);gate.started();gate.ready=false;initial_sync=true;rx.len=0;xQueueReset(rx_queue); // require new idle confirmation after CONNECT+STOP
 if(!serial_send(bl::CONNECT)||!serial_send(bl::STOP))return false;
 ESP_LOGI(TAG,"Client authentifiziert");return true;
}
static void network_rx(uint32_t now){if(client<0)return;if(!gate.authenticated&&bl::elapsed(now,accepted)>2000){fault("Auth timeout");return;}if(gate.fault(now)){fault("Heartbeat oder USB-Messwerte fehlen");return;}
 uint8_t b[256];int n=recv(client,b,sizeof b,0);if(n==0){fault("TCP getrennt");return;}if(n<0){if(errno!=EAGAIN&&errno!=EWOULDBLOCK&&errno!=EINTR)fault("TCP RX");return;}
 for(int i=0;i<n&&client>=0;i++){
  if(!gate.authenticated){if(auth_len>=129){fault("Auth Format");break;}auth_buf[auth_len++]=char(b[i]);if(auth_len==129&&!authorize(now)){fault("Auth abgelehnt");break;}continue;}
  tx.feed(b[i],[&](const uint8_t* f){
   uint8_t cmd=f[1];bool valid=false;
   // This private command is consumed by the bridge and NEVER forwarded to the tester.
   if(cmd==0x7e&&memcmp(f,RESTART,10)==0){
    if(!roam.waiting&&!initial_sync&&gate.can_start(now)){
     fault("Manueller Neustart");
     closefd(tcp);closefd(udp);
     if(usb&&!close_usb(ms()))ESP_LOGW(TAG,"USB close vor Neustart fehlgeschlagen");
     ESP_LOGI(TAG,"Manueller Neustart: Server geschlossen");
     vTaskDelay(pdMS_TO_TICKS(100));
     esp_restart();
    }
    else ESP_LOGW(TAG,"Neustart verweigert: Stillstand nicht bestaetigt");
    return;
   }
   if(cmd==6&&memcmp(f,bl::DISCONNECT,10)==0){fault("Client abgemeldet");return;}
   if(roam.waiting&&cmd!=2){fault("Befehl waehrend WLAN-Wechsel");return;}
   if(cmd==2&&memcmp(f,bl::STOP,10)==0){valid=true;gate.started();gate.ready=false;}
   if(cmd==5&&memcmp(f,bl::CONNECT,10)==0)valid=true;
   if(cmd==8&&memcmp(f,bl::CLEAR,10)==0&&gate.can_start(now)){valid=true;gate.started();gate.ready=false;}
   if(bl::start_valid(f)&&gate.can_start(now)){valid=true;gate.started();gate.ready=false;}
   if(!valid){fault("Befehl nicht freigegeben");return;}
   if(!serial_send(f))fault("USB TX Fehler");
  },[&](){gate.heartbeat(now);});
 }
}
static void serial_rx(uint32_t now){if(!usb||usb_error.load())return;uint8_t v;for(int i=0;i<512&&xQueueReceive(rx_queue,&v,0)==pdTRUE;i++){
 rx.feed(v,[&](const uint8_t* f){
  if(f[1]!=100){if(!stop_sent&&client<0)return;gate.sample(f,now);if(!gate.identified){if(client>=0||!recovery.active)fault("Falsches Testermodell");return;}if(client<0&&!gate.last_idle&&!recovery.active){fault("Unerwarteter aktiver Tester");return;}}
  if(initial_sync&&gate.ready)initial_sync=false;
  if(client>=0&&gate.authenticated&&(!initial_sync||f[1]==100)&&!send_client(f,19))fault("TCP Messdaten TX");
 },[](){});
 }}
static void update_status_led(uint32_t now){
 bl::publish_led(bl::led_state({
  bl::elapsed(now,led_boot)<5000,usb!=nullptr,usb_error.load(),gate.fresh(now),gate.identified,
  bl::elapsed(now,led_usb_attached)<5000,active_ip!=0&&tcp>=0&&udp>=0,
  client>=0,gate.authenticated,initial_sync,gate.can_accept(now),gate.fault(now)
 }));
}
extern "C" void app_main(){
 led_boot=ms();
#if CONFIG_BL_WAVESHARE
 if(CONFIG_BL_RGB_GPIO!=38&&CONFIG_BL_RGB_GPIO!=-1){ESP_LOGE(TAG,"Waveshare RGB GPIO ungueltig");return;}
#else
 if(bl::network_mode!=bl::NetworkMode::Wifi){ESP_LOGE(TAG,"LAN nur auf Waveshare");return;}
#endif
 bl::start_status_led();
 if(!bl::decode_hex(CONFIG_BL_PAIR_CODE,key,32)||(bl::network_mode!=bl::NetworkMode::Ethernet&&(strlen(CONFIG_BL_WIFI_SSID)==0||strlen(CONFIG_BL_WIFI_SSID)>32||strlen(CONFIG_BL_WIFI_PASSWORD)<8||strlen(CONFIG_BL_WIFI_PASSWORD)>63))){ESP_LOGE(TAG,"Netzwerk-Konfiguration und 64-stelligen zufaelligen Code per menuconfig setzen");bl::publish_led(bl::LedState::NoTester);return;}
 bool nonzero=false;for(auto v:key)nonzero|=v!=0;if(!nonzero){ESP_LOGE(TAG,"Nullschluessel verboten");bl::publish_led(bl::LedState::NoTester);return;}
 esp_err_t e=nvs_flash_init();if(e==ESP_ERR_NVS_NO_FREE_PAGES||e==ESP_ERR_NVS_NEW_VERSION_FOUND){ESP_ERROR_CHECK(nvs_flash_erase());e=nvs_flash_init();}ESP_ERROR_CHECK(e);
 ESP_ERROR_CHECK(esp_netif_init());ESP_ERROR_CHECK(esp_event_loop_create_default());
 uint8_t macaddr[6];ESP_ERROR_CHECK(esp_read_mac(macaddr,ESP_MAC_WIFI_STA));snprintf(device_name,sizeof device_name,"BatteryLab-%02X%02X%02X",macaddr[3],macaddr[4],macaddr[5]);
 bl::start_network(ms());
 rx_queue=xQueueCreate(4096,1);if(!rx_queue){ESP_LOGE(TAG,"RX queue fehlt");bl::publish_led(bl::LedState::NoTester);return;}usb_host_config_t hc{};hc.skip_phy_setup=false;hc.intr_flags=ESP_INTR_FLAG_LEVEL1;ESP_ERROR_CHECK(usb_host_install(&hc));if(xTaskCreate(usb_events,"usb-host",4096,nullptr,10,nullptr)!=pdPASS){bl::publish_led(bl::LedState::NoTester);return;}ESP_ERROR_CHECK(cdc_acm_host_install(nullptr));
 ESP_LOGI(TAG,"CH340 Host 1A86:7523 / 9600 8E1");
 // IDF initializes the task watchdog at boot; subscribe the actual bridge loop.
 esp_err_t wd=esp_task_wdt_add(nullptr);
 task_watchdog=wd==ESP_OK||esp_task_wdt_status(nullptr)==ESP_OK;
 if(!task_watchdog)ESP_LOGW(TAG,"Task watchdog registration failed: %s",esp_err_to_name(wd));
 while(true){if(task_watchdog)esp_task_wdt_reset();uint32_t now=ms();
  auto next=bl::current_link();uint32_t next_ip=bl::link_ip(next);
  if(!next_ip)next=bl::NetworkLink::None;
  bool lost_wifi=bl::wifi_lost.exchange(false),lost_eth=bl::eth_lost.exchange(false);
  bool lost=(active_link==bl::NetworkLink::Wifi&&lost_wifi)||(active_link==bl::NetworkLink::Ethernet&&lost_eth);
  bool was_roaming=roam.waiting;
  auto roam_action=roam.decide(now,active_link,next,lost,active_ip,next_ip,client>=0&&gate.authenticated&&!initial_sync);
  if(roam_action==bl::RoamAction::Wait&&!was_roaming)ESP_LOGI(TAG,"WLAN-Wechsel: maximal 3 s, Watchdog bleibt aktiv");
  if(roam_action==bl::RoamAction::Reset){
   fault("Netzwerkwechsel / Verbindungsverlust");closefd(tcp);closefd(udp);
  }else if(was_roaming&&roam_action==bl::RoamAction::Keep){
   ESP_LOGI(TAG,"WLAN mit gleicher IP wieder verfuegbar");
  }
  if(roam_action!=bl::RoamAction::Wait&&(active_link!=next||active_ip!=next_ip)){
   active_link=next;active_ip=next_ip;
   if(auto* netif=bl::link_netif(next))esp_netif_set_default_netif(netif);
   ESP_LOGI(TAG,"Netzwerk: %s",next==bl::NetworkLink::Ethernet?"LAN":next==bl::NetworkLink::Wifi?"WLAN":"WAIT");
  }
  bl::manage_wifi(now);
  if(usb_error.load()){if(client>=0)fault("USB Fehler/Abziehen");if(bl::elapsed(now,last_close_attempt)>=1000)close_usb(ms());}
  if(!usb&&!usb_error.load()&&bl::elapsed(ms(),last_open)>=1000){last_open=now;cdc_acm_host_device_config_t dc{};dc.connection_timeout_ms=300;dc.out_buffer_size=64;dc.in_buffer_size=512;dc.event_cb=usb_event;dc.data_cb=usb_rx;
   if(ch34x_vcp_open(0x7523,0,&dc,&usb)==ESP_OK&&usb){cdc_acm_line_coding_t lc{};lc.dwDTERate=9600;lc.bCharFormat=0;lc.bParityType=2;lc.bDataBits=8;if(cdc_acm_host_line_coding_set(usb,&lc)!=ESP_OK){usb_error=true;}else{ESP_LOGI(TAG,"CH340 verbunden");led_usb_attached=ms();xQueueReset(rx_queue);gate.reset();recovery.begin(ms());stop_sent=false;}}
  }
  now=ms();
  if(active_ip&&!roam.waiting&&bl::elapsed(now,last_bind)>=1000){last_bind=now;if(tcp<0){tcp=bind_socket(SOCK_STREAM,TCP_PORT);if(tcp<0)ESP_LOGW(TAG,"TCP 5000 bind/listen fehlgeschlagen; neuer Versuch");else ESP_LOGI(TAG,"TCP 5000 lauscht");}if(udp<0){udp=bind_socket(SOCK_DGRAM,UDP_PORT);if(udp<0)ESP_LOGW(TAG,"UDP 5001 bind fehlgeschlagen; neuer Versuch");}}
  if(usb&&!usb_error.load()){
    if(gate.authenticated&&gate.fault(ms()))fault("Watchdog");
    serial_rx(ms());
    now=ms();
    if(gate.authenticated&&gate.fault(now))fault("Watchdog");
    now=ms();
    // Recover the serial session without resetting the idle counter on every retry.
    if(client<0&&!usb_error.load()){
     if(!recovery.active&&!gate.can_accept(now)){gate.reset();rx.len=0;xQueueReset(rx_queue);stop_sent=false;}
     auto action=recovery.next(now,true,false,gate.can_accept(now),gate.have,gate.fresh(now),gate.last_idle);
     if(action==bl::RecoveryAction::Synchronize){
      // The old session already attempted STOP. CONNECT restores streaming; STOP confirms the requested state.
      stop_sent=serial_send(bl::CONNECT)&&serial_send(bl::STOP);
      ESP_LOGI(TAG,"USB Stillstandssynchronisierung");
     }else if(action==bl::RecoveryAction::Stop){
      stop_sent=serial_send(bl::STOP);
     }else if(action==bl::RecoveryAction::Reopen){
      ESP_LOGW(TAG,"USB Wiederherstellung: keine Stillstandsfreigabe, CH340 neu oeffnen");
      // Best effort only; never grant READY until new, valid idle frames arrive.
      serial_send(bl::STOP);
      gate.reset();usb_error=true;close_usb(ms());
     }
    }
  }
  if(active_ip&&!roam.waiting){discovery(ms());accept_client(ms());}
  // The TCP socket and USB safety checks keep running even during the short
  // WLAN wait. A real TCP failure still calls fault() immediately.
  if(client>=0)network_rx(ms());
  now=ms();
  if(restart_policy.tick(now,usb!=nullptr,client>=0,usb&&!usb_error.load()&&gate.can_accept(now))){
   // Best effort STOP only; reboot is not proof of tester shutdown.
   if(usb&&!usb_error.load())serial_send(bl::STOP);
   ESP_LOGW(TAG,"Recovery timeout: one guarded ESP32 restart");
   esp_restart();
  }
  update_status_led(ms());
  vTaskDelay(pdMS_TO_TICKS(20));
 }
}
