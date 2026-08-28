"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken, type InboxItem } from "@/lib/api";

export default function InboxPage() {
  const router = useRouter();
  const [items, setItems] = useState<InboxItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [content, setContent] = useState("");
  const [processing, setProcessing] = useState<string | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
      return;
    }
    let active = true;
    (async () => {
      try {
        const data = await api.listInbox();
        if (active) setItems(data);
      } catch {
        if (active) setError("Could not load inbox");
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [router]);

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

  if (loading) return <div className="p-6 text-muted">Loading...</div>;

  return (
    <div className="space-y-4 p-4">
      <header>
        <h1 className="text-2xl font-semibold">Inbox</h1>
        <p className="text-muted">Capture first, organize automatically.</p>
      </header>

      <form onSubmit={addCapture} className="flex gap-2">
        <input
          value={content}
          onChange={(e) => setContent(e.target.value)}
          placeholder="+ Quick capture..."
          className="flex-1 rounded-xl border border-line bg-surface px-3 py-3 text-sm outline-none focus:border-primary"
        />
        <button className="rounded-xl bg-primary px-4 text-sm font-medium text-white">Add</button>
      </form>

      {error && <p className="text-sm text-danger">{error}</p>}

      {items.length === 0 ? (
        <div className="rounded-2xl border border-line bg-surface p-6 text-center text-sm text-muted">
          Nothing captured yet. Add a quick note above.
        </div>
      ) : (
        <ul className="space-y-2">
          {items.map((it) => (
            <li key={it.id} className="rounded-2xl border border-line bg-surface p-3">
              <div className="flex items-center justify-between gap-2">
                <span className="text-sm">{it.content}</span>
                <div className="flex shrink-0 gap-1.5">
                  {it.processingStatus === "unprocessed" && (
                    <button
                      onClick={() => processItem(it.id)}
                      disabled={processing === it.id}
                      className="rounded-lg bg-primary/10 px-2 py-1 text-xs text-primary"
                    >
                      {processing === it.id ? "..." : "Process AI"}
                    </button>
                  )}
                  <button
                    onClick={() => removeItem(it.id)}
                    className="rounded-lg border border-line px-2 py-1 text-xs text-danger"
                  >
                    Del
                  </button>
                </div>
              </div>
              {it.processingStatus === "processed" && it.aiResult && (
                <div className="mt-2 rounded-xl bg-muted/10 p-2 text-xs text-muted">
                  {typeof it.aiResult === "object" && it.aiResult.title
                    ? `→ ${it.aiResult.title}${it.aiResult.dueDate ? ` · ${it.aiResult.dueDate}` : ""}`
                    : "Processed"}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
