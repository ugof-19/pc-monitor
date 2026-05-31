#include "network.h"
#include "config.h"
#include <HTTPClient.h>
#include <ArduinoJson.h>

bool connectWiFi() {
    WiFi.mode(WIFI_STA);
    WiFi.begin(WIFI_SSID, WIFI_PASSWORD);

    unsigned long start = millis();
    while (WiFi.status() != WL_CONNECTED) {
        if (millis() - start > 30000) {
            return false;
        }
        delay(500);
    }
    return true;
}

bool fetchStatus(float& cpu, float& memory, float& gpu, float& disk) {
    HTTPClient http;
    char url[128];
    sprintf(url, "http://%s:%d/api/status", SERVER_HOST, SERVER_PORT);

    http.begin(url);
    http.setTimeout(10000);

    int httpCode = http.GET();
    if (httpCode != HTTP_CODE_OK) {
        http.end();
        return false;
    }

    String payload = http.getString();
    http.end();

    StaticJsonDocument<256> doc;
    DeserializationError error = deserializeJson(doc, payload);
    if (error) {
        return false;
    }

    cpu = doc["cpu"];
    memory = doc["memory"];
    gpu = doc["gpu"];
    disk = doc["disk"];

    return true;
}