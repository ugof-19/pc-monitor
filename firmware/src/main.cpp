#include <Arduino.h>
#include "config.h"
#include "network.h"
#include "display.h"

void setup() {
    Serial.begin(115200);
    Serial.println("PC Monitor E-ink starting...");

    initDisplay();

    float cpu = 0, memory = 0, gpu = 0, disk = 0;

    if (!connectWiFi()) {
        Serial.println("WiFi connection failed, retrying...");
    }

    if (fetchStatus(cpu, memory, gpu, disk)) {
        Serial.printf("Data: CPU=%.1f%% MEM=%.1f%% GPU=%.1f%% DISK=%.1f%%\n",
                      cpu, memory, gpu, disk);
        drawLayout(cpu, memory, gpu, disk, 0); // Default to grid layout
    } else {
        Serial.println("Failed to fetch status");
    }

    Serial.println("Entering deep sleep...");
    esp_sleep_enable_timer_wakeup(REFRESH_INTERVAL * 1000000ULL);
    esp_deep_sleep_start();
}

void loop() {
    // Never reached due to deep sleep
}