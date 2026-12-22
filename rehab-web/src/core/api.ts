let token = "";
export const setToken = (value: string) => {
  token = value;
};
export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
  ) {
    super(message);
  }
}
export async function api<T>(
  path: string,
  method = "GET",
  data?: unknown,
): Promise<T> {
  const sentToken = token;
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 105000);
  try {
    const response = await fetch((import.meta.env.VITE_API_BASE || "") + path, {
      method,
      signal: controller.signal,
      headers: {
        ...(sentToken ? { Authorization: `Bearer ${sentToken}` } : {}),
        ...(data !== undefined ? { "Content-Type": "application/json" } : {}),
      },
      ...(data !== undefined ? { body: JSON.stringify(data) } : {}),
    });
    const result = await response.json().catch(() => null);
    if (!response.ok) {
      if (
        (response.status === 401 ||
          result?.error?.code === "account_disabled") &&
        sentToken &&
        sentToken === token
      )
        window.dispatchEvent(new Event("session-expired"));
      throw new ApiError(
        result?.error?.message || `请求失败（${response.status}）`,
        response.status,
      );
    }
    if (!result || !("data" in result))
      throw new Error("服务返回格式异常，请稍后重试");
    return result.data as T;
  } catch (error) {
    if (error instanceof ApiError) throw error;
    if (error instanceof Error && error.name === "AbortError")
      throw new Error("请求超时，已保存的记录不会丢失，请重试");
    if (error instanceof TypeError)
      throw new Error("无法连接服务，请检查网络后重试");
    throw error;
  } finally {
    clearTimeout(timer);
  }
}
export const errorText = (error: unknown) =>
  error instanceof Error ? error.message : "操作失败，请重试";
