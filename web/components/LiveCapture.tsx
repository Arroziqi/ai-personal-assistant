"use client";

import { useState, useSyncExternalStore } from "react";
import Link from "next/link";
import { demoOrganize } from "@/lib/demo";
import { BellIcon, ChatIcon, CheckIcon, InboxIcon } from "@/components/icons";

const EXAMPLES = [
  { label: "Clear", text: "Remind me tomorrow at 10 AM to call Budi" },
  { label: "No date", text: "Update my portfolio" },
  { label: "Vague", text: "Remind me about the dentist sometime next week" },
  { label: "Question", text: "What is due today?" },
];

// Dates depend on the visitor's clock, so they are filled in after hydration.
let openedAt: Date | undefined;
const noSubscription = () => () => {};
const getOpenedAt = () => (openedAt ??= new Date());

function read(text: string, now: Date) {
  const r = demoOrganize(text, now);
  const reminder = r.intent === "create_reminder";
  const fields = [
    { name: "Title", value: r.title },
    {
      name: "Date",
      value:
        r.dueDate &&
        new Date(`${r.dueDate}T00:00:00`).toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" }),
    },
    { name: "Time", value: r.dueTime },
  ];
  if (r.intent === "answer") {
    return { Icon: ChatIcon, kind: "Question", next: "The assistant answers from your own data. Nothing is saved.", fields: [] };
  }
  if ((r.confidence ?? 0) < 0.8) {
    return { Icon: InboxIcon, kind: "Not sure", next: "Fill in the gap, or keep your exact words in the inbox.", fields };
  }
  return reminder
    ? { Icon: BellIcon, kind: "Reminder", next: "You confirm it. The full app then sends it on Telegram when it is due.", fields }
    : { Icon: CheckIcon, kind: "Task", next: "You confirm it, then it is on your list.", fields };
}

/** Landing page sample of quick capture. Uses the demo's scripted rules and saves nothing. */
export function LiveCapture() {
  const [text, setText] = useState(EXAMPLES[0].text);
  const now = useSyncExternalStore(noSubscription, getOpenedAt, () => undefined);
  const result = now && text.trim() ? read(text, now) : null;

  return (
    <div className="rounded-3xl border border-line bg-surface p-4 shadow-xl shadow-primary/10 sm:p-6">
      <label htmlFor="live-capture" className="text-sm font-semibold">
        Type a plan, in your own words
      </label>
      <textarea
        id="live-capture"
        rows={2}
        maxLength={160}
        value={text}
        onChange={(e) => setText(e.target.value)}
        className="mt-2 w-full resize-none rounded-xl border border-line bg-background px-3.5 py-3 text-base outline-none focus:border-primary"
      />
      <div className="mt-2 flex flex-wrap gap-2" role="group" aria-label="Examples">
        {EXAMPLES.map((e) => (
          <button
            key={e.label}
            type="button"
            aria-pressed={text === e.text}
            onClick={() => setText(e.text)}
            className="rounded-full border border-line px-3 py-1.5 text-xs font-medium text-muted transition-colors hover:border-primary hover:text-foreground aria-pressed:border-primary aria-pressed:bg-primary/10 aria-pressed:text-primary"
          >
            {e.label}
          </button>
        ))}
      </div>

      <div className="mt-5 min-h-56 border-t border-line pt-5">
        {result ? (
          <>
            <p className="flex items-center gap-2 text-lg font-semibold" aria-live="polite">
              <result.Icon className="h-5 w-5 text-primary" />
              {result.kind}
            </p>
            {result.fields.length > 0 && (
              <dl className="mt-3 divide-y divide-line text-sm">
                {result.fields.map(({ name, value }) => (
                  <div key={name} className="flex gap-4 py-2">
                    <dt className="w-12 shrink-0 text-muted">{name}</dt>
                    <dd className={value ? "min-w-0 break-words font-medium" : "text-muted"}>{value || "Left empty, not guessed"}</dd>
                  </div>
                ))}
              </dl>
            )}
            <p className="mt-3 text-sm text-muted">{result.next}</p>
          </>
        ) : (
          <p className="text-sm text-muted">{now ? "Write something, or pick an example." : "Reading the sentence…"}</p>
        )}
      </div>
      <p className="mt-4 text-xs text-muted">
        Scripted rules in your browser, not a model.{" "}
        <Link href="/demo" className="font-medium text-primary underline">
          Try the whole flow in the demo
        </Link>
      </p>
    </div>
  );
}
