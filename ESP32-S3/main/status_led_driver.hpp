#pragma once
#include <atomic>
#include "esp_log.h"
#include "esp_timer.h"
#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "led_strip.h"
#include "status_led.hpp"
namespace bl {
// Single producer (bridge loop), separate low-priority LED task.
static std::atomic<LedState> status_led_state{LedState::Connecting};
static std::atomic<uint32_t> status_led_update{0};
static std::atomic<bool> status_led_published{false};
inline uint32_t led_ms(){return uint32_t(esp_timer_get_time()/1000);}
inline void publish_led(LedState s){
 status_led_state.store(s);status_led_update.store(led_ms());status_led_published.store(true);
}
inline void status_led_task(void*){
 led_strip_config_t lc{};lc.strip_gpio_num=CONFIG_BL_RGB_GPIO;lc.max_leds=1;
 lc.led_pixel_format=LED_PIXEL_FORMAT_GRB;
#if CONFIG_BL_RGB_ORDER_RGB
 constexpr bool rgb_order=true;
#else
 constexpr bool rgb_order=false;
#endif
 lc.led_model=LED_MODEL_WS2812;
 led_strip_rmt_config_t rc{};rc.clk_src=RMT_CLK_SRC_DEFAULT;rc.resolution_hz=10000000;rc.mem_block_symbols=48;
 led_strip_handle_t strip=nullptr;
 if(led_strip_new_rmt_device(&lc,&rc,&strip)!=ESP_OK){ESP_LOGW("BatteryLabLED","RGB-LED nicht initialisierbar");vTaskDelete(nullptr);return;}
 LedState previous=LedState::Connecting;uint32_t changed=led_ms();
 RGB last{255,255,255};
 while(true){
  uint32_t now=led_ms();LedState s=status_led_state.load();
  if(status_led_published.load() && uint32_t(now-status_led_update.load())>3000) s=LedState::NoTester;
  if(s!=previous){previous=s;changed=now;}
  RGB c=led_color(s,now-changed);
  if(c.r!=last.r||c.g!=last.g||c.b!=last.b){
   RGB wire=driver_color(c,rgb_order);
   if(led_strip_set_pixel(strip,0,wire.r,wire.g,wire.b)!=ESP_OK||led_strip_refresh(strip)!=ESP_OK){
    ESP_LOGW("BatteryLabLED","RGB-Ausgabe fehlgeschlagen");led_strip_del(strip);vTaskDelete(nullptr);return;
   }
   last=c;
  }
  vTaskDelay(pdMS_TO_TICKS(40));
 }
}
inline void start_status_led(){
 if(CONFIG_BL_RGB_GPIO!=38&&CONFIG_BL_RGB_GPIO!=48){ESP_LOGI("BatteryLabLED","RGB-Anzeige deaktiviert");return;}
 if(xTaskCreate(status_led_task,"rgb-status",3072,nullptr,2,nullptr)!=pdPASS)ESP_LOGW("BatteryLabLED","RGB-Task konnte nicht starten");
}
}
