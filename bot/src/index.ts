import { createD1Store } from "./d1.ts";
import { applyEvent, handleAdminCommand, rememberGroup } from "./logic.ts";
import { telegram } from "./telegram.ts";
import type { Env, Incoming } from "./types.ts";

interface TgChat {
  id: number;
  type: string;
}

interface TgUpdate {
  message?: { text?: string; chat: TgChat };
  my_chat_member?: {
    chat: TgChat;
    new_chat_member?: { status?: string };
  };
}

export default {
  async fetch(req: Request, env: Env): Promise<Response> {
    const url = new URL(req.url);
    if (req.method === "GET" && url.pathname === "/health") {
      return Response.json({ ok: true });
    }
    if (req.method === "POST" && url.pathname === "/event") return onEvent(req, env);
    if (req.method === "POST" && url.pathname === "/telegram") return onTelegram(req, env);
    return new Response("not found", { status: 404 });
  },
};

async function onEvent(req: Request, env: Env): Promise<Response> {
  const raw = await req.text();
  if (raw.length > 32_000) return Response.json({ ok: false, error: "too large" }, { status: 413 });
  let event: Incoming;
  try {
    event = JSON.parse(raw) as Incoming;
  } catch {
    return Response.json({ ok: false, error: "invalid json" }, { status: 400 });
  }
  try {
    const outcome = await applyEvent(createD1Store(env.DB), outbound(env), settings(env), event, now());
    return Response.json(outcome.body, { status: outcome.status });
  } catch (error) {
    console.log("event failed", error instanceof Error ? error.message : error);
    return Response.json({ ok: false, error: "telegram" }, { status: 500 });
  }
}

async function onTelegram(req: Request, env: Env): Promise<Response> {
  if (env.WEBHOOK_SECRET && req.headers.get("X-Telegram-Bot-Api-Secret-Token") !== env.WEBHOOK_SECRET) {
    return new Response("unauthorized", { status: 401 });
  }
  const update = (await req.json()) as TgUpdate;
  const store = createD1Store(env.DB);
  const tg = outbound(env);
  const cfg = settings(env);
  if (update.my_chat_member?.chat) {
    await rememberGroup(
      store,
      cfg,
      String(update.my_chat_member.chat.id),
      update.my_chat_member.chat.type,
      update.my_chat_member.new_chat_member?.status ?? "",
    );
  }
  const message = update.message;
  if (message?.text && message.chat.type === "private") {
    await handleAdminCommand(store, tg, cfg, String(message.chat.id), message.text);
  }
  return new Response("ok");
}

function outbound(env: Env) {
  if (env.TELEGRAM_TOKEN) return telegram(env.TELEGRAM_TOKEN);
  return {
    async send(chatId: string, text: string, silent: boolean) {
      console.log(`[local] send chat=${chatId} silent=${silent}\n${text}`);
      return 1;
    },
    async edit(chatId: string, messageId: number, text: string) {
      console.log(`[local] edit chat=${chatId} message=${messageId}\n${text}`);
      return true;
    },
    async pin(chatId: string, messageId: number) {
      console.log(`[local] pin chat=${chatId} message=${messageId}`);
    },
  };
}

function settings(env: Env) {
  return {
    adminChatId: env.ADMIN_CHAT_ID ?? "",
    groupChatId: env.GROUP_CHAT_ID ?? "",
  };
}

function now(): number {
  return Math.floor(Date.now() / 1000);
}
