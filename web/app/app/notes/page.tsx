"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken, type Extracted, type Note, type Summary } from "@/lib/api";
import { ArrowLeftIcon, PlusIcon, SparklesIcon, TrashIcon } from "@/components/icons";
import { DemoTag } from "@/components/Demo";
import { Empty, ErrorBanner } from "@/components/ui";
import TipTapEditor from "@/components/NoteEditor";

function stripHtml(html: string): string {
  if (!html) return "";
  // textContent joins blocks without a separator, which would glue sentences together.
  const doc = new DOMParser().parseFromString(html.replace(/<\/(p|h[1-6]|li|blockquote|pre)>|<br\s*\/?>/gi, "$&\n"), "text/html");
  return (doc.body.textContent || "").replace(/[ \t]+\n/g, "\n").replace(/\n{3,}/g, "\n\n").trim();
}

function fmtDate(iso: string): string {
  const d = new Date(iso);
  const now = new Date();
  if (d.toDateString() === now.toDateString()) {
    return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  }
  return d.toLocaleDateString(undefined, { day: "numeric", month: "short" });
}

export default function NotesPage() {
  const router = useRouter();
  const [notes, setNotes] = useState<Note[]>([]);
  const [view, setView] = useState<"list" | "edit">("list");
  const [note, setNote] = useState<Note | null>(null);
  const [title, setTitle] = useState("");
  const [html, setHtml] = useState("");
  const htmlRef = useRef("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [savedAt, setSavedAt] = useState("");
  const [summary, setSummary] = useState<Summary | null>(null);
  const [extracted, setExtracted] = useState<Extracted | null>(null);
  const [aiLoading, setAiLoading] = useState(false);
  const skipNext = useRef(false);

  const load = useCallback(async () => setNotes(await api.listNotes()), []);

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
        if (active) setError("Could not load notes");
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [router, load]);

  const save = useCallback(async () => {
    const stripped = stripHtml(html);
    if (note === null && !stripped && !title.trim()) return;
    setError("");
    try {
      if (note === null) {
        // simpan HTML mentah agar heading/list/style kepertahankan
        const created = await api.createNote(title, html || title || stripped);
        setNote(created);
        await load();
        return;
      }
      const updated = await api.updateNote(note.id, { title, content: html || stripped });
      setNote(updated);
      setSavedAt(new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save note");
    }
  }, [note, title, html, load]);

  const handleEditorChange = useCallback((nextHtml: string) => {
    htmlRef.current = nextHtml;
    setHtml(nextHtml);
  }, []);

  useEffect(() => {
    if (view !== "edit") return;
    if (skipNext.current) {
      skipNext.current = false;
      return;
    }
    const t = setTimeout(save, 800);
    return () => clearTimeout(t);
  }, [title, html, view, save]);

  function openNote(n: Note) {
    skipNext.current = true;
    setNote(n);
    setTitle(n.title);
    setHtml(n.content);
    setSummary(null);
    setExtracted(null);
    setError("");
    setSavedAt("");
    setView("edit");
  }

  async function startNew() {
    skipNext.current = true;
    setNote(null);
    setTitle("");
    setHtml("");
    setSummary(null);
    setExtracted(null);
    setError("");
    setSavedAt("");
    setView("edit");
  }

  async function goBack() {
    if (view === "edit" && (htmlRef.current.trim() || title.trim())) {
      try {
        await save();
      } catch {
        /* keep editing on save failure */
      }
    }
    try {
      await load();
    } catch {
      /* stay */
    }
    setView("list");
    setNote(null);
    setTitle("");
    setHtml("");
  }

  async function removeNote() {
    if (!note) return;
    setError("");
    try {
      await api.deleteNote(note.id);
      setNote(null);
      setTitle("");
      setHtml("");
      await load();
      setView("list");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete");
    }
  }

  async function aiSummarize() {
    const body = stripHtml(html);
    if (!note || !body) return;
    setAiLoading(true);
    setError("");
    setSummary(null);
    try {
      const s = await api.summarize(body);
      setSummary(s);
      if (s.keyPoints[0] && !title.trim()) {
        const updated = await api.updateNote(note.id, { title: s.keyPoints[0] });
        skipNext.current = true;
        setNote(updated);
        setTitle(s.keyPoints[0]);
        await load();
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "AI unavailable");
    } finally {
      setAiLoading(false);
    }
  }

  async function aiExtract() {
    const body = stripHtml(html);
    if (!note || !body) return;
    setAiLoading(true);
    setError("");
    setExtracted(null);
    try {
      setExtracted(await api.extract(body));
    } catch (err) {
      setError(err instanceof Error ? err.message : "AI unavailable");
    } finally {
      setAiLoading(false);
    }
  }

  if (loading) return <div className="p-6 text-muted">Loading…</div>;

  if (view === "edit") {
    return (
      <div className="flex min-h-[calc(100dvh-3.5rem)] flex-col">
        <header className="sticky top-0 z-10 flex items-center gap-2 border-b border-line bg-background px-3 py-2">
          <button
            onClick={goBack}
            className="flex items-center gap-1 rounded-lg px-2 py-1.5 text-sm font-medium text-muted hover:bg-muted/10 hover:text-foreground"
          >
            <ArrowLeftIcon className="h-4 w-4" />
            Notes
          </button>
          <div className="ml-auto flex items-center gap-3">
            {savedAt && <span className="text-xs text-muted">Saved {savedAt}</span>}
            {error && <span className="text-xs text-danger">Save failed</span>}
            <button
              onClick={removeNote}
              className="flex h-9 w-9 items-center justify-center rounded-lg text-danger hover:bg-danger/10"
              aria-label="Delete note"
            >
              <TrashIcon className="h-4 w-4" />
            </button>
          </div>
        </header>

        <div className="mx-auto w-full max-w-3xl">
          <div className="px-5 pt-6 pb-4">
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Add a title…"
              className="note-title w-full bg-transparent text-[26px] font-semibold tracking-tight text-foreground outline-none placeholder:text-muted/50"
            />
          </div>

          <div className="mx-5 border-t border-dashed border-line" />

          <div className="flex-1 px-2 pt-2">
            <TipTapEditor
              key={note?.id ?? "new"}
              content={html}
              onChange={handleEditorChange}
            />
          </div>
        </div>

        <footer className="sticky bottom-0 z-10 flex flex-wrap items-center gap-2 border-t border-line bg-background px-4 py-2">
          <button
            onClick={aiSummarize}
            disabled={aiLoading || !note}
            className="flex items-center gap-1.5 rounded-lg bg-primary/10 px-3 py-2 text-xs font-medium text-primary disabled:opacity-50"
          >
            <SparklesIcon className="h-4 w-4" />
            {aiLoading ? "Working…" : "Summarize"}
          </button>
          <button
            onClick={aiExtract}
            disabled={aiLoading || !note}
            className="flex items-center gap-1.5 rounded-lg bg-primary/10 px-3 py-2 text-xs font-medium text-primary disabled:opacity-50"
          >
            <SparklesIcon className="h-4 w-4" />
            Extract actions
          </button>
        </footer>

        {summary && (
          <div className="mx-4 mb-4 rounded-2xl border border-line bg-muted/5 p-3 text-sm">
            <DemoTag />
            <p className="font-semibold">Summary</p>
            <p className="mt-1 text-muted">{summary.summary}</p>
            {summary.actionItems.length > 0 && (
              <p className="mt-2 text-xs text-muted">Action items: {summary.actionItems.join(", ")}</p>
            )}
          </div>
        )}

        {extracted && (
          <div className="mx-4 mb-4 rounded-2xl border border-line bg-muted/5 p-3 text-sm">
            <DemoTag />
            <p className="font-semibold">Extracted</p>
            {extracted.people.length > 0 && <p className="mt-1 text-muted">People: {extracted.people.join(", ")}</p>}
            {extracted.dates.length > 0 && <p className="text-muted">Dates: {extracted.dates.join(", ")}</p>}
            {extracted.actionItems.map((a, i) => (
              <div key={i} className="mt-1.5 flex items-center justify-between gap-2">
                <span className="text-muted">• {a}</span>
                <button
                  onClick={async () => {
                    try {
                      await api.createTask({ title: a, priority: "medium" });
                      setError("");
                    } catch (err) {
                      setError(err instanceof Error ? err.message : "Could not create task");
                    }
                  }}
                  className="shrink-0 rounded-md bg-primary/10 px-2 py-1 text-xs text-primary"
                >
                  → task
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
    );
  }

  return (
    <div className="p-4">
      <div className="mb-4 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Notes</h1>
          <p className="mt-0.5 text-sm text-muted">
            {notes.length} note{notes.length !== 1 ? "s" : ""}
          </p>
        </div>
        <button
          onClick={startNew}
          className="flex h-11 w-11 items-center justify-center rounded-2xl bg-primary text-white shadow-lg shadow-primary/25 transition-transform active:scale-95"
          aria-label="New note"
        >
          <PlusIcon className="h-5 w-5" />
        </button>
      </div>

      <ErrorBanner message={error} />

      {notes.length === 0 ? (
        <Empty
          title="No notes yet"
          hint="Notes are your collection — write freely."
          action={
            <button
              onClick={startNew}
              className="rounded-xl bg-primary px-4 py-2 text-sm font-medium text-white"
            >
              + New Note
            </button>
          }
        />
      ) : (
        <ul className="grid grid-cols-2 gap-2 lg:grid-cols-3">
          {notes.map((n) => (
            <li key={n.id}>
              <button
                onClick={() => openNote(n)}
                className="group flex h-full w-full flex-col items-start rounded-2xl border border-line bg-surface p-3 text-left shadow-sm transition-all hover:-translate-y-0.5 hover:border-primary hover:shadow-md"
              >
                <p className="line-clamp-1 w-full text-sm font-semibold">
                  {n.title || stripHtml(n.content).split("\n")[0] || "Untitled"}
                </p>
                {n.title && (
                  <p className="mt-1 line-clamp-3 w-full whitespace-pre-wrap text-xs leading-relaxed text-muted">
                    {stripHtml(n.content)}
                  </p>
                )}
                <span className="mt-2 text-[10px] text-muted/70">{fmtDate(n.updatedAt)}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}