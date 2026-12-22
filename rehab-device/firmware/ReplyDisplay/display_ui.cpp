#include "display_ui.h"
#include <U8g2lib.h>
#include <Arduino_GFX_Library.h>
#include <Wire.h>
#include <vector>

namespace {
Arduino_ESP32QSPI bus(12, 38, 4, 5, 6, 7);
Arduino_CO5300 panel(&bus, 39, 0, 480, 480, 0, 0, 0, 0);
Arduino_Canvas canvas(480, 480, &panel);
constexpr uint16_t BG = 0x0842, FG = 0xEF7D, ACCENT = 0x4F57, MUTED = 0x94D3;
constexpr int LINES_PER_PAGE = 7;
std::vector<String> lines;
String message;
String state = "ready";
int pageIndex = 0;

void textAt(int x, int y, const String &text, uint16_t color, int size = 1) {
  canvas.setTextColor(color);
  canvas.setTextSize(size);
  canvas.setCursor(x, y);
  canvas.print(text);
}

String stateLabel() {
  if (state == "listening") return "正在聆听";
  if (state == "thinking") return "正在思考";
  if (state == "speaking") return "正在播放";
  if (state == "error") return "请查看电脑";
  return "USB 已就绪";
}

void render() {
  canvas.fillScreen(BG);
  textAt(32, 58, "康复实训", ACCENT, 2);
  textAt(340, 52, stateLabel(), MUTED);
  canvas.drawFastHLine(32, 82, 416, 0x2946);
  if (message.isEmpty()) {
    textAt(48, 183, "等待电脑发送文字", FG, 2);
    textAt(48, 235, "中文回复将在这里显示", MUTED);
    textAt(48, 267, "请打开电脑上的调试页面", MUTED);
  } else {
    int start = pageIndex * LINES_PER_PAGE;
    for (int row = 0; row < LINES_PER_PAGE && start + row < (int)lines.size(); ++row)
      textAt(32, 132 + row * 42, lines[start + row], FG, 2);
  }
  canvas.drawFastHLine(32, 414, 416, 0x2946);
  textAt(36, 445, totalPages() > 1 ? "按侧键翻页 / 电脑可前后翻页" : "电脑输入 · 板子显示", MUTED);
  textAt(375, 445, String(pageIndex + 1) + "/" + String(totalPages()), ACCENT);
  canvas.flush();
}

void wrap(const String &text) {
  lines.clear();
  String line;
  int width = 0;
  for (size_t i = 0; i < text.length();) {
    uint8_t c = text[i];
    if (c == '\r') { ++i; continue; }
    if (c == '\n') { lines.push_back(line); line = ""; width = 0; ++i; continue; }
    int bytes = c < 0x80 ? 1 : ((c & 0xE0) == 0xC0 ? 2 : ((c & 0xF0) == 0xE0 ? 3 : 4));
    String glyph = c == '\t' ? " " : text.substring(i, i + bytes);
    int step = c < 0x80 ? 16 : 32;
    if (width + step > 416) { lines.push_back(line); line = ""; width = 0; }
    line += glyph;
    width += step;
    i += bytes;
  }
  if (!line.isEmpty() || lines.empty()) lines.push_back(line);
}
} // namespace

bool beginDisplay() {
  Wire.begin(15, 14);
  if (!psramFound() || !canvas.begin()) return false;
  // Retain the working orientation from the user's HelloESP32 sketch.
  bus.writeC8D8(0x36, 0xA0);
  panel.setBrightness(128);
  canvas.setFont(u8g2_font_wqy16_t_gb2312);
  canvas.setUTF8Print(true);
  canvas.setTextWrap(false);
  render();
  return true;
}

void showText(const String &text) { message = text; pageIndex = 0; wrap(text); render(); }
void showState(const String &value) { state = value; render(); }
bool showPage(int page) {
  if (page < 0 || page >= totalPages()) return false;
  pageIndex = page;
  render();
  return true;
}
void nextPage() { showPage((pageIndex + 1) % totalPages()); }
int currentPage() { return pageIndex; }
int totalPages() { return max(1, ((int)lines.size() + LINES_PER_PAGE - 1) / LINES_PER_PAGE); }
const String &currentText() { return message; }
const String &currentState() { return state; }
uint32_t currentTextHash() {
  uint32_t hash = 2166136261u;
  for (size_t i = 0; i < message.length(); ++i) hash = (hash ^ (uint8_t)message[i]) * 16777619u;
  return hash;
}
uint16_t *screenPixels() { return canvas.getFramebuffer(); }
