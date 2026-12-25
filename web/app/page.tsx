import Image from "next/image";
import Link from "next/link";
import { DEMO_ONLY } from "@/components/Demo";
import { SparklesIcon } from "@/components/icons";
import { LiveCapture } from "@/components/LiveCapture";
import assistantShot from "@/public/images/assistant.jpg";
import captureShot from "@/public/images/capture.jpg";

const REPO = "https://github.com/Arroziqi/ai-personal-assistant";
const file = (path: string) => `${REPO}/blob/main/${path}`;

const primary =
  "rounded-xl bg-primary px-6 py-3 text-center text-sm font-semibold text-white transition-opacity hover:opacity-90";
const secondary =
  "rounded-xl border border-line bg-surface px-6 py-3 text-center text-sm font-medium transition-colors hover:border-primary";
const link = "font-medium text-primary underline-offset-4 hover:underline";

const STEPS = [
  { title: "A sentence arrives", desc: "From the web app, or as a Telegram message to the bot." },
  { title: "A model reads it", desc: "It returns the intent, title, date, time and how sure it is." },
  { title: "Go checks the answer", desc: "Dates, priority and confidence are validated before anything is written." },
  { title: "It is filed", desc: "Clear items become tasks or reminders. Unclear ones wait in the inbox." },
  { title: "Telegram reminds you", desc: "When a reminder is due, the bot sends the message." },
];

const DELIVERY = [
  { event: "Telegram accepts the message", action: "Marked as sent, and never sent again." },
  { event: "The message certainly did not go out", action: "Tried again later with a growing delay, unless Telegram rejects it for good." },
  { event: "The server stops halfway", action: "Marked as unknown and not repeated: one possible miss instead of a duplicate." },
  { event: "Two servers run at once", action: "Each reminder is claimed in PostgreSQL first, so only one server sends it." },
];

const DECISIONS = [
  {
    title: "Any model behind one interface",
    desc: "Handlers do not know which provider answers. If the first one fails, Gemini gets the same request.",
    href: file("backend/internal/ai/fallback.go"),
    label: "fallback.go",
  },
  {
    title: "The assistant can only read",
    desc: "It answers from your tasks, notes and reminders, and is told to say so when the answer is not there.",
    href: file("backend/internal/ai/client.go"),
    label: "client.go",
  },
  {
    title: "Keys stay on the server",
    desc: "The browser only talks to the Go API. Keys are kept out of URLs and error messages.",
    href: file("business/docs/adr/ADR-003.md"),
    label: "ADR-003",
  },
  {
    title: "Specs before code",
    desc: "Requirements, decision records and an end-to-end contract are in the repository, next to the code.",
    href: `${REPO}/tree/main/business/docs`,
    label: "business/docs",
  },
];

const SHOTS = [
  { src: captureShot, alt: "Quick capture showing a reminder to call Budi, with its date and time, ready to confirm", title: "Check it before it is saved", desc: "Every field can be edited. Nothing is stored until you confirm." },
  { src: assistantShot, alt: "The assistant listing today's tasks, and saying it has no information about a tax report", title: "Ask about your day", desc: "Answers come from your own data. If it is not there, the assistant says so." },
];

