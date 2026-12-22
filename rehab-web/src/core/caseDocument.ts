export async function readCaseDocument(file: File): Promise<string> {
  if (file.size > 5 * 1024 * 1024)
    throw new Error("请选择不超过 5 MB 的 Word 文档");
  const { unzipSync, strFromU8 } = await import("fflate");
  const path = "word/document.xml";
  const bytes = new Uint8Array(await file.arrayBuffer());
  let xml: Uint8Array | undefined;
  try {
    xml = unzipSync(bytes, {
      filter: (entry) =>
        entry.name === path && entry.originalSize <= 2 * 1024 * 1024,
    })[path];
  } catch {
    throw new Error("无法读取文件，请使用未加密的 .docx 文档");
  }
  if (!xml) throw new Error("找不到 Word 正文或正文太大，请直接粘贴教学资料");
  const doc = new DOMParser().parseFromString(
    strFromU8(xml),
    "application/xml",
  );
  const text = Array.from(doc.getElementsByTagNameNS("*", "p"), (p) =>
    Array.from(p.getElementsByTagNameNS("*", "t"), (t) => t.textContent)
      .join("")
      .trim(),
  )
    .filter(Boolean)
    .join("\n");
  if (!text) throw new Error("未读取到文字，请粘贴可编辑的病例正文");
  return text;
}
