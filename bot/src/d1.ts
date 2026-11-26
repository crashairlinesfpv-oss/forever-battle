import type { Store } from "./store.ts";
import type { Character, GearSlot, Install, SQL } from "./types.ts";

interface InstallRow {
  id: string;
  label: string;
  allowed: number;
  created: number;
  notified: number;
}

interface CharacterRow {
  key: string;
  name: string;
  class: string;
  level: number;
  zone: string;
  gear: string | null;
  updated: number;
}

export function createD1Store(db: SQL): Store {
  return {
    async getInstall(id) {
      const row = await db.prepare("SELECT id, label, allowed, created, notified FROM installs WHERE id = ?").bind(id).first<InstallRow>();
      return row ? toInstall(row) : null;
    },
    async insertInstall(row) {
      await db.prepare(
        "INSERT INTO installs (id, label, allowed, created, notified) VALUES (?, ?, ?, ?, ?) ON CONFLICT(id) DO NOTHING",
      ).bind(row.id, row.label, row.allowed ? 1 : 0, row.created, row.notified ? 1 : 0).run();
    },
    async setAllowed(id, allowed) {
      await db.prepare("UPDATE installs SET allowed = ? WHERE id = ?").bind(allowed ? 1 : 0, id).run();
    },
    async markNotified(id) {
      await db.prepare("UPDATE installs SET notified = 1 WHERE id = ?").bind(id).run();
    },
    async listPending() {
      const rows = await db.prepare(
        "SELECT id, label, allowed, created, notified FROM installs WHERE allowed = 0 ORDER BY created",
      ).bind().all<InstallRow>();
      return (rows.results ?? []).map(toInstall);
    },
    async getCharacter(key) {
      const row = await db.prepare(
        "SELECT key, name, class, level, zone, gear, updated FROM characters WHERE key = ?",
      ).bind(key).first<CharacterRow>();
      return row ? toCharacter(row) : null;
    },
    async putCharacter(row) {
      await db.prepare(
        `INSERT INTO characters (key, name, class, level, zone, gear, updated)
         VALUES (?, ?, ?, ?, ?, ?, ?)
         ON CONFLICT(key) DO UPDATE SET
           name = excluded.name,
           class = excluded.class,
           level = excluded.level,
           zone = excluded.zone,
           gear = excluded.gear,
           updated = excluded.updated`,
      ).bind(row.key, row.name, row.class, row.level, row.zone, row.gear ? JSON.stringify(row.gear) : null, row.updated).run();
    },
    async deleteCharacter(key) {
      await db.prepare("DELETE FROM characters WHERE key = ?").bind(key).run();
    },
    async listCharacters() {
      const rows = await db.prepare(
        "SELECT key, name, class, level, zone, gear, updated FROM characters",
      ).bind().all<CharacterRow>();
      return (rows.results ?? []).map(toCharacter);
    },
    async hasSeen(id) {
      const row = await db.prepare("SELECT id FROM seen WHERE id = ?").bind(id).first<{ id: string }>();
      return row != null;
    },
    async markSeen(id, at) {
      await db.prepare("INSERT INTO seen (id, at) VALUES (?, ?) ON CONFLICT(id) DO NOTHING").bind(id, at).run();
      await db.prepare("DELETE FROM seen WHERE at < ?").bind(at - 7 * 24 * 60 * 60).run();
    },
    async pruneSeen(before) {
      await db.prepare("DELETE FROM seen WHERE at < ?").bind(before).run();
    },
    async getMeta(key) {
      const row = await db.prepare("SELECT value FROM meta WHERE key = ?").bind(key).first<{ value: string }>();
      return row?.value ?? null;
    },
    async setMeta(key, value) {
      await db.prepare(
        "INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
      ).bind(key, value).run();
    },
  };
}

function toInstall(row: InstallRow): Install {
  return {
    id: row.id,
    label: row.label,
    allowed: row.allowed === 1,
    created: row.created,
    notified: row.notified === 1,
  };
}

function toCharacter(row: CharacterRow): Character {
  return {
    key: row.key,
    name: row.name,
    class: row.class,
    level: row.level,
    zone: row.zone,
    gear: parseGear(row.gear),
    updated: row.updated,
  };
}

function parseGear(raw: string | null): GearSlot[] | null {
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw) as GearSlot[];
    return Array.isArray(parsed) ? parsed : null;
  } catch {
    return null;
  }
}
