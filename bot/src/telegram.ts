import type { Telegram } from "./logic.ts";

interface ApiResult {
  ok: boolean;
  description?: string;
  result?: { message_id?: number };
}

export function telegram(token: string): Telegram {
  return {
    async send(chatId, text, silent, html) {
      const data = await call(token, "sendMessage", {
        chat_id: chatId,
        text,
        disable_notification: silent,
        disable_web_page_preview: true,
        ...(html ? { parse_mode: "HTML" } : {}),
      });
      if (!data.ok) throw new Error(data.description || "telegram send failed");
      return data.result?.message_id ?? null;
    },
    async edit(chatId, messageId, text) {
      const data = await call(token, "editMessageText", {
        chat_id: chatId,
        message_id: messageId,
        text,
        disable_web_page_preview: true,
      });
      if (data.ok) return true;
      return (data.description ?? "").toLowerCase().includes("message is not modified");
    },
    async pin(chatId, messageId) {
      await call(token, "pinChatMessage", {
        chat_id: chatId,
        message_id: messageId,
        disable_notification: true,
      });
    },
  };
}

async function call(token: string, method: string, body: unknown): Promise<ApiResult> {
  const response = await fetch(`https://api.telegram.org/bot${token}/${method}`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = (await response.json()) as ApiResult;
  if (!response.ok && !data.description) {
    throw new Error(`telegram ${method} status ${response.status}`);
  }
  return data;
}
