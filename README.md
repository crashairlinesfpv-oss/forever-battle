# Forever Battle

Level-ups from a World of Warcraft: Forever group, posted in Telegram. The name follows FPV Battle.

WoW cannot open a network connection, so there are three pieces:

- `addon/` tells the game client to write one hidden whisper per event.
- The launcher on that computer reads the whisper and sends it on.
- `bot/` is a Cloudflare Worker. It is the only thing with the Telegram token.

## Bot

From `bot/`, install the tools and run the tests:

```bash
npm ci
npm test
```

The database is `forever_battle_db`. Its id is already in `wrangler.toml`. Apply the schema with:

```bash
npx wrangler d1 execute forever_battle_db --remote --file=schema.sql
```

Secrets:

```bash
npx wrangler secret put TELEGRAM_TOKEN
npx wrangler secret put ADMIN_CHAT_ID
npx wrangler secret put GROUP_CHAT_ID
npx wrangler secret put WEBHOOK_SECRET
```

`GROUP_CHAT_ID` can be skipped. The first group the bot is added to is remembered.

Deploy, then point Telegram at the worker. The bot has to be an admin in the group so it can pin the ladder.

```bash
npx wrangler deploy
curl "https://api.telegram.org/bot${TELEGRAM_TOKEN}/setWebhook?url=https://<worker>/telegram&secret_token=${WEBHOOK_SECRET}"
```

Message the bot in private. If `ADMIN_CHAT_ID` is empty it replies with your chat id; set that secret, then message it again. `/pending` lists computers, `/allow <id>` lets one post, `/deny <id>` stops it. Those commands stay in the private chat.

Add the bot to the friend group from the group's member list, then make it an admin that can pin messages. Adding it is what selects that group. The webhook has to be set first, or Telegram cannot tell the worker about the group or about `/allow`.

A push to `main` deploys when `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` are set on the GitHub repo. Until then the deploy workflow skips itself.

## Local test

No Telegram account is required for this. Automated checks:

```bash
go test ./...
cd bot && npm test
```

Then the worker on this machine. Copy `bot/.dev.vars.example` to `bot/.dev.vars` and leave the token empty. `ADMIN_CHAT_ID=1` and `GROUP_CHAT_ID=-100` are stand-ins for your private chat and the friend group.

```bash
cd bot
npx wrangler d1 execute forever-battle --local --file=schema.sql
npx wrangler dev
```

In another terminal, enroll a computer, allow it, and post a level. The install id is any string you choose. Wrangler prints the message it would send.

```bash
curl -s localhost:8787/event -H 'content-type: application/json' -d '{"v":1,"kind":"enroll","install_id":"pc-1","host":"test","ts":1,"launcher":"0.1.0"}'
curl -s localhost:8787/telegram -H 'content-type: application/json' -d '{"message":{"text":"/allow pc-1","chat":{"id":1,"type":"private"}}}'
curl -s localhost:8787/event -H 'content-type: application/json' -d '{"v":1,"kind":"level_up","id":"lvl-1","install_id":"pc-1","char":"Mira","class":"WARRIOR","level":24,"zone":"Redridge Mountains","ts":2,"launcher":"0.1.0"}'
```

A second curl with the same `id` does not post again. Gear events are accepted and ignored.

With WoW Forever installed, point the launcher at that same worker. `--dev` keeps it from installing itself:

```bash
BATTLE_DEV=1 go run . --api http://127.0.0.1:8787 --wow-dir /path/to/_forever_
```

Log in, then `/battle test`. The launcher log should say it sent, and the wrangler terminal should print the test line. A real level-up uses the same path.

## Launcher

```bash
go test ./...
go build -ldflags "-X main.defaultAPI=https://<worker>" -o forever-battle .
```

Friends download one file. The first run copies itself into the user folder, starts with the computer, finds `_forever_`, and copies the addon into `Interface/AddOns/ForeverBattle`. They restart WoW once.

Put the same URL in `api.txt` next to the file before you send it, if you would rather not bake it in. After the first run the address is in the config file.

Dev, without installing itself:

```bash
BATTLE_DEV=1 go run . --api http://127.0.0.1:8787 --wow-dir /path/to/_forever_
```

The log is `forever-battle.log` next to the installed program. A build aimed at `127.0.0.1` says so in that log; set the real URL before sharing it.

| System | Installed to | Starts with |
|---|---|---|
| Windows | `%LOCALAPPDATA%\ForeverBattle` | the Run key |
| macOS | `~/Library/Application Support/Forever Battle` | a LaunchAgent |
| Linux | `~/.local/share/forever-battle` | a systemd user service, or autostart |

`--wow-dir` is the fallback when Forever is not found.

## In game

`/battle` prints status. `/battle update` asks the launcher for a new addon. `/battle test` sends a level-up to you in private.

Every level-up notifies the group. Gear is not sent in this version.

## Updates

Tag `v0.1.0` to publish the five launchers, `addon.zip`, and `manifest.json`. Set the repo variable `BATTLE_API_URL` so those binaries already know the worker.

Addon updates do not replace the launcher, so Windows and macOS do not ask for approval again. Point the launcher at the manifest:

```text
https://github.com/<owner>/forever-battle/releases/latest/download/manifest.json
```

`--manifest` or `BATTLE_MANIFEST` saves that. The launcher checks it every few hours, and `/battle update` checks now. Reload the UI to pick up the new addon.

The worker keeps accepting protocol v1, including the fixtures in `protocol/`.
