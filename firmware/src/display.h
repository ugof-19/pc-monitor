#ifndef DISPLAY_H
#define DISPLAY_H

#include <GxEPD2.h>

void initDisplay();
void drawLayout(float cpu, float memory, float gpu, float disk, uint8_t layout);
void drawGridLayout(float cpu, float memory, float gpu, float disk);
void drawListLayout(float cpu, float memory, float gpu, float disk);
void drawTwoRowLayout(float cpu, float memory, float gpu, float disk);
void drawProgressBar(int x, int y, int width, float percentage);

#endif