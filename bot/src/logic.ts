import type { Store } from "./store.ts";
import { enrollText, ladderText, levelText } from "./text.ts";
import type { Character, GearSlot, Incoming, Outcome, Settings } from "./types.ts";

export interface Telegram {
  send(chatId: string, text: string, silent: boolean, html?: boolean): Promise<number | null>;
  edit(chatId: string, messageId: number, text: string): Promise<boolean>;
  pin(chatId: string, messageId: number): Promise<void>;
}

export async function applyEvent(
  store: Store,
  tg: Telegram,
  settings: Settings,
  event: Incoming,
  now: number,
): Promise<Outcome> {
  const problem = validate(event);
  if (problem) return { status: 400, body: { ok: false, error: problem } };

  if (event.kind === "enroll") return enroll(store, tg, settings, event, now);

  const install = await knownInstall(store, tg, settings, event, now);
  if (!install.allowed && !event.test) {
    return { status: 403, body: { ok: false, error: "pending" } };
  }
  if (event.id && (await store.hasSeen(event.id))) {
    return { status: 200, body: { ok: true, duplicate: true } };
  }

  if (event.kind === "gear") {
    if (event.id) await store.markSeen(event.id, now);
    return { status: 200, body: { ok: true } };
  }

  if (event.kind === "level_up" && event.test) {
    if (!settings.adminChatId) return { status: 503, body: { ok: false, error: "no_admin" } };
    await tg.send(settings.adminChatId, levelText(event.char!, event.class ?? "", event.level!, event.zone ?? "", true), true, true);
    await store.markSeen(event.id!, now);
    return { status: 200, body: { ok: true } };
  }

  if (event.kind === "level_up") {
    const group = await groupID(store, settings);
    if (!group) {
      await saveCharacter(store, event, now);
      return { status: 503, body: { ok: false, error: "no_group" } };
    }
    await tg.send(group, levelText(event.char!, event.class ?? "", event.level!, event.zone ?? ""), false, true);
    await saveCharacter(store, event, now);
    await store.markSeen(event.id!, now);
    try {
      await refreshLadder(store, tg, group);
    } catch {
      // The level message is already in the group.
    }
    return { status: 200, body: { ok: true } };
  }

  await saveCharacter(store, event, now);
  if (event.id) await store.markSeen(event.id, now);
  return { status: 200, body: { ok: true } };
}

export async function handleAdminCommand(
  store: Store,
  tg: Telegram,
  settings: Settings,
  chatId: string,
  text: string,
): Promise<void> {
  if (!settings.adminChatId) {
    await tg.send(chatId, `This chat id is ${chatId}. Set ADMIN_CHAT_ID to it, then message me again.`, true);
    return;
  }
  if (chatId !== settings.adminChatId) return;

  const parts = text.trim().split(/\s+/);
  const command = parts[0]?.split("@")[0];
  if (command === "/start" || command === "/help") {
    await tg.send(chatId, "/pending\n/allow <id>\n/deny <id>", true);
    return;
  }
  if (command === "/pending") {
    const rows = await store.listPending();
    const body = rows.length ? rows.map((row) => `${row.label} ${row.id}`).join("\n") : "No computers are waiting.";
    await tg.send(chatId, body, true);
    return;
  }
  if (command === "/allow" || command === "/deny") {
    const id = parts[1] ?? "";
    const row = id ? await store.getInstall(id) : null;
    if (!row) {
      await tg.send(chatId, "No computer with that id.", true);
      return;
    }
    await store.setAllowed(id, command === "/allow");
    await tg.send(chatId, `${command === "/allow" ? "Allowed" : "Denied"} ${row.label || id}`, true);
  }
}

export async function rememberGroup(store: Store, settings: Settings, chatId: string, chatType: string, status: string): Promise<void> {
  if (settings.groupChatId) return;
  if (chatType !== "group" && chatType !== "supergroup") return;
  if (status !== "member" && status !== "administrator" && status !== "creator") return;
  if (await store.getMeta("group_chat_id")) return;
  await store.setMeta("group_chat_id", chatId);
}

export async function listRoster(store: Store): Promise<Character[]> {
  const rows = await store.listCharacters();
  rows.sort((a, b) => b.level - a.level || a.name.localeCompare(b.name));
  return rows;
}

async function enroll(store: Store, tg: Telegram, settings: Settings, event: Incoming, now: number): Promise<Outcome> {
  await knownInstall(store, tg, settings, event, now);
  const row = await store.getInstall(event.install_id!);
  return { status: 200, body: { ok: true, allowed: row?.allowed ?? false } };
}

