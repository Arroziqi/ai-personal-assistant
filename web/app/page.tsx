"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, clearToken, getToken, type Task } from "@/lib/api";

export default function HomePage() {
  const router = useRouter();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [title, setTitle] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
      return;
    }
    let active = true;
    (async () => {
      try {
        const data = await api.listTasks();
        if (active) setTasks(data);
      } catch {
        if (active) setError("Could not load tasks");
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [router]);

  async function addTask(e: React.FormEvent) {
    e.preventDefault();
    if (!title.trim()) return;
    setError("");
    try {
      const t = await api.createTask({ title: title.trim(), priority: "medium" });
      setTasks((prev) => [t, ...prev]);
      setTitle("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create task");
    }
  }

  async function complete(id: string) {
    try {
      const t = await api.completeTask(id);
      setTasks((prev) => prev.map((x) => (x.id === id ? t : x)));
    } catch {
      setError("Could not complete task");
    }
  }

  async function remove(id: string) {
    try {
      await api.deleteTask(id);
      setTasks((prev) => prev.filter((x) => x.id !== id));
    } catch {
      setError("Could not delete task");
    }
  }

  function logout() {
    clearToken();
    router.replace("/login");
  }

  if (loading) return <div className="p-6 text-muted">Loading...</div>;

  const pending = tasks.filter((t) => t.status !== "completed");

  return (
    <div className="space-y-4 p-4">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Good morning</h1>
          <p className="text-muted">
            {pending.length} task{pending.length !== 1 ? "s" : ""} today
          </p>
        </div>
        <button onClick={logout} className="rounded-lg border border-line px-3 py-1 text-xs text-muted">
          Logout
        </button>
      </header>

      <form onSubmit={addTask} className="flex gap-2">
        <input
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="+ Quick capture..."
          className="flex-1 rounded-xl border border-line bg-surface px-3 py-3 text-sm outline-none focus:border-primary"
        />
        <button className="rounded-xl bg-primary px-4 text-sm font-medium text-white">Add</button>
      </form>

      {error && <p className="text-sm text-danger">{error}</p>}

      <section className="rounded-2xl border border-line bg-surface p-3">
        <h2 className="mb-2 text-sm font-medium text-muted">Today&apos;s Tasks</h2>
        {pending.length === 0 ? (
          <p className="text-sm text-muted">No tasks yet.</p>
        ) : (
          <ul className="space-y-2 text-sm">
            {pending.map((t) => (
              <li key={t.id} className="flex items-center justify-between gap-2">
                <span className="flex-1">{t.title}</span>
                <span className="rounded-full bg-primary/10 px-2 py-0.5 text-xs text-primary capitalize">
                  {t.priority}
                </span>
                <button
                  onClick={() => complete(t.id)}
                  className="rounded-lg border border-line px-2 py-0.5 text-xs"
                >
                  Done
                </button>
                <button
                  onClick={() => remove(t.id)}
                  className="rounded-lg border border-line px-2 py-0.5 text-xs text-danger"
                >
                  Del
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
