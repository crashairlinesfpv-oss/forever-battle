import type { Character, Install } from "./types.ts";

export function classLabel(token: string): string {
  if (!token) return "Adventurer";
  const lower = token.toLowerCase();
  return lower.slice(0, 1).toUpperCase() + lower.slice(1);
}

export function levelText(name: string, classToken: string, level: number, zone: string, test = false): string {
  const who = escapeHtml(clip(name, 40));
  const klass = escapeHtml(classLabel(classToken));
  const place = zone ? `\n${escapeHtml(clip(zone, 60))}` : "";
  const headline = test ? "🧪 Test" : "⚔️ Level up";
  return `<b>${headline}</b>\n${who} · ${klass}\n<b>Level ${level}</b>${place}`;
}

export function ladderText(characters: Character[]): string {
  const lines = [...characters]
    .sort((a, b) => b.level - a.level || a.name.localeCompare(b.name))
    .slice(0, 50)
    .map((row) => `${row.name} — ${classLabel(row.class)} ${row.level}`);
  return ["Forever Battle", ...lines].join("\n");
}

export function enrollText(row: Install): string {
  return `New Forever Battle computer\nhost: ${row.label || "unknown"}\nid: ${row.id}\n\n/allow ${row.id}`;
}

function clip(value: string, max: number): string {
  const clean = value.replace(/\s+/g, " ").trim();
  return clean.length > max ? clean.slice(0, max) : clean;
}

function escapeHtml(value: string): string {
  return value.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
}
