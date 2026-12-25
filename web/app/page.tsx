import Link from "next/link";
import { BellIcon, CheckIcon, ChatIcon, InboxIcon, NotesIcon, SearchIcon, SparklesIcon } from "@/components/icons";

const REPO = "https://github.com/Arroziqi/ai-personal-assistant";
// Set on deployments that have no backend: only the demo works there.
const DEMO_ONLY = process.env.NEXT_PUBLIC_DEMO_ONLY === "true";

const primary =
  "rounded-xl bg-primary px-6 py-3 text-center text-sm font-semibold text-white transition-opacity hover:opacity-90";
const secondary =
  "rounded-xl border border-line bg-surface px-6 py-3 text-center text-sm font-medium transition-colors hover:border-primary";

const EXAMPLES = [
  {
    text: "Remind me tomorrow at 10 AM to call Budi",
    Icon: BellIcon,
    kind: "Reminder",
    result: "Call Budi",
    detail: "Tomorrow, 10:00. Sent to you on Telegram.",
  },
  {
    text: "Update my portfolio",
    Icon: CheckIcon,
    kind: "Task",
    result: "Update portfolio",
    detail: "No date given, so none is added.",
  },
  {
    text: "Remind me about the dentist sometime next week",
    Icon: InboxIcon,
    kind: "Inbox",
    result: "Kept in your own words",
    detail: "The date is unclear, so you decide.",
  },
];

const FEATURES = [
  { Icon: ChatIcon, title: "Ask about your day", desc: "The assistant answers from your tasks, notes and reminders, and says so when the answer is not there." },
  { Icon: BellIcon, title: "Reminders on Telegram", desc: "Due reminders are sent by the bot. Delivery state is stored, so a restart does not repeat a message." },
  { Icon: NotesIcon, title: "Notes with summaries", desc: "Write in a rich text editor, then pull out the action items and turn them into tasks." },
  { Icon: SearchIcon, title: "One search box", desc: "Find a word across tasks, notes and reminders." },
];

export default function LandingPage() {
  return (
    <div className="min-h-full bg-background">
      <header className="border-b border-line">
        <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-3 md:px-6">
          <span className="flex items-center gap-2 font-semibold tracking-tight">
            <SparklesIcon className="h-5 w-5 text-primary" />
            AI Assistant
          </span>
          <nav className="flex items-center gap-5 text-sm text-muted">
            <a href={REPO} className="hover:text-foreground">GitHub</a>
            {!DEMO_ONLY && <Link href="/login" className="hover:text-foreground">Sign in</Link>}
          </nav>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-4 md:px-6">
        <section className="py-14 md:py-20">
          <h1 className="max-w-3xl text-balance text-4xl font-bold leading-tight tracking-tight md:text-5xl">
            Write it the way you would say it.
          </h1>
          <p className="mt-4 max-w-xl text-base leading-relaxed text-muted md:text-lg">
            Send a sentence from the web or Telegram. It becomes a task or a reminder, and anything unclear waits for
            you instead of being guessed.
          </p>
          <div className="mt-7 flex flex-col gap-3 sm:flex-row">
            <Link href="/demo" className={primary}>Try the demo</Link>
            <a href={REPO} className={secondary}>View the code</a>
          </div>
          <p className="mt-3 text-sm text-muted">No account needed. The demo uses sample data and scripted AI answers.</p>
        </section>

        <section aria-labelledby="examples" className="border-t border-line py-12">
          <h2 id="examples" className="text-2xl font-bold tracking-tight">What happens to a sentence</h2>
          <ul className="mt-6 divide-y divide-line rounded-2xl border border-line bg-surface">
            {EXAMPLES.map(({ text, Icon, kind, result, detail }) => (
              <li key={text} className="grid gap-3 p-4 md:grid-cols-2 md:items-center md:gap-8 md:p-5">
                <p className="w-fit rounded-2xl rounded-bl-sm bg-primary/10 px-4 py-2.5 text-sm">{text}</p>
                <div className="flex items-start gap-3">
                  <Icon className="mt-0.5 h-5 w-5 shrink-0 text-primary" />
                  <div className="text-sm">
                    <p className="font-medium">{kind}: {result}</p>
                    <p className="mt-0.5 text-muted">{detail}</p>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        </section>

        <section aria-labelledby="features" className="border-t border-line py-12">
          <h2 id="features" className="text-2xl font-bold tracking-tight">Also in the app</h2>
          <dl className="mt-6 grid gap-x-10 gap-y-7 sm:grid-cols-2">
            {FEATURES.map(({ Icon, title, desc }) => (
              <div key={title}>
                <dt className="flex items-center gap-2 font-semibold">
                  <Icon className="h-5 w-5 text-primary" />
                  {title}
                </dt>
                <dd className="mt-1.5 text-sm leading-relaxed text-muted">{desc}</dd>
              </div>
            ))}
          </dl>
        </section>
      </main>

      <footer className="border-t border-line">
        <div className="mx-auto flex max-w-5xl flex-wrap justify-between gap-3 px-4 py-6 text-sm text-muted md:px-6">
          <span>Go, Next.js, PostgreSQL and Telegram.</span>
          <Link href="/demo" className="hover:text-foreground">Open the demo</Link>
        </div>
      </footer>
    </div>
  );
}
