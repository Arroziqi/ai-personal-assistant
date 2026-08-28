"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import QuickCapture from "@/components/QuickCapture";
import { api, clearToken, getToken, type Reminder, type Task } from "@/lib/api";

export default function HomePage() {
  const router = useRouter();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [reminders, setReminders] = useState<Reminder[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = async () => {
    const [t, r] = await Promise.all([api.listTasks(), api.listUpcomingReminders()]);
    setTasks(t);
    setReminders(r);
  };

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
        if (active) setError("Could not load data");
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [router]);

  async function complete(id: string) {
    setError("");
    try {
      const t = await api.completeTask(id);
      setTasks((prev) => prev.map((x) => (x.id === id ? t : x)));
    } catch {
      setError("Could not complete task");
    }
  }

  async function removeTask(id: string) {
    setError("");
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

  const pending = tasks.filter((t) => t.status !== "completed");

  return (
    <div className="space-y-4 p-4">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Good morning</h1>
          <p className="text-muted">
            {pending.length} task{pending.length !== 1 ? "s" : ""} · {reminders.length} upcoming
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Link
            href="/search"
            className="rounded-lg border border-line px-3 py-1 text-xs text-muted"
          >
            🔍
          </Link>
          <button onClick={logout} className="rounded-lg border border-line px-3 py-1 text-xs text-muted">
            Logout
          </button>
        </div>
      </header>

      {loading ? (
        <p className="text-muted">Loading...</p>
      ) : (
        <>
          <QuickCapture onTaskCreated={() => load()} onReminderCreated={() => load()} />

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
                      onClick={() => removeTask(t.id)}
                      className="rounded-lg border border-line px-2 py-0.5 text-xs text-danger"
                    >
                      Del
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="rounded-2xl border border-line bg-surface p-3">
            <h2 className="mb-2 text-sm font-medium text-muted">Upcoming</h2>
            {reminders.length === 0 ? (
              <p className="text-sm text-muted">No upcoming reminders.</p>
            ) : (
              <ul className="space-y-1 text-sm">
                {reminders.map((r) => (
                  <li key={r.id} className="flex justify-between">
                    <span>{r.title}</span>
                    <span className="text-muted">{new Date(r.remindAt).toLocaleString()}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </div>
  );
}
