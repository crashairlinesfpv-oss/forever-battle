import type { Store } from "./store.ts";
import type { Character, Install } from "./types.ts";

export class MemoryStore implements Store {
  installs = new Map<string, Install>();
  characters = new Map<string, Character>();
  seen = new Map<string, number>();
  meta = new Map<string, string>();

  async getInstall(id: string): Promise<Install | null> {
    return this.installs.get(id) ?? null;
  }

  async insertInstall(row: Install): Promise<void> {
    if (!this.installs.has(row.id)) this.installs.set(row.id, { ...row });
  }

  async setAllowed(id: string, allowed: boolean): Promise<void> {
    const row = this.installs.get(id);
    if (row) row.allowed = allowed;
  }

  async markNotified(id: string): Promise<void> {
    const row = this.installs.get(id);
    if (row) row.notified = true;
  }

  async listPending(): Promise<Install[]> {
    return [...this.installs.values()].filter((row) => !row.allowed);
  }

  async getCharacter(key: string): Promise<Character | null> {
    const row = this.characters.get(key);
    return row ? { ...row, gear: row.gear ? row.gear.map((slot) => ({ ...slot })) : null } : null;
  }

  async putCharacter(row: Character): Promise<void> {
    this.characters.set(row.key, {
      ...row,
      gear: row.gear ? row.gear.map((slot) => ({ ...slot })) : null,
    });
  }

  async deleteCharacter(key: string): Promise<void> {
    this.characters.delete(key);
  }

  async listCharacters(): Promise<Character[]> {
    return [...this.characters.values()].map((row) => ({
      ...row,
      gear: row.gear ? row.gear.map((slot) => ({ ...slot })) : null,
    }));
  }

  async hasSeen(id: string): Promise<boolean> {
    return this.seen.has(id);
  }

  async markSeen(id: string, at: number): Promise<void> {
    this.seen.set(id, at);
    await this.pruneSeen(at - 7 * 24 * 60 * 60);
  }

  async pruneSeen(before: number): Promise<void> {
    for (const [id, at] of this.seen) {
      if (at < before) this.seen.delete(id);
    }
  }

  async getMeta(key: string): Promise<string | null> {
    return this.meta.get(key) ?? null;
  }

  async setMeta(key: string, value: string): Promise<void> {
    this.meta.set(key, value);
  }
}
