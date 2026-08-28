"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken, type SearchResult } from "@/lib/api";

export default function SearchPage() {
  const router = useRouter();
  const [q, setQ] = useState("");
  const [result, setResult] = useState<SearchResult | null>(null);
  const [searched, setSearched] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
      return;
    }
  }, [router]);

  async function run(e: React.FormEvent) {
    e.preventDefault();
    if (!q.trim()) return;
    setLoading(true);
    setError("");
    setSearched(false);
    try {
      setResult(await api.search(q.trim()));
      setSearched(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not search");
    } finally {
      setLoading(false);
    }
  }

  const total = result
    ? result.tasks.length + result.notes.length + result.reminders.length
    : 0;

  return (
    <div className="space-y-4 p-4">
      <header>
        <h1 className="text-2xl font-semibold">Search</h1>
        <p className="text-muted">Cari task, notes, reminder.</p>
      </header>

      <form onSubmit={run} className="flex gap-2">
        <input
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="Search 'portfolio'..."
          className="flex-1 rounded-xl border border-line bg-surface px-3 py-3 text-sm outline-none focus:border-primary"
        />
        <button
          disabled={loading}
          className="rounded-xl bg-primary px-4 text-sm font-medium text-white disabled:opacity-50"
        >
          {loading ? "..." : "Search"}
        </button>
      </form>

      {error && <p className="text-sm text-danger">{error}</p>}

      {searched && total === 0 && (
        <div className="rounded-2xl border border-line bg-surface p-6 text-center text-sm text-muted">
          No results for &quot;{q}&quot;.
        </div>
      )}

      {result && total > 0 && (
        <div className="space-y-4 text-sm">
          {result.tasks.length > 0 && (
            <section>
              <h2 className="mb-1 font-medium">Tasks</h2>
              <ul className="space-y-1">
                {result.tasks.map((t) => (
                  <li key={t.id} className="rounded-xl border border-line bg-surface p-2">
                    {t.title} <span className="text-muted capitalize">· {t.status}</span>
                  </li>
                ))}
              </ul>
            </section>
          )}
          {result.notes.length > 0 && (
            <section>
              <h2 className="mb-1 font-medium">Notes</h2>
              <ul className="space-y-1">
                {result.notes.map((n) => (
                  <li key={n.id} className="rounded-xl border border-line bg-surface p-2">
                    <span className="font-medium">{n.title || "Untitled"}</span>
                    <p className="text-muted">{n.content}</p>
                  </li>
                ))}
              </ul>
            </section>
          )}
          {result.reminders.length > 0 && (
            <section>
              <h2 className="mb-1 font-medium">Reminders</h2>
              <ul className="space-y-1">
                {result.reminders.map((r) => (
                  <li key={r.id} className="rounded-xl border border-line bg-surface p-2">
                    {r.title} <span className="text-muted">· {new Date(r.remindAt).toLocaleString()}</span>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </div>
      )}
    </div>
  );
}
