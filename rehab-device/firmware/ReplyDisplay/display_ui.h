#pragma once
#include <Arduino.h>

bool beginDisplay();
void showText(const String &text);
void showState(const String &state);
bool showPage(int page);
void nextPage();
int currentPage();
int totalPages();
const String &currentText();
const String &currentState();
uint32_t currentTextHash();
uint16_t *screenPixels();