export default function LandingPage() {
  return (
    <div className="min-h-full bg-background">
      <header className="border-b border-line">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-3 md:px-6">
          <span className="flex items-center gap-2 font-semibold tracking-tight">
            <SparklesIcon className="h-5 w-5 text-primary" />
            AI Assistant
          </span>
          <nav className="flex items-center gap-5 text-sm text-muted">
            <a href="#how" className="hidden hover:text-foreground sm:block">How it works</a>
            <a href="#delivery" className="hidden hover:text-foreground sm:block">Reliability</a>
            <a href={REPO} className="hover:text-foreground">GitHub</a>
            {!DEMO_ONLY && <Link href="/login" className="hover:text-foreground">Sign in</Link>}
            <Link href="/demo" className="font-semibold text-primary">Open demo</Link>
          </nav>
        </div>
      </header>

      <main>
        <section className="bg-linear-to-b from-primary/10 to-transparent">
          <div className="mx-auto grid max-w-6xl gap-10 px-4 py-12 md:px-6 md:py-20 lg:grid-cols-2 lg:items-center lg:gap-16">
            <div>
              <h1 className="text-balance text-4xl font-bold leading-[1.1] tracking-tight sm:text-5xl xl:text-6xl">
                Write it the way you would say it.
              </h1>
              <p className="mt-5 max-w-lg text-lg leading-relaxed text-muted">
                Send a sentence from the web or Telegram. It becomes a task or a reminder, and anything unclear waits
                for you instead of being guessed.
              </p>
              <div className="mt-8 flex flex-col gap-3 sm:flex-row">
                <Link href="/demo" className={primary}>Open the live demo</Link>
                <a href={REPO} className={secondary}>View the code</a>
              </div>
              <p className="mt-4 text-sm text-muted">No account needed. The demo uses sample data and scripted AI answers.</p>
            </div>
            <LiveCapture />
          </div>
        </section>

        <section aria-label="Screens" className="mx-auto grid max-w-6xl gap-10 px-4 py-14 md:grid-cols-2 md:px-6 md:py-20">
          {SHOTS.map(({ src, alt, title, desc }) => (
            <figure key={title}>
              <Image src={src} alt={alt} sizes="(min-width: 768px) 50vw, 100vw" className="rounded-2xl border border-line" />
              <figcaption className="mt-4">
                <span className="text-lg font-semibold">{title}</span>
                <span className="mt-1 block text-muted">{desc}</span>
              </figcaption>
            </figure>
          ))}
        </section>

        <section id="how" aria-labelledby="how-title" className="border-y border-line bg-surface">
          <div className="mx-auto max-w-6xl px-4 py-14 md:px-6 md:py-20">
            <h2 id="how-title" className="text-3xl font-bold tracking-tight">From a sentence to a Telegram message</h2>
            <ol className="mt-10 grid gap-8 md:grid-cols-5 md:gap-6">
              {STEPS.map(({ title, desc }, i) => (
                <li key={title} className="flex gap-4 md:block">
                  <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary">
                    {i + 1}
                  </span>
                  <div>
                    <h3 className="font-semibold md:mt-4">{title}</h3>
                    <p className="mt-1 text-sm leading-relaxed text-muted">{desc}</p>
                  </div>
                </li>
              ))}
            </ol>
          </div>
        </section>

        <section id="delivery" aria-labelledby="delivery-title" className="mx-auto grid max-w-6xl gap-8 px-4 py-14 md:px-6 md:py-20 lg:grid-cols-[2fr_3fr] lg:gap-16">
          <div>
            <h2 id="delivery-title" className="text-balance text-3xl font-bold tracking-tight">A reminder should not arrive twice</h2>
            <p className="mt-4 leading-relaxed text-muted">
              Delivery state lives in PostgreSQL, not in memory, so a restart continues where the last process stopped.
            </p>
            <p className="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-sm">
              <a href={file("business/docs/adr/ADR-007.md")} className={link}>Read the decision</a>
              <a href={file("backend/internal/reminder/dispatcher_test.go")} className={link}>See the tests</a>
            </p>
          </div>
          <dl className="divide-y divide-line border-y border-line">
            {DELIVERY.map(({ event, action }) => (
              <div key={event} className="grid gap-1 py-4 sm:grid-cols-2 sm:gap-6">
                <dt className="font-medium">{event}</dt>
                <dd className="text-muted">{action}</dd>
              </div>
            ))}
          </dl>
        </section>

        <section aria-labelledby="decisions" className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-14 md:px-6 md:py-20">
            <h2 id="decisions" className="text-3xl font-bold tracking-tight">Choices you can check in the code</h2>
            <ul className="mt-10 grid gap-x-12 gap-y-9 sm:grid-cols-2">
              {DECISIONS.map(({ title, desc, href, label }) => (
                <li key={title}>
                  <h3 className="text-lg font-semibold">{title}</h3>
                  <p className="mt-1.5 leading-relaxed text-muted">{desc}</p>
                  <a href={href} className={`${link} mt-2 inline-block text-sm`}>{label}</a>
                </li>
              ))}
            </ul>
          </div>
        </section>

        <section aria-labelledby="demo-title" className="border-t border-line bg-surface">
          <div className="mx-auto max-w-6xl px-4 py-14 md:px-6 md:py-20">
            <h2 id="demo-title" className="text-3xl font-bold tracking-tight">What the demo is, and is not</h2>
            <div className="mt-8 grid gap-8 md:grid-cols-2 md:gap-12">
              <div>
                <h3 className="font-semibold">Works in your browser</h3>
                <p className="mt-2 leading-relaxed text-muted">
                  The same screens as the full app: capture, confirm, tasks, reminders, inbox, notes, search and the
                  assistant. Your changes stay in this tab and disappear when you close it.
                </p>
              </div>
              <div>
                <h3 className="font-semibold">Simulated or switched off</h3>
                <p className="mt-2 leading-relaxed text-muted">
                  AI answers follow fixed rules and are labelled. The demo does not use the Go API, PostgreSQL, a
                  model or the Telegram bot, so no reminder is sent. The{" "}
                  <a href={`${REPO}#run-the-full-app`} className={link}>README</a> explains how to run them.
                </p>
              </div>
            </div>
            <Link href="/demo" className={`${primary} mt-10 inline-block`}>Open the live demo</Link>
          </div>
        </section>
      </main>

      <footer className="border-t border-line">
        <div className="mx-auto flex max-w-6xl flex-wrap justify-between gap-3 px-4 py-6 text-sm text-muted md:px-6">
          <span>Go, Next.js, PostgreSQL and Telegram. MIT license.</span>
          <a href={REPO} className="hover:text-foreground">GitHub</a>
        </div>
      </footer>
    </div>
  );
}
