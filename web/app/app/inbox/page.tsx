"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken, type InboxItem } from "@/lib/api";
import { PlusIcon, SparklesIcon, TrashIcon } from "@/components/icons";
import { ConfirmSheet, Empty, ErrorBanner, PageHeader, Spinner } from "@/components/ui";

function sourceLabel(src: string) {
  switch (src) {
    case "telegram":
      return "Telegram";
    case "ios":
    case "web":
      return "Web";
    default:
      return src || "Web";
  }
}

function aiLabel(it: InboxItem): string {
  const r = it.aiResult;
  if (r && typeof r === "object") {
    const a = r as Record<string, unknown>;
    const type = a.type === "reminder" ? "Reminder" : "Task";
    const title = typeof a.title === "string" && a.title ? a.title : "";
    const when = typeof a.dueDate === "string" && a.dueDate ? ` · ${a.dueDate}${a.dueTime ? ` ${a.dueTime}` : ""}` : "";
    return `${type}: ${title || "…"}${when}`;
  }
  return "Processed";
}

export default function InboxPage() {
  const router = useRouter();
  const [items, setItems] = useState<InboxItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [content, setContent] = useState("");
  const [processing, setProcessing] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [deleting, setDeleting] = useState<InboxItem | null>(null);

  const load = useCallback(async () => setItems(await api.listInbox()), []);

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
      return;
    }
    let active = true;
    (async () => {
      try {
        if (active) await load();
      } catch {
        if (active) setError("Could not load inbox");
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [router, load]);

  async function addCapture(e: React.FormEvent) {
    e.preventDefault();
    if (!content.trim()) return;
    setError("");
    try {
      const item = await api.createInbox(content.trim());
      setItems((prev) => [item, ...prev]);
      setContent("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not capture");
    }
  }

  async function processItem(id: string) {
    setProcessing(id);
    setError("");
    try {
      const updated = await api.processInbox(id);
      setItems((prev) => prev.map((x) => (x.id === id ? updated : x)));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not process");
    } finally {
      setProcessing(null);
    }
  }

  async function removeItem(id: string) {
    setError("");
    try {
      await api.deleteInbox(id);
      setItems((prev) => prev.filter((x) => x.id !== id));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete");
    }
  }

  if (loading) return <div className="p-6 text-muted">Loading…</div>;

  return (
    <div className="space-y-4 p-4">
      <PageHeader
        title="Inbox"
        subtitle={`${items.length} capture${items.length !== 1 ? "s" : ""}`}
      />

      <form onSubmit={addCapture} className="flex gap-2">
        <input
          value={content}
          onChange={(e) => setContent(e.target.value)}
          placeholder="Capture anything…"
          className="flex-1 rounded-xl border border-line bg-surface px-3.5 py-3 text-sm outline-none transition-colors focus:border-primary"
        />
        <button
          className="flex h-[46px] w-[46px] shrink-0 items-center justify-center rounded-xl bg-primary text-white shadow-lg shadow-primary/25 transition-transform active:scale-95"
          aria-label="Add capture"
        >
          <PlusIcon className="h-5 w-5" />
        </button>
      </form>

      <ErrorBanner message={error} />

      {items.length === 0 ? (
        <Empty
          title="Nothing captured yet"
          hint="Write above, or send it from Telegram — organize later."
        />
      ) : (
        <ul className="space-y-2.5">
          {items.map((it) => {
            const done = it.processingStatus === "processed";
            return (
              <li key={it.id} className="rounded-2xl border border-line bg-surface p-3 shadow-sm">
                <div className="flex items-start justify-between gap-2">
                  <p className={`flex-1 whitespace-pre-wrap text-sm ${done ? "text-foreground" : "font-medium"}`}>
                    {it.content}
                  </p>
                  <div className="flex shrink-0 items-center gap-1.5">
                    {!done ? (
                      <button
                        onClick={() => processItem(it.id)}
                        disabled={processing === it.id}
                        className="flex items-center gap-1.5 rounded-lg bg-primary/10 px-2.5 py-1.5 text-xs font-medium text-primary disabled:opacity-60"
                      >
                        {processing === it.id ? (
                          <Spinner className="h-3 w-3" />
                        ) : (
                          <SparklesIcon className="h-3.5 w-3.5" />
                        )}
                        {processing === it.id ? "Working" : "AI"}
                      </button>
                    ) : (
                      <span className="rounded-full bg-success/10 px-2.5 py-1 text-[11px] font-medium text-success">
                        Processed
                      </span>
                    )}
                    <button
                      onClick={() => setDeleting(it)}
                      className="flex h-7 w-7 items-center justify-center rounded-lg text-muted hover:bg-danger/10 hover:text-danger"
                      aria-label="Delete"
                    >
                      <TrashIcon className="h-4 w-4" />
                    </button>
                  </div>
                </div>

                <div className="mt-2 flex items-center gap-2">
                  <span className="rounded-md bg-muted/10 px-2 py-0.5 text-[10px] uppercase tracking-wide text-muted">
                    {sourceLabel(it.source)}
                  </span>
                  {done && it.aiResult && (
                    <span className="truncate rounded-md bg-muted/10 px-2 py-0.5 text-[11px] text-muted">
                      {aiLabel(it)}
                    </span>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}

      <ConfirmSheet
        open={deleting !== null}
        onClose={() => setDeleting(null)}
        onConfirm={() => deleting && removeItem(deleting.id)}
        title="Delete capture?"
        message={deleting ? `“${deleting.content.slice(0, 60)}…” will be removed from your inbox.` : ""}
      />
    </div>
  );
}