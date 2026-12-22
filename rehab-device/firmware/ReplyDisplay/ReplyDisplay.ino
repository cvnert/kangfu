#include <Arduino.h>
#include <ArduinoJson.h>
#include "display_ui.h"

constexpr size_t MAX_LINE = 24576;
constexpr size_t MAX_TEXT = 6000;
String input;
bool dropping = false;
bool displayReady = false;
unsigned long lastByte = 0;

void reply(const String &id, const char *error = nullptr) {
  JsonDocument doc;
  doc["v"] = 1;
  doc["id"] = id;
  doc["ok"] = error == nullptr;
  doc["firmware"] = "rehab-display-1.0";
  if (error) doc["error"]["code"] = error;
  doc["display_ready"] = displayReady;
  doc["page"] = currentPage();
  doc["pages"] = totalPages();
  doc["text_bytes"] = currentText().length();
  doc["text_hash"] = currentTextHash();
  doc["state"] = currentState();
  serializeJson(doc, Serial);
  Serial.println();
}

bool validText(const String &text) {
  String trimmed = text;
  trimmed.trim();
  if (trimmed.isEmpty() || text.length() > MAX_TEXT) return false;
  for (size_t i = 0; i < text.length(); ++i) {
    uint8_t c = text[i];
    if (c < 32 && c != '\n' && c != '\r' && c != '\t') return false;
  }
  return true;
}

void capture(const String &id) {
  JsonDocument header;
  header["v"] = 1; header["id"] = id; header["ok"] = true;
  header["type"] = "framebuffer"; header["width"] = 480; header["height"] = 480;
  header["bytes"] = 480 * 480 * 2; header["format"] = "RGB565_LE";
  serializeJson(header, Serial); Serial.println();
  const uint8_t *pixels = (const uint8_t *)screenPixels();
  size_t position = 0;
  unsigned long progress = millis();
  while (position < 480 * 480 * 2 && Serial && millis() - progress < 5000) {
    size_t written = Serial.write(pixels + position, min((size_t)1024, 480 * 480 * 2 - position));
    if (written) { position += written; progress = millis(); }
    delay(1);
  }
}

void handle(const String &line) {
  JsonDocument doc;
  if (deserializeJson(doc, line)) { reply("", "invalid_json"); return; }
  String id = doc["id"] | "";
  String kind = doc["type"] | "";
  if (doc["v"] != 1 || id.isEmpty() || id.length() > 48) { reply(id, "invalid_request"); return; }
  if (!displayReady) { reply(id, "display_unavailable"); return; }
  if (kind == "ping") { reply(id); return; }
  if (kind == "capture") { capture(id); return; }
  if (kind == "display") {
    if (!doc["text"].is<String>() || !validText(doc["text"].as<String>())) { reply(id, "invalid_text"); return; }
    showText(doc["text"].as<String>());
  } else if (kind == "page") {
    if (!doc["page"].is<int>() || !showPage(doc["page"].as<int>())) { reply(id, "invalid_page"); return; }
  } else if (kind == "clear") {
    showText("");
  } else if (kind == "status") {
    String state = doc["state"] | "";
    if (state != "ready" && state != "listening" && state != "thinking" && state != "speaking" && state != "error") {
      reply(id, "invalid_state"); return;
    }
    showState(state);
  } else { reply(id, "unknown_command"); return; }
  reply(id);
}

void readCommands() {
  int budget = 2048;
  while (Serial.available() && budget-- > 0) {
    char c = Serial.read(); lastByte = millis();
    if (c == '\n') {
      if (dropping) reply("", "frame_too_large");
      else if (!input.isEmpty()) handle(input);
      input = ""; dropping = false;
    } else if (!dropping) {
      if (input.length() >= MAX_LINE) { input = ""; dropping = true; }
      else input += c;
    }
  }
  if ((!input.isEmpty() || dropping) && millis() - lastByte > 5000) {
    input = ""; dropping = false; reply("", "frame_timeout");
  }
}

void pollButton() {
  static bool previous = HIGH, stable = HIGH;
  static unsigned long changed = 0;
  bool pressed = digitalRead(18);
  if (pressed != previous) { changed = millis(); previous = pressed; }
  if (millis() - changed > 40 && stable != pressed) {
    stable = pressed;
    if (stable == LOW && displayReady) nextPage();
  }
}

void setup() {
  Serial.setRxBufferSize(32768);
  Serial.setTxBufferSize(8192);
  Serial.begin(115200);
  pinMode(18, INPUT_PULLUP);
  input.reserve(MAX_LINE);
  displayReady = beginDisplay();
  reply("boot", displayReady ? nullptr : "display_init_failed");
}

void loop() { readCommands(); pollButton(); delay(2); }
