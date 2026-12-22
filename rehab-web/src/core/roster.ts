export interface RosterRow {
  sid: string;
  name: string;
  sex: string;
  className: string;
  error: string;
}
function split(line: string, delimiter: string): string[] {
  const fields: string[] = [];
  let field = "",
    quoted = false;
  for (let i = 0; i < line.length; i++) {
    const c = line[i];
    if (c === '"') {
      if (quoted && line[i + 1] === '"') {
        field += '"';
        i++;
      } else quoted = !quoted;
    } else if (c === delimiter && !quoted) {
      fields.push(field.trim());
      field = "";
    } else field += c;
  }
  fields.push(field.trim());
  return fields;
}
export function parseRoster(text: string): RosterRow[] {
  const lines = text
    .replace(/^\uFEFF/, "")
    .split(/\r?\n/)
    .filter((x) => x.trim());
  if (lines.length < 2) throw new Error("文件须包含表头和至少一名学生");
  const delimiter = lines[0]!.includes("\t")
    ? "\t"
    : lines[0]!.includes(",")
      ? ","
      : /\s{2,}/.test(lines[0]!)
        ? "  "
        : " ";
  const heads = split(lines[0]!, delimiter);
  const find = (names: string[]) =>
    heads.findIndex((h) => names.includes(h.toLowerCase()));
  const sid = find(["学号", "sid", "student_id"]),
    name = find(["姓名", "name"]),
    sex = find(["性别", "sex", "gender"]),
    cls = find(["班级", "class"]);
  if (sid < 0 || name < 0)
    throw new Error("表头必须包含“学号”和“姓名”，建议用制表符或逗号分隔");
  const seen = new Set<string>();
  return lines.slice(1).map((line) => {
    const cells = split(line, delimiter);
    const row = {
      sid: cells[sid] || "",
      name: cells[name] || "",
      sex: cells[sex] || "未知",
      className: cells[cls] || "",
      error: "",
    };
    row.error =
      !row.sid || !row.name
        ? "学号和姓名不能为空"
        : seen.has(row.sid)
          ? "文件内学号重复"
          : "";
    seen.add(row.sid);
    return row;
  });
}
