export function number(value: unknown): number | null {
  if (value === null || value === undefined || value === "") return null;
  const n = Number(value);
  return Number.isFinite(n) ? n : null;
}
export const score = (v: unknown) =>
  number(v) === null ? "—" : Number(number(v)!.toFixed(1)).toString();
export const mean = (values: unknown[]) => {
  const n = values.map(number).filter((x): x is number => x !== null);
  return n.length ? n.reduce((a, b) => a + b, 0) / n.length : null;
};
export const clone = <T>(value: T): T => JSON.parse(JSON.stringify(value)) as T;
export function localId(prefix: string) {
  const bytes = crypto.getRandomValues(new Uint8Array(12));
  return (
    prefix +
    "_" +
    Array.from(bytes, (x) => x.toString(16).padStart(2, "0")).join("")
  );
}
export function date(value?: string | null) {
  if (!value) return "暂无记录";
  const d = new Date(value);
  return Number.isNaN(d.getTime())
    ? "暂无记录"
    : new Intl.DateTimeFormat("zh-CN", {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        hour12: false,
      }).format(d);
}
export function duration(s: number) {
  return `${Math.floor(s / 60)}分${s % 60}秒`;
}
export function download(
  name: string,
  body: string,
  type = "text/plain;charset=utf-8",
) {
  const url = URL.createObjectURL(new Blob(["\uFEFF", body], { type }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
export function csv(name: string, rows: unknown[][]) {
  download(
    name,
    rows
      .map((row) =>
        row
          .map((v) => {
            let text = String(v ?? "");
            if (/^[=+@-]/.test(text)) text = "'" + text;
            return '"' + text.replaceAll('"', '""') + '"';
          })
          .join(","),
      )
      .join("\r\n"),
    "text/csv;charset=utf-8",
  );
}