async function knownInstall(store: Store, tg: Telegram, settings: Settings, event: Incoming, now: number) {
  let row = await store.getInstall(event.install_id!);
  if (!row) {
    row = {
      id: event.install_id!,
      label: clip(event.host || "computer", 80),
      allowed: false,
      created: now,
      notified: false,
    };
    await store.insertInstall(row);
    row = (await store.getInstall(event.install_id!)) ?? row;
  }
  if (!row.allowed && !row.notified && settings.adminChatId) {
    await tg.send(settings.adminChatId, enrollText(row), false);
    await store.markNotified(row.id);
    row.notified = true;
  }
  return row;
}

async function groupID(store: Store, settings: Settings): Promise<string> {
  if (settings.groupChatId) return settings.groupChatId;
  return (await store.getMeta("group_chat_id")) ?? "";
}

export function displayName(name: string): string {
  return name.replace(/\s+/g, " ").trim().replace(/([^\s-])-([^\s-])/g, "$1 $2");
}

async function saveCharacter(store: Store, event: Incoming, now: number): Promise<void> {
  const shown = clip(displayName(event.char!), 40);
  const key = characterKey(shown);
  const rows = await store.listCharacters();
  let targetKey = key;
  let targetName = shown;
  if (!shown.includes(" ")) {
    const fuller = rows.filter((row) => displayName(row.name).toLowerCase().startsWith(`${key} `));
    if (fuller.length === 1) {
      targetKey = fuller[0].key;
      targetName = fuller[0].name;
    }
  } else {
    const first = shown.split(" ")[0]?.toLowerCase() ?? "";
    for (const row of rows) {
      if (row.key === key) continue;
      const other = displayName(row.name).toLowerCase();
      if (other === key || other === first) await store.deleteCharacter(row.key);
    }
  }
  const prev = await store.getCharacter(targetKey);
  const next: Character = {
    key: targetKey,
    name: targetName,
    class: event.class ? clip(event.class, 24) : (prev?.class ?? ""),
    level: event.level && event.level > 0 ? event.level : (prev?.level ?? 0),
    zone: event.zone ? clip(event.zone, 80) : (prev?.zone ?? ""),
    gear: event.kind === "gear" ? cleanGear(event.gear) : (prev?.gear ?? null),
    updated: now,
  };
  await store.putCharacter(next);
}

export function characterKey(name: string): string {
  return name.trim().toLowerCase();
}

function cleanGear(gear: GearSlot[] | undefined): GearSlot[] {
  if (!gear) return [];
  return gear.slice(0, 30).flatMap((slot) => {
    const id = Number(slot.slot);
    const item = Number(slot.item);
    if (!Number.isInteger(id) || id < 1 || id > 19) return [];
    if (!Number.isInteger(item) || item < 1) return [];
    return [{
      slot: id,
      item,
      name: clip(String(slot.name ?? ""), 80),
      quality: clamp(Number(slot.quality) || 0, 0, 7),
      ilvl: clamp(Number(slot.ilvl) || 0, 0, 1000),
      enchant: clamp(Number(slot.enchant) || 0, 0, 1_000_000),
    }];
  });
}

function validate(event: Incoming): string {
  if (event.v !== 1) return "unsupported protocol version";
  if (!event.install_id || typeof event.install_id !== "string") return "install_id is required";
  if (!event.kind) return "kind is required";
  if (event.kind === "enroll") return "";
  if (event.kind !== "level_up" && event.kind !== "gear" && event.kind !== "hello") return "unknown kind";
  if (!event.char || typeof event.char !== "string") return "char is required";
  if (event.kind === "level_up") {
    if (!event.id) return "id is required";
    if (!Number.isInteger(event.level) || event.level! < 1 || event.level! > 127) return "level is invalid";
  }
  if ((event.kind === "gear" || event.kind === "hello") && event.id && typeof event.id !== "string") {
    return "id is invalid";
  }
  return "";
}

async function refreshLadder(store: Store, tg: Telegram, group: string): Promise<void> {
  const text = ladderText(await store.listCharacters());
  const metaKey = `ladder:${group}`;
  const existing = await store.getMeta(metaKey);
  if (existing) {
    const ok = await tg.edit(group, Number(existing), text);
    if (ok) return;
  }
  const id = await tg.send(group, text, true);
  if (!id) return;
  await store.setMeta(metaKey, String(id));
  await tg.pin(group, id);
}

function clip(value: string, max: number): string {
  const clean = value.replace(/\s+/g, " ").trim();
  return clean.length > max ? clean.slice(0, max) : clean;
}

function clamp(value: number, min: number, max: number): number {
  if (!Number.isFinite(value)) return min;
  return Math.min(max, Math.max(min, Math.trunc(value)));
}
