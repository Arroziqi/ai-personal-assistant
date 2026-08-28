"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken, type Extracted, type Note, type Summary } from "@/lib/api";

export default function NotesPage() {
  const router = useRouter();
  const [notes, setNotes] = useState<Note[]>([]);
  const [selected, setSelected] = useState<Note | null>(null);
  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");
  const [newContent, setNewContent] = useState("");
  const [loading, setLoading] = useState(true);
  const [aiLoading, setAiLoading] = useState(false);
  const [error, setError] = useState("");
  const [summary, setSummary] = useState<Summary | null>(null);
  const [extracted, setExtracted] = useState<Extracted | null>(null);
  const [done, setDone] = useState("");

  const load = async () => setNotes(await api.listNotes());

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
  }, [router]);

  function pick(n: Note) {
    setSelected(n);
    setTitle(n.title);
    setContent(n.content);
    setSummary(null);
    setExtracted(null);
    setError("");
    setDone("");
  }

  async function createNote(e: React.FormEvent) {
    e.preventDefault();
    if (!newContent.trim()) return;
    setError("");
    try {
      await api.createNote("", newContent.trim());
      setNewContent("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create note");
    }
  }

  async function saveNote() {
    if (!selected) return;
    setError("");
    try {
      const updated = await api.updateNote(selected.id, { title, content });
      setSelected(updated);
      await load();
      setDone("Saved");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    }
  }

  async function aiTitleAndSummarize() {
    if (!selected) return;
    setAiLoading(true);
    setError("");
    setSummary(null);
    try {
      const s = await api.summarize(content);
      setSummary(s);
      if (s.keyPoints[0] && !title.trim()) {
        const updated = await api.updateNote(selected.id, { title: s.keyPoints[0] });
        setSelected(updated);
        setTitle(s.keyPoints[0]);
        await load();
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "AI unavailable (Gemini key belum di-set?)");
    } finally {
      setAiLoading(false);
    }
  }

  async function aiExtract() {
    if (!selected) return;
    setAiLoading(true);
    setError("");
    setExtracted(null);
    try {
      setExtracted(await api.extract(content));
    } catch (err) {
      setError(err instanceof Error ? err.message : "AI unavailable");
    } finally {
      setAiLoading(false);
    }
  }

  async function convertAction(action: string) {
    setError("");
    try {
      await api.createTask({ title: action, priority: "medium" });
      setDone(`Task created: "${action}"`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create task");
    }
  }

  async function removeNote() {
    if (!selected) return;
    setError("");
    try {
      await api.deleteNote(selected.id);
      setSelected(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete");
    }
  }

  if (loading) return <div className="p-6 text-muted">Loading...</div>;

  return (
    <div className="space-y-4 p-4">
      <header>
        <h1 className="text-2xl font-semibold">Notes</h1>
        <p className="text-muted">Capture and organize your knowledge.</p>
      </header>

      <form onSubmit={createNote} className="flex gap-2">
        <input
          value={newContent}
          onChange={(e) => setNewContent(e.target.value)}
          placeholder="+ New note (content)..."
          className="flex-1 rounded-xl border border-line bg-surface px-3 py-3 text-sm outline-none focus:border-primary"
        />
        <button className="rounded-xl bg-primary px-4 text-sm font-medium text-white">Add</button>
      </form>

      {error && <p className="text-sm text-danger">{error}</p>}
      {done && <p className="text-sm text-success">{done}</p>}

      <ul className="space-y-2">
        {notes.length === 0 && (
          <li className="rounded-2xl border border-line bg-surface p-4 text-center text-sm text-muted">
            No notes yet.
          </li>
        )}
        {notes.map((n) => (
          <li
            key={n.id}
            onClick={() => pick(n)}
            className={`cursor-pointer rounded-2xl border bg-surface p-3 ${
              selected?.id === n.id ? "border-primary" : "border-line"
            }`}
          >
            <p className="text-sm font-medium">{n.title || "Untitled"}</p>
            <p className="line-clamp-2 text-xs text-muted">{n.content}</p>
          </li>
        ))}
      </ul>

      {selected && (
        <div className="space-y-2 rounded-2xl border border-line bg-surface p-3">
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Title"
            className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm outline-none focus:border-primary"
          />
          <textarea
            value={content}
            onChange={(e) => setContent(e.target.value)}
            placeholder="Content"
            rows={5}
            className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm outline-none focus:border-primary"
          />
          <div className="flex flex-wrap gap-2">
            <button onClick={saveNote} className="rounded-lg bg-primary px-3 py-1.5 text-xs text-white">
              Save
            </button>
            <button
              onClick={aiTitleAndSummarize}
              disabled={aiLoading}
              className="rounded-lg bg-primary/10 px-3 py-1.5 text-xs text-primary"
            >
              {aiLoading ? "..." : "AI Summarize"}
            </button>
            <button
              onClick={aiExtract}
              disabled={aiLoading}
              className="rounded-lg bg-primary/10 px-3 py-1.5 text-xs text-primary"
            >
              Extract
            </button>
            <button onClick={removeNote} className="rounded-lg border border-line px-3 py-1.5 text-xs text-danger">
              Delete
            </button>
          </div>

          {summary && (
            <div className="rounded-xl bg-muted/10 p-2 text-sm">
              <p className="font-medium">Summary</p>
              <p className="text-muted">{summary.summary}</p>
              {summary.actionItems.length > 0 && (
                <p className="mt-1 text-xs text-muted">Action items: {summary.actionItems.join(", ")}</p>
              )}
            </div>
          )}

          {extracted && (
            <div className="rounded-xl bg-muted/10 p-2 text-sm">
              <p className="font-medium">Extracted</p>
              {extracted.people.length > 0 && <p className="text-muted">People: {extracted.people.join(", ")}</p>}
              {extracted.dates.length > 0 && <p className="text-muted">Dates: {extracted.dates.join(", ")}</p>}
              {extracted.actionItems.map((a, i) => (
                <div key={i} className="mt-1 flex items-center justify-between">
                  <span className="text-muted">• {a}</span>
                  <button
                    onClick={() => convertAction(a)}
                    className="rounded-md bg-primary/10 px-2 py-0.5 text-xs text-primary"
                  >
                    → task
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
