"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken, type SearchResult } from "@/lib/api";
import { BellIcon, CalendarIcon, NotesIcon, SearchIcon } from "@/components/icons";
import { Empty, ErrorBanner, PageHeader, Spinner } from "@/components/ui";

function Highlight({ text, query }: { text: string; query: string }) {
  const idx = text.toLowerCase().indexOf(query.toLowerCase());
  if (idx === -1 || !query) return <>{text}</>;
  return (
    <>
      {text.slice(0, idx)}
      <mark className="rounded-sm bg-amber-300/40 px-0.5 text-foreground">{text.slice(idx, idx + query.length)}</mark>
      {text.slice(idx + query.length)}
    </>
  );
}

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
      <PageHeader title="Search" subtitle="Tasks, notes & reminders." />

      <form onSubmit={run} className="flex gap-2">
        <div className="relative flex-1">
          <SearchIcon className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Search…"
            className="w-full rounded-xl border border-line bg-surface py-3 pl-10 pr-3 text-sm outline-none transition-colors focus:border-primary"
          />
        </div>
        <button
          disabled={loading || !q.trim()}
          className="rounded-xl bg-primary px-5 text-sm font-medium text-white shadow-lg shadow-primary/25 disabled:opacity-50"
        >
          {loading ? <Spinner className="h-4 w-4" /> : "Go"}
        </button>
      </form>

      <ErrorBanner message={error} />

      {searched && total === 0 && (
        <Empty title={`No results for “${q}”`} hint="Try a different keyword." />
      )}

      {result && total > 0 && (
        <div className="space-y-4">
          {result.tasks.length > 0 && (
            <ResultGroup icon={<CalendarIcon className="h-4 w-4" />} title={`Tasks · ${result.tasks.length}`}>
              {result.tasks.map((t) => (
                <li key={t.id} className="rounded-xl border border-line bg-surface p-3">
                  <p className="text-sm font-medium">
                    <Highlight text={t.title} query={q} />
                  </p>
                  {t.description && (
                    <p className="mt-0.5 line-clamp-2 text-xs text-muted">
                      <Highlight text={t.description} query={q} />
                    </p>
                  )}
                  <p className="mt-1 text-[11px] capitalize text-muted">
                    {t.status} · {t.priority}
                    {t.dueDate ? ` · ${t.dueDate}` : ""}
                  </p>
                </li>
              ))}
            </ResultGroup>
          )}

          {result.reminders.length > 0 && (
            <ResultGroup icon={<BellIcon className="h-4 w-4" />} title={`Reminders · ${result.reminders.length}`}>
              {result.reminders.map((r) => (
                <li key={r.id} className="rounded-xl border border-line bg-surface p-3">
                  <p className="text-sm font-medium">
                    <Highlight text={r.title} query={q} />
                  </p>
                  <p className="mt-0.5 text-[11px] text-muted">
                    {new Date(r.remindAt).toLocaleString()}
                  </p>
                </li>
              ))}
            </ResultGroup>
          )}

          {result.notes.length > 0 && (
            <ResultGroup icon={<NotesIcon className="h-4 w-4" />} title={`Notes · ${result.notes.length}`}>
              {result.notes.map((n) => (
                <li key={n.id} className="rounded-xl border border-line bg-surface p-3">
                  <p className="text-sm font-medium">
                    <Highlight text={n.title || "Untitled"} query={q} />
                  </p>
                  <p className="mt-0.5 line-clamp-2 text-xs text-muted">
                    <Highlight text={n.content} query={q} />
                  </p>
                </li>
              ))}
            </ResultGroup>
          )}
        </div>
      )}
    </div>
  );
}

function ResultGroup({
  icon,
  title,
  children,
}: {
  icon: React.ReactNode;
  title: string;
  children: React.ReactNode;
}) {
  return (
    <section>
      <h2 className="mb-2 flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wide text-muted">
        {icon}
        {title}
      </h2>
      <ul className="space-y-2">{children}</ul>
    </section>
  );
}