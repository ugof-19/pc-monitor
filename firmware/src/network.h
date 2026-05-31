#ifndef NETWORK_H
#define NETWORK_H

#include <WiFi.h>

bool connectWiFi();
bool fetchStatus(float& cpu, float& memory, float& gpu, float& disk);

#endif