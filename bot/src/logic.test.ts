import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { applyEvent, handleAdminCommand, type Telegram } from "./logic.ts";
import { MemoryStore } from "./memory.ts";
import type { Incoming, Settings } from "./types.ts";

const root = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "protocol");
const settings: Settings = { adminChatId: "1", groupChatId: "-100" };
const now = 1_700_000_000;

function fixture(name: string): Incoming {
  return JSON.parse(readFileSync(join(root, name), "utf8")) as Incoming;
}

class FakeTelegram implements Telegram {
  sent: { chatId: string; text: string; silent: boolean }[] = [];
  edits: string[] = [];
  pins: number[] = [];

  async send(chatId: string, text: string, silent: boolean): Promise<number | null> {
    this.sent.push({ chatId, text, silent });
    return this.sent.length;
  }

  async edit(_chatId: string, _messageId: number, text: string): Promise<boolean> {
    this.edits.push(text);
    return true;
  }

  async pin(_chatId: string, messageId: number): Promise<void> {
    this.pins.push(messageId);
  }
}

describe("protocol v1", () => {
  it("asks the admin to allow a new computer once", async () => {
    const store = new MemoryStore();
    const tg = new FakeTelegram();
    const event = fixture("v1-enroll.json");
    const first = await applyEvent(store, tg, settings, event, now);
    const second = await applyEvent(store, tg, settings, event, now);
    expect(first.body.allowed).toBe(false);
    expect(second.body.allowed).toBe(false);
    expect(tg.sent).toHaveLength(1);
    expect(tg.sent[0]?.text).toContain("/allow 11111111-2222-4333-8444-555555555555");
  });

  it("keeps a level-up until the computer is allowed", async () => {
    const store = new MemoryStore();
    const tg = new FakeTelegram();
    const event = fixture("v1-level.json");
    const blocked = await applyEvent(store, tg, settings, event, now);
    expect(blocked.status).toBe(403);
    await handleAdminCommand(store, tg, settings, "1", "/allow 11111111-2222-4333-8444-555555555555");
    const posted = await applyEvent(store, tg, settings, event, now);
    expect(posted.status).toBe(200);
    const level = tg.sent.find((message) => message.chatId === "-100" && message.text.includes("Level 24"));
    expect(level?.silent).toBe(false);
    expect(level?.text).toContain("Redridge Mountains");
  });

  it("notifies on every level and ignores a replay", async () => {
    const store = new MemoryStore();
    const tg = new FakeTelegram();
    await store.insertInstall({
      id: "11111111-2222-4333-8444-555555555555",
      label: "crashbox",
      allowed: true,
      created: now,
      notified: true,
    });
    const event = { ...fixture("v1-level.json"), id: "level-20", level: 20 };
    await applyEvent(store, tg, settings, event, now);
    const again = await applyEvent(store, tg, settings, event, now);
    expect(again.body.duplicate).toBe(true);
    const levels = tg.sent.filter((message) => message.chatId === "-100" && message.text.includes("Level 20"));
    expect(levels).toHaveLength(1);
    expect(levels[0]?.silent).toBe(false);
    expect(tg.edits.length + tg.pins.length).toBeGreaterThan(0);
  });

  it("stores a login and ignores gear", async () => {
    const store = new MemoryStore();
    const tg = new FakeTelegram();
    await store.insertInstall({
      id: "11111111-2222-4333-8444-555555555555",
      label: "crashbox",
      allowed: true,
      created: now,
      notified: true,
    });
    await applyEvent(store, tg, settings, fixture("v1-hello.json"), now);
    const gear = await applyEvent(store, tg, settings, fixture("v1-gear.json"), now);
    const mira = await store.getCharacter("mira");
    expect(mira?.level).toBe(23);
    expect(mira?.zone).toBe("Lakeshire");
    expect(mira?.gear ?? null).toBeNull();
    expect(gear.status).toBe(200);
    expect(tg.sent).toHaveLength(0);
  });

  it("keeps one row for the short, hyphenated, and full name", async () => {
    const store = new MemoryStore();
    const tg = new FakeTelegram();
    await store.insertInstall({
      id: "11111111-2222-4333-8444-555555555555",
      label: "crashbox",
      allowed: true,
      created: now,
      notified: true,
    });
    const hello = fixture("v1-hello.json");
    await applyEvent(store, tg, settings, { ...hello, id: "a", char: "Crash", level: 28, zone: "Ironforge" }, now);
    await applyEvent(store, tg, settings, { ...hello, id: "b", char: "Crash-Airlines", level: 28, zone: "Ironforge" }, now);
    await applyEvent(store, tg, settings, { ...hello, id: "c", char: "Crash", level: 29, zone: "Stormwind" }, now);
    const rows = await store.listCharacters();
    expect(rows).toHaveLength(1);
    expect(rows[0]?.name).toBe("Crash Airlines");
    expect(rows[0]?.level).toBe(29);
    expect(rows[0]?.zone).toBe("Stormwind");
  });

  it("rejects a newer protocol", async () => {
    const store = new MemoryStore();
    const tg = new FakeTelegram();
    const outcome = await applyEvent(store, tg, settings, { ...fixture("v1-enroll.json"), v: 2 }, now);
    expect(outcome.status).toBe(400);
    expect(tg.sent).toHaveLength(0);
  });
});
