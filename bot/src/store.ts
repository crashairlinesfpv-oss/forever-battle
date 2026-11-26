import type { Character, Install } from "./types.ts";

export interface Store {
  getInstall(id: string): Promise<Install | null>;
  insertInstall(row: Install): Promise<void>;
  setAllowed(id: string, allowed: boolean): Promise<void>;
  markNotified(id: string): Promise<void>;
  listPending(): Promise<Install[]>;
  getCharacter(key: string): Promise<Character | null>;
  putCharacter(row: Character): Promise<void>;
  deleteCharacter(key: string): Promise<void>;
  listCharacters(): Promise<Character[]>;
  hasSeen(id: string): Promise<boolean>;
  markSeen(id: string, at: number): Promise<void>;
  pruneSeen(before: number): Promise<void>;
  getMeta(key: string): Promise<string | null>;
  setMeta(key: string, value: string): Promise<void>;
}
