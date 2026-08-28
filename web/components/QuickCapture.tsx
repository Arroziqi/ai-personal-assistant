"use client";

import { useState } from "react";
import { api, type AiResult } from "@/lib/api";

// Builder remindAt RFC3339 dari date+time (atau hanya date → tengah hari).
function buildRemindAt(dueDate: string, dueTime?: string): string {
  if (dueTime) return `${dueDate}T${dueTime}:00Z`;
  return `${dueDate}T12:00:00Z`;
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
  const [raw, setRaw] = useState("");

  async function organize(e: React.FormEvent) {
    e.preventDefault();
    if (!text.trim()) return;
    setError("");
    setLoading(true);
    setPreview(null);
    try {
      const res = await api.organize(text.trim());
      setRaw(text.trim());
      setPreview(res);
    } catch (err) {
      setError(
        err instanceof Error && err.message.includes("503")
          ? "AI service unavailable — botol Gemini key belum di-set."
          : err instanceof Error
            ? err.message
            : "Could not parse capture",
      );
    } finally {
      setLoading(false);
    }
  }

  async function confirm() {
    setError("");
    try {
      if (!preview) return;
      const isReminder = preview.intent === "create_reminder" || preview.type === "reminder";
      if (isReminder && preview.dueDate) {
        await api.createReminder(preview.title || raw, buildRemindAt(preview.dueDate, preview.dueTime));
        onReminderCreated();
      } else {
        await api.createTask({
          title: preview.title || raw,
          priority: preview.priority || "medium",
          dueDate: preview.dueDate,
          dueTime: preview.dueTime,
        });
        onTaskCreated();
      }
      setPreview(null);
      setText("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    }
  }

  return (
    <div className="space-y-2">
      <form onSubmit={organize} className="flex gap-2">
        <input
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="+ Capture… (mis. 'remind me tomorrow to call Budi')"
          className="flex-1 rounded-xl border border-line bg-surface px-3 py-3 text-sm outline-none focus:border-primary"
        />
        <button
          disabled={loading}
          className="rounded-xl bg-primary px-4 text-sm font-medium text-white disabled:opacity-50"
        >
          {loading ? "..." : "AI"}
        </button>
      </form>

      {error && <p className="text-sm text-danger">{error}</p>}

      {preview && (
        <div className="rounded-2xl border border-line bg-surface p-3 text-sm">
          <p className="mb-1 font-medium">
            {preview.intent === "create_reminder" ? "Reminder" : "Task"}
            {preview.confidence !== undefined && preview.confidence < 0.8 && (
              <span className="ml-2 text-xs text-amber-500">needs confirmation</span>
            )}
          </p>
          <p className="text-muted">{preview.title || raw}</p>
          {(preview.dueDate || preview.dueTime) && (
            <p className="text-muted">
              {preview.dueDate} {preview.dueTime}
            </p>
          )}
          <div className="mt-2 flex gap-2">
            <button onClick={confirm} className="rounded-lg bg-primary px-3 py-1.5 text-xs text-white">
              Confirm
            </button>
            <button
              onClick={() => setPreview(null)}
              className="rounded-lg border border-line px-3 py-1.5 text-xs"
            >
              Cancel
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
