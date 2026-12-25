"use client";

import { useState } from "react";
import Link from "next/link";
import { DemoTag } from "@/components/Demo";
import { DateField, TimeField } from "@/components/ui";
import { api, type AiResult } from "@/lib/api";

type Kind = "reminder" | "task" | "note" | "question";

function kindOf(r: AiResult): Kind {
  if (r.intent === "answer") return "question";
  if (r.intent === "create_reminder" || r.type === "reminder") return "reminder";
  if (r.intent === "create_note" || r.type === "note") return "note";
  return "task";
}

type Props = {
  onTaskCreated: () => void;
  onReminderCreated: () => void;
};

export default function QuickCapture({ onTaskCreated, onReminderCreated }: Props) {
  const [text, setText] = useState("");
  const [preview, setPreview] = useState<AiResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState("");
  const [raw, setRaw] = useState("");

  async function organize(e: React.FormEvent) {
    e.preventDefault();
    if (!text.trim()) return;
    setError("");
    setDone("");
    setLoading(true);
    setPreview(null);
    try {
      const res = await api.organize(text.trim());
      setRaw(text.trim());
      setPreview(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not parse capture");
    } finally {
      setLoading(false);
    }
  }

  function finish(message: string) {
    setPreview(null);
    setText("");
    setDone(message);
  }

  async function confirm() {
    if (!preview) return;
    setError("");
    const title = preview.title?.trim() || raw;
    try {
      switch (kindOf(preview)) {
        case "reminder":
          if (!preview.dueDate) return;
          // Date and time are the user's local time; the API stores UTC.
          await api.createReminder(title, new Date(`${preview.dueDate}T${preview.dueTime || "12:00"}:00`).toISOString());
          onReminderCreated();
          finish("Reminder created.");
          break;
        case "note":
          await api.createNote(title, raw);
          finish("Note saved.");
          break;
        default:
          await api.createTask({
            title,
            priority: preview.priority || "medium",
            dueDate: preview.dueDate || undefined,
            dueTime: preview.dueTime || undefined,
          });
          onTaskCreated();
          finish("Task created.");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    }
  }

  async function saveToInbox() {
    setError("");
    try {
      await api.createInbox(raw, "web");
      finish("Saved to your inbox.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    }
  }

  const kind = preview ? kindOf(preview) : null;
  const unclear = preview !== null && (preview.confidence ?? 0) < 0.8;
  const edit = (changes: AiResult) => setPreview((p) => (p ? { ...p, ...changes } : p));

  return (
    <div className="space-y-2">
      <form onSubmit={organize} className="flex gap-2">
        <input
          value={text}
          onChange={(e) => setText(e.target.value)}
          aria-label="Quick capture"
          placeholder="Try: remind me tomorrow at 10 AM to call Budi"
          className="min-w-0 flex-1 rounded-xl border border-line bg-surface px-3 py-3 text-sm outline-none focus:border-primary"
        />
        <button
          disabled={loading}
          className="rounded-xl bg-primary px-4 text-sm font-medium text-white disabled:opacity-50"
        >
          {loading ? "..." : "Organize"}
        </button>
      </form>

      {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      {done && <p role="status" className="text-sm text-success">{done}</p>}

      {preview && kind === "question" && (
        <div className="rounded-2xl border border-line bg-surface p-3 text-sm">
          <DemoTag />
          This looks like a question.{" "}
          <Link href="/app/assistant" className="font-medium text-primary underline">
            Ask the assistant
          </Link>
        </div>
      )}

      {preview && kind !== "question" && (
        <div className="space-y-2 rounded-2xl border border-line bg-surface p-3 text-sm">
          <DemoTag />
          <p className="font-medium capitalize">
            {kind}
            {unclear && (
              <span className="ml-2 text-xs font-normal normal-case text-amber-700 dark:text-amber-400">
                Not sure about this one. Check it, or keep it in your inbox.
              </span>
            )}
          </p>
          <input
            value={preview.title ?? ""}
            onChange={(e) => edit({ title: e.target.value })}
            aria-label="Title"
            className="w-full rounded-xl border border-line bg-surface px-3 py-2.5 text-sm outline-none focus:border-primary"
          />
          {kind !== "note" && (
            <div className="grid grid-cols-2 gap-2">
              <DateField value={preview.dueDate ?? ""} onChange={(v) => edit({ dueDate: v })} label="Date" />
              <TimeField value={preview.dueTime ?? ""} onChange={(v) => edit({ dueTime: v })} />
            </div>
          )}
          <div className="flex flex-wrap gap-2">
            <button
              onClick={confirm}
              disabled={kind === "reminder" && !preview.dueDate}
              className="rounded-lg bg-primary px-3 py-1.5 text-xs text-white disabled:opacity-50"
            >
              Confirm
            </button>
            {unclear && (
              <button onClick={saveToInbox} className="rounded-lg border border-line px-3 py-1.5 text-xs">
                Save to inbox
              </button>
            )}
            <button onClick={() => setPreview(null)} className="rounded-lg border border-line px-3 py-1.5 text-xs">
              Cancel
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
