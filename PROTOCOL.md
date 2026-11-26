# Forever Battle protocol v1

The addon writes `FB1|` lines. The launcher turns them into JSON and `POST`s them to `/event`. The bot keeps a handler for version 1 and ignores fields it does not know.

## Addon lines

```
FB1|H|version|name|class|level|zone
FB1|L|id|unix|name|class|level|zone
FB1|T|id|unix|name|class|level|zone
FB1|C|id|name
FB1|S|id|name|slot|item|quality|ilvl|enchant|item name
FB1|U|version
```

`H` is a login. `L` is a level-up. `T` is a test level-up. `C` starts a gear snapshot and `S` is one equipped slot. `U` asks the launcher to update the addon. The zone and the item name are the rest of the line.

A chat line is at most 255 characters, so gear is one slot per whisper, spaced out. The launcher joins a snapshot and sends it once.

## JSON

```json
{
  "v": 1,
  "kind": "level_up",
  "id": "aabbccdd0001",
  "install_id": "11111111-2222-4333-8444-555555555555",
  "char": "Mira",
  "class": "WARRIOR",
  "level": 24,
  "zone": "Redridge Mountains",
  "ts": 1764180000,
  "launcher": "0.1.0"
}
```

`kind` is `enroll`, `level_up`, `hello`, or `gear`. `gear` adds:

```json
"gear": [{ "slot": 1, "item": 19019, "name": "Crown", "quality": 4, "ilvl": 80, "enchant": 0 }]
```

`test: true` on a level-up goes to the admin chat and does not change the roster.

Fixtures in `protocol/` are the contract. A bot deploy must keep accepting them.
