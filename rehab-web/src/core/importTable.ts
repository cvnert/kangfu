/** RFC4180 quoting (including embedded newlines); tab-separated TXT is also accepted. */
export function parseTable(text: string): string[][] {
  text = text.replace(/^\uFEFF/, "");
  const first = text.split(/\r?\n/)[0] || "";
  const delimiter = first.includes("\t")
    ? "\t"
    : first.includes(",")
      ? ","
      : first.includes("，")
        ? "，"
        : " ";
  const rows: string[][] = [];
  let row: string[] = [],
    field = "",
    quoted = false;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (c === '"') {
      if (quoted && text[i + 1] === '"') {
        field += '"';
        i++;
      } else quoted = !quoted;
    } else if (!quoted && (c === delimiter || c === "\n" || c === "\r")) {
      if (c === "\r" && text[i + 1] === "\n") i++;
      if (delimiter === " " && c === " " && !field) continue;
      row.push(field.trim());
      field = "";
      if (c !== delimiter) {
        if (row.some(Boolean)) rows.push(row);
        row = [];
      }
    } else field += c;
  }
  if (quoted) throw new Error("引号未闭合，请检查文件内容");
  row.push(field.trim());
  if (row.some(Boolean)) rows.push(row);
  if (rows.length > 2001) throw new Error("单次最多导入 2000 行，请分批上传");
  return rows;
}
export async function decodeFile(file: File) {
  if (file.size > 2 * 1024 * 1024) throw new Error("文件不能超过 2MB");
  const buffer = await file.arrayBuffer(),
    bytes = new Uint8Array(buffer);
  if (bytes[0] === 0x50 && bytes[1] === 0x4b)
    throw new Error("请将 Excel 文件另存为 CSV 或制表符 TXT 后上传");
  if (bytes[0] === 0xff && bytes[1] === 0xfe)
    return new TextDecoder("utf-16le").decode(buffer);
  try {
    return new TextDecoder("utf-8", { fatal: true }).decode(buffer);
  } catch {
    return new TextDecoder("gb18030", { fatal: true }).decode(buffer);
  }
}
export const caseFields = [
  ["title", "病例名称", "病例名", "题目"],
  ["rehabType", "康复类型", "类型"],
  ["disease", "病种", "疾病"],
  ["difficulty", "难度"],
  ["patientName", "患者姓名", "姓名", "患者"],
  ["sex", "性别"],
  ["age", "年龄"],
  ["occupation", "职业"],
  ["chief", "主诉"],
  ["present", "现病史", "病史"],
  ["past", "既往史"],
  ["exam", "体格检查", "查体"],
  ["diagnosis", "诊断"],
  ["assessment", "康复评定", "评定要点"],
  ["goalShort", "近期目标", "短期目标", "治疗目标"],
  ["goalLong", "远期目标", "长期目标"],
  ["education", "宣教要点", "宣教"],
  ["tags", "标签"],
] as const;
export function detectColumns(
  head: string[],
  fields: readonly (readonly string[])[],
) {
  return Object.fromEntries(
    fields.map(([key, ...names]) => [
      key,
      head.findIndex((h) =>
        [key!, ...names]
          .map((n) => n.toLowerCase())
          .includes(h.trim().toLowerCase()),
      ),
    ]),
  );
}
