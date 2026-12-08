#pragma once
#include <atomic>
#include <cstring>
#include "esp_log.h"
#include "esp_wifi.h"
#include "esp_event.h"
#include "esp_netif.h"
#include "esp_eth.h"
#include "esp_eth_mac_spi.h"
#include "esp_eth_phy.h"
#include "esp_eth_netif_glue.h"
#include "driver/spi_master.h"
#include "driver/gpio.h"
#include "esp_mac.h"
#include "network_policy.hpp"
namespace bl {
static constexpr const char* NET_TAG="BatteryLabNet";
static constexpr NetworkMode network_mode=static_cast<NetworkMode>(CONFIG_BL_NETWORK_MODE);
static std::atomic<uint32_t> wifi_ip{0},eth_ip{0};
static std::atomic<bool> wifi_lost{false},eth_lost{false},wifi_enabled{false};
static esp_netif_t *wifi_netif=nullptr,*eth_netif=nullptr;
#if CONFIG_BL_WAVESHARE
static esp_eth_handle_t eth_handle=nullptr;
#endif
static bool wifi_initialized=false;
static uint32_t eth_missing_since=0;
static bool eth_seen=false;
inline void network_event(void*,esp_event_base_t base,int32_t id,void* data){
 if(base==WIFI_EVENT && id==WIFI_EVENT_STA_START && wifi_enabled.load()) esp_wifi_connect();
 if(base==WIFI_EVENT && (id==WIFI_EVENT_STA_DISCONNECTED||id==WIFI_EVENT_STA_STOP)){
  wifi_ip=0;wifi_lost=true;
  if(id==WIFI_EVENT_STA_DISCONNECTED&&wifi_enabled.load()) esp_wifi_connect();
 }
 if(base==ETH_EVENT && (id==ETHERNET_EVENT_DISCONNECTED||id==ETHERNET_EVENT_STOP)){eth_ip=0;eth_lost=true;}
 if(base==IP_EVENT && id==IP_EVENT_STA_LOST_IP){wifi_ip=0;wifi_lost=true;}
 if(base==IP_EVENT && (id==IP_EVENT_STA_GOT_IP||id==IP_EVENT_ETH_GOT_IP)){
  auto* ip=static_cast<ip_event_got_ip_t*>(data);
  if(id==IP_EVENT_STA_GOT_IP&&wifi_enabled.load()&&ip->esp_netif==wifi_netif){wifi_ip=ip->ip_info.ip.addr;ESP_LOGI(NET_TAG,"WLAN IP: " IPSTR,IP2STR(&ip->ip_info.ip));}
  if(id==IP_EVENT_ETH_GOT_IP&&ip->esp_netif==eth_netif){eth_ip=ip->ip_info.ip.addr;ESP_LOGI(NET_TAG,"LAN IP: " IPSTR,IP2STR(&ip->ip_info.ip));}
 }
}
inline esp_err_t init_wifi(){
 wifi_netif=esp_netif_create_default_wifi_sta();if(!wifi_netif)return ESP_FAIL;
 wifi_init_config_t cfg=WIFI_INIT_CONFIG_DEFAULT();esp_err_t e=esp_wifi_init(&cfg);if(e!=ESP_OK)return e;
 if((e=esp_wifi_set_storage(WIFI_STORAGE_RAM))!=ESP_OK)return e;
 wifi_config_t wc{};memcpy(wc.sta.ssid,CONFIG_BL_WIFI_SSID,strlen(CONFIG_BL_WIFI_SSID));memcpy(wc.sta.password,CONFIG_BL_WIFI_PASSWORD,strlen(CONFIG_BL_WIFI_PASSWORD));wc.sta.threshold.authmode=WIFI_AUTH_WPA2_PSK;
 if((e=esp_wifi_set_mode(WIFI_MODE_STA))!=ESP_OK)return e;
 if((e=esp_wifi_set_config(WIFI_IF_STA,&wc))!=ESP_OK)return e;
 wifi_initialized=true;return ESP_OK;
}
inline esp_err_t init_ethernet(){
#if CONFIG_BL_WAVESHARE
 // Manufacturer pin assignment for ESP32-S3-POE-ETH-8DI-8DO (SKU 32108).
 // Only this board profile may drive these pins. No DI/DO or SD configuration.
 esp_err_t e=gpio_install_isr_service(0);if(e!=ESP_OK&&e!=ESP_ERR_INVALID_STATE)return e;
 spi_bus_config_t bus{};bus.mosi_io_num=13;bus.miso_io_num=14;bus.sclk_io_num=15;bus.quadwp_io_num=-1;bus.quadhd_io_num=-1;bus.data4_io_num=-1;bus.data5_io_num=-1;bus.data6_io_num=-1;bus.data7_io_num=-1;
 if((e=spi_bus_initialize(SPI2_HOST,&bus,SPI_DMA_CH_AUTO))!=ESP_OK)return e;
 spi_device_interface_config_t dev{};dev.mode=0;dev.clock_speed_hz=20*1000*1000;dev.spics_io_num=16;dev.queue_size=20;
 eth_w5500_config_t w=ETH_W5500_DEFAULT_CONFIG(SPI2_HOST,&dev);w.int_gpio_num=12;
 eth_mac_config_t mc=ETH_MAC_DEFAULT_CONFIG();mc.rx_task_stack_size=4096;
 eth_phy_config_t pc=ETH_PHY_DEFAULT_CONFIG();pc.phy_addr=0;pc.reset_gpio_num=39;
 esp_eth_mac_t* mac=esp_eth_mac_new_w5500(&w,&mc);if(!mac)return ESP_FAIL;
 esp_eth_phy_t* phy=esp_eth_phy_new_w5500(&pc);if(!phy){mac->del(mac);return ESP_FAIL;}
 esp_eth_config_t cfg=ETH_DEFAULT_CONFIG(mac,phy);
 if((e=esp_eth_driver_install(&cfg,&eth_handle))!=ESP_OK){phy->del(phy);mac->del(mac);return e;}
 uint8_t addr[6];if((e=esp_read_mac(addr,ESP_MAC_ETH))!=ESP_OK)return e;
 if((e=esp_eth_ioctl(eth_handle,ETH_CMD_S_MAC_ADDR,addr))!=ESP_OK)return e;
 esp_netif_config_t nc=ESP_NETIF_DEFAULT_ETH();eth_netif=esp_netif_new(&nc);if(!eth_netif)return ESP_FAIL;
 auto glue=esp_eth_new_netif_glue(eth_handle);if(!glue)return ESP_FAIL;
 if((e=esp_netif_attach(eth_netif,glue))!=ESP_OK)return e;
 return esp_eth_start(eth_handle);
#else
 return ESP_ERR_NOT_SUPPORTED;
#endif
}
inline void start_network(uint32_t now){
 eth_missing_since=now;
 ESP_ERROR_CHECK(esp_event_handler_register(WIFI_EVENT,ESP_EVENT_ANY_ID,network_event,nullptr));
 ESP_ERROR_CHECK(esp_event_handler_register(IP_EVENT,ESP_EVENT_ANY_ID,network_event,nullptr));
 ESP_ERROR_CHECK(esp_event_handler_register(ETH_EVENT,ESP_EVENT_ANY_ID,network_event,nullptr));
 if(network_mode!=NetworkMode::Ethernet){auto e=init_wifi();if(e!=ESP_OK)ESP_LOGE(NET_TAG,"WLAN init: %s",esp_err_to_name(e));}
 if(network_mode!=NetworkMode::Wifi){auto e=init_ethernet();if(e!=ESP_OK)ESP_LOGE(NET_TAG,"W5500 init: %s",esp_err_to_name(e));}
}
inline void manage_wifi(uint32_t now){
 const bool eth=eth_ip.load()!=0;
 if(eth)eth_missing_since=now;
 else if(eth_seen)eth_missing_since=now;
 eth_seen=eth;
 if(!wifi_initialized)return;
 bool want=want_wifi(network_mode,eth,now-eth_missing_since);
 if(want==wifi_enabled.load())return;
 wifi_enabled=want;
 if(want){auto e=esp_wifi_start();if(e!=ESP_OK){wifi_enabled=false;ESP_LOGE(NET_TAG,"WLAN start: %s",esp_err_to_name(e));}else esp_wifi_set_ps(WIFI_PS_NONE);}
 else {wifi_ip=0;wifi_lost=true;esp_wifi_disconnect();auto e=esp_wifi_stop();if(e!=ESP_OK)ESP_LOGW(NET_TAG,"WLAN stop: %s",esp_err_to_name(e));}
}
inline NetworkLink current_link(){return preferred_link(network_mode,wifi_ip.load()!=0,eth_ip.load()!=0);}
inline uint32_t link_ip(NetworkLink l){return l==NetworkLink::Ethernet?eth_ip.load():l==NetworkLink::Wifi?wifi_ip.load():0;}
inline esp_netif_t* link_netif(NetworkLink l){return l==NetworkLink::Ethernet?eth_netif:l==NetworkLink::Wifi?wifi_netif:nullptr;}
}
