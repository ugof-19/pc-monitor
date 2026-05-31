#include "display.h"
#include "config.h"
#include <Fonts/FreeMono12pt7b.h>
#include <Fonts/FreeMono9pt7b.h>

GxEPD2<GxEPD2::GDEH029A1> display(GxEPD2::GDEH029A1(/*CS=*/5, /*DC=*/22, /*RST=*/21, /*BUSY=*/19));

void initDisplay() {
    display.init();
    display.setRotation(1);
}

void drawProgressBar(int x, int y, int width, float percentage) {
    int barHeight = 4;
    int filled = (int)(width * percentage / 100.0f);

    display.fillRect(x, y, width, barHeight, GxEPD_BLACK);
    display.fillRect(x, y, filled, barHeight, GxEPD_WHITE);
    display.fillRect(x + filled, y, width - filled, barHeight, GxEPD_BLACK);
}

void drawProgressBar(int x, int y, int width, int barHeight, float percentage) {
    int filled = (int)(width * percentage / 100.0f);

    display.fillRect(x, y, width, barHeight, GxEPD_BLACK);
    display.fillRect(x, y, filled, barHeight, GxEPD_WHITE);
    display.fillRect(x + filled, y, width - filled, barHeight, GxEPD_BLACK);
}

void drawMetric(const char* label, float value, int x, int y, int width) {
    display.setFont(&FreeMono12pt7b);
    display.setCursor(x, y);
    display.print(label);
    display.print(" ");
    display.print(value, 1);
    display.print("%");

    drawProgressBar(x, y + 5, width, 3, value);
}

void drawGridLayout(float cpu, float memory, float gpu, float disk) {
    int cellW = 140;
    int cellH = 55;

    display.setFont(&FreeMono9pt7b);

    // CPU - top left
    display.setCursor(5, 20);
    display.print("CPU");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(5, 40);
    display.print(cpu, 1);
    display.print("%");
    drawProgressBar(5, 45, cellW - 10, 4, cpu);

    // Memory - top right
    display.setFont(&FreeMono9pt7b);
    display.setCursor(cellW + 5, 20);
    display.print("MEM");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(cellW + 5, 40);
    display.print(memory, 1);
    display.print("%");
    drawProgressBar(cellW + 5, 45, cellW - 10, 4, memory);

    // GPU - bottom left
    display.setFont(&FreeMono9pt7b);
    display.setCursor(5, cellH + 20);
    display.print("GPU");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(5, cellH + 40);
    display.print(gpu, 1);
    display.print("%");
    drawProgressBar(5, cellH + 45, cellW - 10, 4, gpu);

    // Disk - bottom right
    display.setFont(&FreeMono9pt7b);
    display.setCursor(cellW + 5, cellH + 20);
    display.print("DISK");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(cellW + 5, cellH + 40);
    display.print(disk, 1);
    display.print("%");
    drawProgressBar(cellW + 5, cellH + 45, cellW - 10, 4, disk);
}

void drawListLayout(float cpu, float memory, float gpu, float disk) {
    int rowH = 30;
    display.setFont(&FreeMono9pt7b);

    // CPU
    display.setCursor(5, 15);
    display.print("CPU");
    display.setCursor(50, 15);
    display.print(cpu, 1);
    display.print("%");
    drawProgressBar(120, 10, 165, 4, cpu);

    // Memory
    display.setCursor(5, 15 + rowH);
    display.print("MEM");
    display.setCursor(50, 15 + rowH);
    display.print(memory, 1);
    display.print("%");
    drawProgressBar(120, 10 + rowH, 165, 4, memory);

    // GPU
    display.setCursor(5, 15 + rowH * 2);
    display.print("GPU");
    display.setCursor(50, 15 + rowH * 2);
    display.print(gpu, 1);
    display.print("%");
    drawProgressBar(120, 10 + rowH * 2, 165, 4, gpu);

    // Disk
    display.setCursor(5, 15 + rowH * 3);
    display.print("DISK");
    display.setCursor(50, 15 + rowH * 3);
    display.print(disk, 1);
    display.print("%");
    drawProgressBar(120, 10 + rowH * 3, 165, 4, disk);
}

void drawTwoRowLayout(float cpu, float memory, float gpu, float disk) {
    int colW = 145;

    // Top row
    display.setFont(&FreeMono9pt7b);
    display.setCursor(5, 20);
    display.print("CPU");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(5, 40);
    display.print(cpu, 1);
    display.print("%");
    drawProgressBar(5, 48, colW - 15, 4, cpu);

    display.setFont(&FreeMono9pt7b);
    display.setCursor(colW, 20);
    display.print("MEM");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(colW, 40);
    display.print(memory, 1);
    display.print("%");
    drawProgressBar(colW, 48, colW - 15, 4, memory);

    // Separator
    display.drawLine(0, 64, 295, 64, GxEPD_BLACK);

    // Bottom row
    display.setFont(&FreeMono9pt7b);
    display.setCursor(5, 84);
    display.print("GPU");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(5, 104);
    display.print(gpu, 1);
    display.print("%");
    drawProgressBar(5, 112, colW - 15, 4, gpu);

    display.setFont(&FreeMono9pt7b);
    display.setCursor(colW, 84);
    display.print("DISK");
    display.setFont(&FreeMono12pt7b);
    display.setCursor(colW, 104);
    display.print(disk, 1);
    display.print("%");
    drawProgressBar(colW, 112, colW - 15, 4, disk);
}

void drawLayout(float cpu, float memory, float gpu, float disk, uint8_t layout) {
    display.fillScreen(GxEPD_WHITE);

    switch (layout) {
        case 0:
            drawGridLayout(cpu, memory, gpu, disk);
            break;
        case 1:
            drawListLayout(cpu, memory, gpu, disk);
            break;
        case 2:
            drawTwoRowLayout(cpu, memory, gpu, disk);
            break;
        default:
            drawGridLayout(cpu, memory, gpu, disk);
    }

    display.display();
}