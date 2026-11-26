export interface GearSlot {
  slot: number;
  item: number;
  name: string;
  quality: number;
  ilvl: number;
  enchant: number;
}

export interface Incoming {
  v?: number;
  kind?: string;
  id?: string;
  install_id?: string;
  char?: string;
  class?: string;
  level?: number;
  zone?: string;
  ts?: number;
  test?: boolean;
  launcher?: string;
  host?: string;
  gear?: GearSlot[];
}

export interface Install {
  id: string;
  label: string;
  allowed: boolean;
  created: number;
  notified: boolean;
}

export interface Character {
  key: string;
  name: string;
  class: string;
  level: number;
  zone: string;
  gear: GearSlot[] | null;
  updated: number;
}

export interface Outcome {
  status: number;
  body: Record<string, unknown>;
}

export interface Settings {
  adminChatId: string;
  groupChatId: string;
}

export interface Env {
  DB: SQL;
  TELEGRAM_TOKEN?: string;
  ADMIN_CHAT_ID?: string;
  GROUP_CHAT_ID?: string;
  WEBHOOK_SECRET?: string;
  PAGE_KEY?: string;
}

export interface Prepared {
  bind(...values: unknown[]): Prepared;
  run(): Promise<unknown>;
  first<T>(): Promise<T | null>;
  all<T>(): Promise<{ results?: T[] }>;
}

export interface SQL {
  prepare(query: string): Prepared;
}
