# Personal AI Assistant

[![Backend CI](https://github.com/Arroziqi/ai-personal-assistant/actions/workflows/backend.yml/badge.svg)](https://github.com/Arroziqi/ai-personal-assistant/actions/workflows/backend.yml)
[![Web CI](https://github.com/Arroziqi/ai-personal-assistant/actions/workflows/web.yml/badge.svg)](https://github.com/Arroziqi/ai-personal-assistant/actions/workflows/web.yml)

**[Live demo](https://arroziqi.github.io/ai-personal-assistant/)** · no account, runs in your browser with sample data and scripted AI answers

Write "remind me tomorrow at 10 AM to call Budi" on the web or in Telegram, and it becomes a reminder that the
Telegram bot sends you at 10:00.

**The problem:** a to-do app only helps if you fill in its forms. Most plans start as a sentence, so this project
starts from the sentence and does the filing. When the sentence is unclear, it asks or keeps your words in an inbox.
It does not guess a date.

![Quick capture turning a sentence into a reminder, in demo mode](web/public/images/capture.jpg)

## Try it in one minute

Open the **[live demo](https://arroziqi.github.io/ai-personal-assistant/demo/)**. It needs no account, database or API key.

To run it on your machine you need Node 24:

```bash
git clone https://github.com/Arroziqi/ai-personal-assistant.git
cd ai-personal-assistant/web
npm ci
npm run dev
```

Open <http://localhost:3000/demo>. The demo runs in your browser tab with sample data. Its AI answers come from
[scripted rules](web/lib/demo.ts), not from a model, and each one is labelled that way.

![The assistant answering from sample data, in demo mode](web/public/images/assistant.jpg)

## From a sentence to a task

```mermaid
flowchart TD
    A[Sentence from web or Telegram] --> B[LLM returns JSON:<br/>intent, title, date, time, confidence]
    B --> C{Clear?}
    C -- "Web" --> D[Preview: confirm, edit or cancel]
    C -- "Telegram, yes" --> E[(Task or reminder)]
    C -- "Telegram, no" --> F[(Inbox, original words)]
    D --> E
    D -- "low confidence" --> F
    E -- "reminder is due" --> G[Telegram message]
```

- The model gets the current time and timezone, so it can resolve "tomorrow".
- On Telegram, a message goes to the inbox if confidence is below 0.8, if a reminder has no usable date, or if the
  date has passed.
- On the web nothing is saved until you confirm. A low-confidence result also offers the inbox.
- A question such as "what is due today?" is answered from your own data and changes nothing.

Code: [`ai/client.go`](backend/internal/ai/client.go), [`httpapi/telegram.go`](backend/internal/httpapi/telegram.go),
[`QuickCapture.tsx`](web/components/QuickCapture.tsx).

## Architecture

```mermaid
flowchart LR
    Web[Next.js web app] -- "REST + JWT" --> API
    TG[Telegram] -- "webhook + secret token" --> API
    subgraph Backend [Go backend]
        API[HTTP handlers] --> AI[ai.Client interface]
        Disp[Reminder dispatcher]
    end
    API --> DB[(PostgreSQL)]
    Disp -- "claims due reminders" --> DB
    Disp -- "sends message" --> TG
    AI --> P[OpenAI-compatible API]
    AI -. "fallback on error" .-> G[Gemini]
```

## Decisions worth a look

| Decision | Why | Where |
| --- | --- | --- |
| Reminders are claimed in Postgres before they are sent | A restart or a second instance cannot send the same reminder twice. If a send ends without a clear answer, it is not repeated: a possible miss was chosen over a duplicate. | [ADR-007](business/docs/adr/ADR-007.md), [tests](backend/internal/reminder/dispatcher_test.go) |
| One Go interface for every AI provider | Handlers do not know which model answers. If the first provider fails, Gemini gets the same request. | [`fallback.go`](backend/internal/ai/fallback.go), [tests](backend/internal/ai/fallback_test.go) |
| Model output is untrusted input | Dates, priority and confidence are checked in Go before anything is written. | [tests](backend/internal/httpapi/telegram_webhook_test.go) |
| API keys stay on the server | The browser only talks to the Go API. Keys are kept out of URLs and error messages. | [ADR-003](business/docs/adr/ADR-003.md), [test](backend/internal/ai/prompt_test.go) |
| The bot only writes to accounts that sent it `/start` | The REST API accepts any account id, so that alone must not make the bot message someone. | [`integrations.go`](backend/internal/store/integrations.go) |
| The demo replaces the API at one point in the client | The demo uses the same screens as the real app. | [ADR-008](business/docs/adr/ADR-008.md), [tests](web/lib/demo.test.ts) |

The project was built from written specs: requirements, a frozen end-to-end contract, and rules for the AI coding
agents that worked on it. They are in [`business/docs`](business/docs) (partly in Indonesian).

## Run the full app

You need Go 1.26, Node 24 and PostgreSQL 18.

```bash
createdb aiassist                              # or: docker compose up -d db
cp backend/.env.example backend/.env           # set JWT_SECRET and at least one AI key
./scripts/dev.sh                               # API on :8080, web on :3000
```

With the Docker database, use the second `DB_URL` shown in `.env.example`. API docs are at
<http://localhost:8080/swagger/index.html>. Without an AI key everything works except the AI features.

### Telegram

Create a bot with [@BotFather](https://t.me/BotFather), then set `TELEGRAM_BOT_TOKEN`, `TELEGRAM_BOT_USERNAME` and
`TELEGRAM_WEBHOOK_SECRET` in `backend/.env`. Register the webhook with the same secret:

```bash
curl "https://api.telegram.org/bot$TELEGRAM_BOT_TOKEN/setWebhook" \
  --data-urlencode "url=https://YOUR_HOST/webhooks/telegram" \
  --data-urlencode "secret_token=$TELEGRAM_WEBHOOK_SECRET"
```

Link your account under Settings → Telegram → Connect.

### Host only the demo

The demo works without the backend. The live demo is a static export on GitHub Pages: `npm run build:pages` in `web/`
writes it to `web/out`, and [`pages.yml`](.github/workflows/pages.yml) deploys it from `main`. On Vercel, import the repository and set the root directory to `web`;
[`web/vercel.json`](web/vercel.json) does the rest. Elsewhere, build `web/` with `NEXT_PUBLIC_DEMO_ONLY=true`. That
hides the sign-in link and sends `/login` to the demo.

## Tests

```bash
createdb aiassist_test
(cd backend && go test ./...)
(cd web && npm test && npm run lint && npm run build)
```

Backend tests run against a real PostgreSQL with a scripted AI client. No test calls a model or Telegram.

## What is not there yet

- **No iOS app.** The specs describe one, but no code exists. Offline use and push notifications belong to it.
- **The assistant chat is read-only.** New items come from quick capture, the forms or Telegram.
- **Processing an inbox item only shows the AI's reading.** It does not create the task yet.
- **One timezone per server** (`APP_TIMEZONE`), not per user.
- **Reminders are only delivered on Telegram**, and there are no recurring reminders.
- **Incoming Telegram updates are not deduplicated.** If Telegram repeats a webhook call, the item can be created twice.
- **No automated measure of model quality.** Tests cover what the app does with a model's answer, not how good it is.

## License

[MIT](LICENSE)
