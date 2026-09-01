import Link from "next/link";
import {
  BellIcon,
  ChatIcon,
  HomeIcon,
  InboxIcon,
  NotesIcon,
  SearchIcon,
  SparklesIcon,
} from "@/components/icons";

export default function LandingPage() {
  return (
    <div className="min-h-full bg-background">
      {/* Top nav */}
      <header className="sticky top-0 z-30 border-b border-line bg-background/80 backdrop-blur">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-3 md:px-6">
          <Link href="/" className="flex items-center gap-2" aria-label="AI Assistant">
            <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-primary/10 text-primary">
              <SparklesIcon className="h-5 w-5" />
            </span>
            <span className="text-lg font-semibold tracking-tight">AI Assistant</span>
          </Link>
          <div className="flex items-center gap-2">
            <Link
              href="/login"
              className="rounded-xl px-4 py-2 text-sm font-medium text-muted transition-colors hover:text-foreground"
            >
              Sign in
            </Link>
            <Link
              href="/register"
              className="rounded-xl bg-primary px-4 py-2 text-sm font-medium text-white shadow-lg shadow-primary/25 transition-transform hover:-translate-y-0.5"
            >
              Get started
            </Link>
          </div>
        </div>
      </header>

      {/* Hero */}
      <section className="mx-auto max-w-6xl px-4 py-16 md:px-6 md:py-24">
        <div className="mx-auto max-w-3xl text-center">
          <span className="inline-flex items-center gap-1.5 rounded-full border border-line bg-surface px-3 py-1 text-xs font-medium text-muted">
            <SparklesIcon className="h-3.5 w-3.5 text-primary" />
            Just tell your assistant
          </span>
          <h1 className="mt-6 text-4xl font-bold leading-tight tracking-tight md:text-6xl">
            Your tasks, notes & reminders,{" "}
            <span className="text-primary">on autopilot</span>.
          </h1>
          <p className="mx-auto mt-5 max-w-xl text-base text-muted md:text-lg">
            Capture in plain words. AI organizes everything into tasks, notes, and
            reminders — across your phone and desktop.
          </p>
          <div className="mt-8 flex flex-col items-center justify-center gap-3 sm:flex-row">
            <Link
              href="/register"
              className="w-full rounded-2xl bg-primary px-8 py-3.5 text-center text-base font-semibold text-white shadow-lg shadow-primary/30 transition-transform hover:-translate-y-0.5 sm:w-auto"
            >
              Start free
            </Link>
            <Link
              href="/login"
              className="w-full rounded-2xl border border-line px-8 py-3.5 text-center text-base font-medium transition-colors hover:bg-muted/5 sm:w-auto"
            >
              Sign in
            </Link>
          </div>
        </div>

        {/* Hero mock */}
        <div className="mx-auto mt-14 max-w-4xl">
          <div className="grid gap-3 rounded-3xl border border-line bg-surface p-4 shadow-xl md:grid-cols-3">
            <div className="rounded-2xl border border-line bg-background p-4">
              <p className="mb-2 flex items-center gap-1.5 text-xs font-medium text-muted">
                <HomeIcon className="h-4 w-4" /> Today
              </p>
              <ul className="space-y-2 text-sm">
                {["Submit invoice", "Gym 6pm", "Call Budi"].map((t) => (
                  <li key={t} className="flex items-center gap-2">
                    <span className="h-4 w-4 shrink-0 rounded-full border border-line" />
                    {t}
                  </li>
                ))}
              </ul>
            </div>
            <div className="rounded-2xl border border-line bg-background p-4">
              <p className="mb-2 flex items-center gap-1.5 text-xs font-medium text-muted">
                <NotesIcon className="h-4 w-4" /> Notes
              </p>
              <div className="space-y-2 text-sm">
                <div className="h-2.5 w-3/4 rounded bg-muted/15" />
                <div className="h-2.5 w-full rounded bg-muted/10" />
                <div className="h-2.5 w-5/6 rounded bg-muted/10" />
              </div>
            </div>
            <div className="rounded-2xl border border-line bg-background p-4">
              <p className="mb-2 flex items-center gap-1.5 text-xs font-medium text-muted">
                <BellIcon className="h-4 w-4" /> Reminders
              </p>
              <ul className="space-y-2 text-sm">
                {["Water plants tomorrow", "Renew domain"].map((t) => (
                  <li key={t} className="rounded-lg bg-muted/5 px-2 py-1.5">
                    {t}
                  </li>
                ))}
              </ul>
            </div>
          </div>
        </div>
      </section>

      {/* Features */}
      <section className="border-y border-line bg-surface">
        <div className="mx-auto max-w-6xl px-4 py-16 md:px-6">
          <h2 className="text-center text-2xl font-bold tracking-tight md:text-3xl">
            One assistant for everything
          </h2>
          <p className="mx-auto mt-3 max-w-lg text-center text-muted">
            A complete workspace to capture and organize your life.
          </p>
          <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <Feature
              icon={<InboxIcon className="h-6 w-6" />}
              title="Smart capture"
              desc="Type a sentence in plain language — AI turns it into the right task, note, or reminder automatically."
            />
            <Feature
              icon={<ChatIcon className="h-6 w-6" />}
              title="Context-aware assistant"
              desc="Chat with an AI that actually knows your tasks and notes, and can create things on your behalf."
            />
            <Feature
              icon={<SearchIcon className="h-6 w-6" />}
              title="Instant search"
              desc="Find any task, note, or reminder across your whole account in one box."
            />
            <Feature
              icon={<NotesIcon className="h-6 w-6" />}
              title="Rich notes"
              desc="Write with headings, lists, and to-dos in a distraction-free full-page editor."
            />
            <Feature
              icon={<BellIcon className="h-6 w-6" />}
              title="Stay on time"
              desc="Set reminders naturally and get notified when it matters."
            />
            <Feature
              icon={<SparklesIcon className="h-6 w-6" />}
              title="AI summaries"
              desc="Summarize notes and extract action items with one tap."
            />
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className="mx-auto max-w-6xl px-4 py-20 text-center md:px-6">
        <h2 className="text-2xl font-bold tracking-tight md:text-4xl">
          Stop chasing your to-dos.
        </h2>
        <p className="mx-auto mt-3 max-w-md text-muted">
          Let the assistant handle the busywork. Sign up in seconds.
        </p>
        <Link
          href="/register"
          className="mt-8 inline-block rounded-2xl bg-primary px-8 py-3.5 text-base font-semibold text-white shadow-lg shadow-primary/30 transition-transform hover:-translate-y-0.5"
        >
          Get started free
        </Link>
      </section>

      <footer className="border-t border-line">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-3 px-4 py-6 text-sm text-muted md:flex-row md:px-6">
          <span>© {new Date().getFullYear()} AI Assistant</span>
          <div className="flex gap-4">
            <Link href="/login" className="hover:text-foreground">Sign in</Link>
            <Link href="/register" className="hover:text-foreground">Register</Link>
          </div>
        </div>
      </footer>
    </div>
  );
}

function Feature({
  icon,
  title,
  desc,
}: {
  icon: React.ReactNode;
  title: string;
  desc: string;
}) {
  return (
    <div className="rounded-2xl border border-line bg-background p-5 transition-shadow hover:shadow-md">
      <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
        {icon}
      </span>
      <h3 className="mt-4 text-base font-semibold">{title}</h3>
      <p className="mt-1.5 text-sm leading-relaxed text-muted">{desc}</p>
    </div>
  );
}