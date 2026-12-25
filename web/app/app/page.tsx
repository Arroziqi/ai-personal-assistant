"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import QuickCapture from "@/components/QuickCapture";
import {
  BellIcon,
  CheckIcon,
  PencilIcon,
  PlusIcon,
  SearchIcon,
  TrashIcon,
} from "@/components/icons";
import { ConfirmSheet, DateField, Empty, ErrorBanner, Sheet, TimeField } from "@/components/ui";
import { api, getToken, type Reminder, type Task } from "@/lib/api";
import { localDate } from "@/lib/demo";

const PRIORITIES = ["low", "medium", "high", "urgent"] as const;

function priorityCls(p: string) {
  switch (p) {
    case "urgent":
      return "bg-danger/10 text-danger";
    case "high":
      return "bg-amber-500/10 text-amber-600 dark:text-amber-400";
    case "low":
      return "bg-muted/10 text-muted";
    default:
      return "bg-primary/10 text-primary";
  }
}

function greeting() {
  const h = new Date().getHours();
  if (h < 5) return "Up late";
  if (h < 12) return "Good morning";
  if (h < 17) return "Good afternoon";
  return "Good evening";
}

function buildRFC3339(date: string, time: string): string {
  if (!date) return "";
  if (time) {
    const d = new Date(`${date}T${time}:00`);
    return isNaN(d.getTime()) ? "" : d.toISOString();
  }
  const d = new Date(`${date}T12:00:00`);
  return isNaN(d.getTime()) ? "" : d.toISOString();
}

function pad2(n: number): string {
  return String(n).padStart(2, "0");
}

function todayStr(): string {
  const d = new Date();
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

function nowTimeStr(): string {
  const d = new Date();
  return `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

// grouping tanggal relatif (UTC-safe berdasarkan dueDate "YYYY-MM-DD")
function withDayOffset(d: Date, offset: number): string {
  const x = new Date(d);
  x.setDate(x.getDate() + offset);
  return `${x.getFullYear()}-${pad2(x.getMonth() + 1)}-${pad2(x.getDate())}`;
}
function isDueDate(today: string): boolean {
  return /^\d{4}-\d{2}-\d{2}$/.test(today);
}
function overdueStr(t: { dueDate?: string }): boolean {
  if (!t.dueDate || !isDueDate(t.dueDate)) return false;
  return t.dueDate < todayStr();
}
function dueTodayStr(t: { dueDate?: string }): boolean {
  if (!t.dueDate || !isDueDate(t.dueDate)) return false;
  return t.dueDate === todayStr();
}
function noDateStr(t: { dueDate?: string }): boolean {
  return !t.dueDate;
}

function relDayLabel(dateStr: string): string {
  if (!dateStr) return "";
  if (dateStr === todayStr()) return "Today";
  if (dateStr === withDayOffset(new Date(), 1)) return "Tomorrow";
  if (dateStr === withDayOffset(new Date(), -1)) return "Yesterday";
  const [y, m, d] = dateStr.split("-").map(Number);
  const dt = new Date(y, m - 1, d);
  const opt: Intl.DateTimeFormatOptions =
    dt.getFullYear() === new Date().getFullYear()
      ? { weekday: "short", month: "short", day: "numeric" }
      : { weekday: "short", month: "short", day: "numeric", year: "numeric" };
  return dt.toLocaleDateString(undefined, opt);
}

const inputCls =
  "w-full rounded-xl border border-line bg-surface px-3 py-2.5 text-sm outline-none transition-colors focus:border-primary";

function PriorityPicker({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return (
    <div className="flex flex-wrap gap-1.5">
      {PRIORITIES.map((p) => (
        <button
          key={p}
          type="button"
          onClick={() => onChange(p)}
          className={`rounded-full px-3.5 py-1.5 text-xs capitalize transition-colors ${
            value === p ? priorityCls(p) : "border border-line text-muted hover:text-foreground"
          }`}
        >
          {p}
        </button>
      ))}
    </div>
  );
}

function TaskRow({
  t,
  onOpen,
  onToggle,
  dateLabel,
  overdue = false,
}: {
  t: Task;
  onOpen: (t: Task) => void;
  onToggle: (t: Task) => void;
  dateLabel?: string;
  overdue?: boolean;
}) {
  return (
    <li>
      <button
        onClick={() => onOpen(t)}
        className="group w-full rounded-xl border border-line bg-background p-3 text-left transition-colors hover:border-primary"
      >
        <div className="flex items-center gap-2.5">
          <span
            role="checkbox"
            aria-checked={false}
            onClick={(e) => {
              e.stopPropagation();
              onToggle(t);
            }}
            className="flex h-5 w-5 shrink-0 cursor-pointer items-center justify-center rounded-full border-2 border-line text-white transition-colors hover:border-primary"
          >
            <CheckIcon className="h-3 w-3 opacity-0" />
          </span>
          <span className="flex-1 truncate text-sm font-medium">{t.title}</span>
          <span className={`rounded-full px-2 py-0.5 text-[10px] capitalize ${priorityCls(t.priority)}`}>
            {t.priority}
          </span>
        </div>
        {t.description && (
          <p className="mt-1 line-clamp-2 pl-[30px] text-xs leading-relaxed text-muted">{t.description}</p>
        )}
        {(dateLabel || t.dueTime) && (
          <p className={`mt-1 pl-[30px] text-[11px] ${overdue ? "font-medium text-danger" : "text-muted"}`}>
            {dateLabel || "Unscheduled"}
            {t.dueTime ? ` · ${t.dueTime}` : ""}
          </p>
        )}
      </button>
    </li>
  );
}

function ReminderList({ items }: { items: Reminder[] }) {
  return (
    <ul className="space-y-1.5 text-sm">
      {items.map((r) => (
        <li key={r.id} className="flex items-center justify-between gap-2 rounded-xl bg-background px-3 py-2">
          <span className="truncate">{r.title}</span>
          <span className="shrink-0 text-xs text-muted">
            {new Date(r.remindAt).toLocaleDateString(undefined, {
              weekday: "short",
              month: "short",
              day: "numeric",
            })}{" "}
            {new Date(r.remindAt).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
          </span>
        </li>
      ))}
    </ul>
  );
}

function HomeSection({
  title,
  open,
  onToggle,
  count,
  emptyTitle,
  showEmpty,
  children,
}: {
  title: string;
  open: boolean;
  onToggle: () => void;
  count?: number;
  emptyTitle?: string;
  emptyHint?: string;
  showEmpty?: boolean;
  children?: React.ReactNode;
}) {
  return (
    <section className="overflow-hidden rounded-2xl border border-line bg-surface">
      <button
        type="button"
        onClick={onToggle}
        className={`flex w-full items-center justify-between gap-2 px-4 py-3 text-left transition-colors hover:bg-muted/5 ${
          open ? "border-b border-line" : ""
        }`}
      >
        <span className="flex items-center gap-2 text-sm font-semibold">
          {title}
          {typeof count === "number" && count > 0 && (
            <span className="rounded-full bg-primary/10 px-2 py-0.5 text-[10px] font-medium text-primary">
              {count}
            </span>
          )}
        </span>
        <ChevronDownBig open={open} />
      </button>
      {open && (
        <div className="animate-fade max-h-72 overflow-y-auto p-3">
          {showEmpty && emptyTitle ? (
            <Empty title={emptyTitle} hint="" />
          ) : (
            children
          )}
        </div>
      )}
    </section>
  );
}

function ChevronDownBig({ open }: { open: boolean }) {
  return (
    <svg
      viewBox="0 0 24 24"
      width="18"
      height="18"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={`text-muted transition-transform ${open ? "" : "-rotate-90"}`}
    >
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}

export default function HomePage() {
  const router = useRouter();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [reminders, setReminders] = useState<Reminder[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const [addSheet, setAddSheet] = useState<"task" | "reminder" | null>(null);
  const [tTitle, setTTitle] = useState("");
  const [tDesc, setTDesc] = useState("");
  const [tPriority, setTPriority] = useState("medium");
  const [tDate, setTDate] = useState("");
  const [tTime, setTTime] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const [rTitle, setRTitle] = useState("");
  const [rDate, setRDate] = useState("");
  const [rTime, setRTime] = useState("");

  const [detail, setDetail] = useState<Task | null>(null);
  const [dTitle, setDTitle] = useState("");
  const [dDesc, setDDesc] = useState("");
  const [dPriority, setDPriority] = useState("medium");
  const [dDate, setDDate] = useState("");
  const [dTime, setDTime] = useState("");
  const [confirmDel, setConfirmDel] = useState(false);

  const load = useCallback(async () => {
    const [t, r] = await Promise.all([api.listTasks(), api.listUpcomingReminders()]);
    setTasks(t);
    setReminders(r);
  }, []);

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
  }, [router, load]);

  const pending = useMemo(() => tasks.filter((t) => t.status !== "completed"), [tasks]);

  // group tasks: overdue / today / upcoming / tanpa tanggal
  const todayTasks = useMemo(() => pending.filter(dueTodayStr), [pending]);
  const overdueTasks = useMemo(() => pending.filter(overdueStr), [pending]);
  const noDateTasks = useMemo(() => pending.filter(noDateStr), [pending]);
  const upcomingTasks = useMemo(
    () =>
      pending
        .filter((t) => t.dueDate && isDueDate(t.dueDate) && t.dueDate > todayStr())
        .sort((a, b) => (a.dueDate! < b.dueDate! ? -1 : 1)),
    [pending],
  );

  // group reminders: hari ini vs nanti (dari daftar upcoming)
  const todayReminders = useMemo(
    () => reminders.filter((r) => localDate(new Date(r.remindAt)) === todayStr()).sort((a, b) => (a.remindAt < b.remindAt ? -1 : 1)),
    [reminders],
  );
  const laterReminders = useMemo(
    () =>
      reminders
        .filter((r) => localDate(new Date(r.remindAt)) > todayStr())
        .sort((a, b) => (a.remindAt < b.remindAt ? -1 : 1)),
    [reminders],
  );

  const [openSec, setOpenSec] = useState<Record<string, boolean>>({
    todayTasks: true,
    todayReminders: true,
    upcomingTasks: true,
    upcomingReminders: true,
  });

  function toggleSec(key: string) {
    setOpenSec((s) => ({ ...s, [key]: !s[key] }));
  }

  function openAdd(kind: "task" | "reminder") {
    // default ke hari ini + jam sekarang; user tinggal set time saja utk hari ini
    if (kind === "task") {
      setTDate(todayStr());
      setTTime(nowTimeStr());
    } else {
      setRDate(todayStr());
      setRTime(nowTimeStr());
    }
    setAddSheet(kind);
    setError("");
  }

  function openDetail(t: Task) {
    setDetail(t);
    setDTitle(t.title);
    setDDesc(t.description ?? "");
    setDPriority(t.priority);
    setDDate(t.dueDate ?? todayStr());
    setDTime(t.dueTime ?? nowTimeStr());
    setError("");
  }

  async function submitTask(e: React.FormEvent) {
    e.preventDefault();
    if (!tTitle.trim()) {
      setError("Task needs a title");
      return;
    }
    setSubmitting(true);
    setError("");
    try {
      await api.createTask({
        title: tTitle.trim(),
        description: tDesc.trim() || undefined,
        priority: tPriority,
        dueDate: tDate || undefined,
        dueTime: tTime || undefined,
      });
      setTTitle(""); setTDesc(""); setTPriority("medium"); setTDate(""); setTTime("");
      setAddSheet(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create task");
    } finally {
      setSubmitting(false);
    }
  }

  async function submitReminder(e: React.FormEvent) {
    e.preventDefault();
    const iso = buildRFC3339(rDate, rTime);
    if (!rTitle.trim()) {
      setError("Reminder needs a title");
      return;
    }
    if (!iso) {
      setError("Pick a valid date & time");
      return;
    }
    setSubmitting(true);
    setError("");
    try {
      await api.createReminder(rTitle.trim(), iso);
      setRTitle(""); setRDate(""); setRTime("");
      setAddSheet(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create reminder");
    } finally {
      setSubmitting(false);
    }
  }

  async function toggleDone(t: Task) {
    setError("");
    try {
      await api.updateTask(t.id, { status: t.status === "completed" ? "todo" : "completed" });
      if (detail?.id === t.id) setDetail(null);
      await load();
    } catch {
      setError("Could not update task");
    }
  }

  async function saveDetail() {
    if (!detail) return;
    setSubmitting(true);
    setError("");
    try {
      await api.updateTask(detail.id, {
        title: dTitle.trim() || detail.title,
        description: dDesc,
        priority: dPriority,
        dueDate: dDate || undefined,
        dueTime: dTime || undefined,
      });
      setDetail(null);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save task");
    } finally {
      setSubmitting(false);
    }
  }

  async function removeTask(id: string) {
    setError("");
    try {
      await api.deleteTask(id);
      setDetail(null);
      await load();
    } catch {
      setError("Could not delete task");
    }
  }

  return (
    <div className="space-y-4 p-4">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">{greeting()}</h1>
          <p className="mt-0.5 text-sm text-muted">
            {pending.length} pending task{pending.length !== 1 ? "s" : ""} · {reminders.length} upcoming
          </p>
        </div>
        <Link
          href="/app/search"
          className="flex h-9 w-9 items-center justify-center rounded-xl border border-line text-muted hover:text-foreground"
          aria-label="Search"
        >
          <SearchIcon className="h-4 w-4" />
        </Link>
      </header>

      {loading ? (
        <div className="space-y-2">
          <div className="h-12 animate-pulse rounded-2xl bg-muted/10" />
          <div className="h-32 animate-pulse rounded-2xl bg-muted/10" />
        </div>
      ) : (
        <>
          <QuickCapture onTaskCreated={() => load()} onReminderCreated={() => load()} />

          <ErrorBanner message={error} />

          <section className="rounded-2xl border border-line bg-surface p-3">
            <h2 className="mb-2 text-sm font-medium text-muted">Add</h2>
            <div className="grid grid-cols-2 gap-2">
              <button
                onClick={() => openAdd("task")}
                className="flex items-center gap-2 rounded-xl border border-line px-3 py-2.5 text-sm font-medium transition-colors hover:border-primary hover:text-primary"
              >
                <PlusIcon className="h-4 w-4" /> New Task
              </button>
              <button
                onClick={() => openAdd("reminder")}
                className="flex items-center gap-2 rounded-xl border border-line px-3 py-2.5 text-sm font-medium transition-colors hover:border-primary hover:text-primary"
              >
                <BellIcon className="h-4 w-4" /> Reminder
              </button>
            </div>
          </section>

          <HomeSection
            title="Today's Tasks"
            open={openSec.todayTasks}
            onToggle={() => toggleSec("todayTasks")}
            count={overdueTasks.length + todayTasks.length}
            showEmpty={overdueTasks.length + todayTasks.length === 0}
            emptyTitle="Nothing to do today"
          >
            {overdueTasks.length > 0 && (
              <>
                <p className="mb-1.5 text-[11px] font-medium uppercase tracking-wide text-danger">Overdue</p>
                <ul className="space-y-2">
                  {overdueTasks.map((t) => (
                    <TaskRow key={t.id} t={t} onOpen={openDetail} onToggle={toggleDone} dateLabel={relDayLabel(t.dueDate!)} overdue />
                  ))}
                </ul>
                {todayTasks.length > 0 && <div className="my-2 border-t border-line" />}
              </>
            )}
            {todayTasks.length > 0 && (
              <ul className="space-y-2">
                {todayTasks.map((t) => (
                  <TaskRow key={t.id} t={t} onOpen={openDetail} onToggle={toggleDone} dateLabel="Today" />
                ))}
              </ul>
            )}
          </HomeSection>

          <HomeSection
            title="Today's Reminders"
            open={openSec.todayReminders}
            onToggle={() => toggleSec("todayReminders")}
            count={todayReminders.length}
            showEmpty={todayReminders.length === 0}
            emptyTitle="No reminders today"
          >
            <ReminderList items={todayReminders} />
          </HomeSection>

          <HomeSection
            title="Upcoming Tasks"
            open={openSec.upcomingTasks}
            onToggle={() => toggleSec("upcomingTasks")}
            count={upcomingTasks.length + noDateTasks.length}
            showEmpty={upcomingTasks.length + noDateTasks.length === 0}
            emptyTitle="No upcoming tasks"
          >
            <ul className="space-y-2">
              {upcomingTasks.map((t) => (
                <TaskRow key={t.id} t={t} onOpen={openDetail} onToggle={toggleDone} dateLabel={relDayLabel(t.dueDate!)} />
              ))}
              {noDateTasks.map((t) => (
                <TaskRow key={t.id} t={t} onOpen={openDetail} onToggle={toggleDone} dateLabel="" />
              ))}
            </ul>
          </HomeSection>

          <HomeSection
            title="Upcoming Reminders"
            open={openSec.upcomingReminders}
            onToggle={() => toggleSec("upcomingReminders")}
            count={laterReminders.length}
            showEmpty={laterReminders.length === 0}
            emptyTitle="No upcoming reminders"
          >
            <ReminderList items={laterReminders} />
          </HomeSection>
        </>
      )}

      {/* New Task sheet */}
      <Sheet
        open={addSheet === "task"}
        onClose={() => !submitting && setAddSheet(null)}
        title="New Task"
      >
        <form onSubmit={submitTask} className="space-y-3">
          <input
            autoFocus
            value={tTitle}
            onChange={(e) => setTTitle(e.target.value)}
            placeholder="Task title"
            className={inputCls}
          />
          <textarea
            value={tDesc}
            onChange={(e) => setTDesc(e.target.value)}
            placeholder="Description (optional)"
            rows={3}
            className={`${inputCls} resize-none`}
          />
          <PriorityPicker value={tPriority} onChange={setTPriority} />
          <div className="grid grid-cols-2 gap-2">
            <DateField value={tDate} onChange={setTDate} label="Due date" />
            <TimeField value={tTime} onChange={setTTime} label="Due time" />
          </div>
          <ErrorBanner message={error} />
          <button
            disabled={submitting}
            className="w-full rounded-xl bg-primary py-3 text-sm font-semibold text-white shadow-lg shadow-primary/25 disabled:opacity-60"
          >
            {submitting ? "Creating…" : "Create Task"}
          </button>
        </form>
      </Sheet>

      {/* New Reminder sheet */}
      <Sheet
        open={addSheet === "reminder"}
        onClose={() => !submitting && setAddSheet(null)}
        title="New Reminder"
      >
        <form onSubmit={submitReminder} className="space-y-3">
          <input
            autoFocus
            value={rTitle}
            onChange={(e) => setRTitle(e.target.value)}
            placeholder="Reminder title"
            className={inputCls}
          />
          <div className="grid grid-cols-2 gap-2">
            <DateField value={rDate} onChange={setRDate} label="Date" />
            <TimeField value={rTime} onChange={setRTime} label="Time" />
          </div>
          <ErrorBanner message={error} />
          <button
            disabled={submitting}
            className="w-full rounded-xl bg-primary py-3 text-sm font-semibold text-white shadow-lg shadow-primary/25 disabled:opacity-60"
          >
            {submitting ? "Saving…" : "Create Reminder"}
          </button>
        </form>
      </Sheet>

      {/* Task detail sheet */}
      <Sheet
        open={detail !== null}
        onClose={() => setDetail(null)}
        title={
          <span className="flex items-center gap-2">
            <PencilIcon className="h-4 w-4 text-muted" />
            Task detail
          </span>
        }
      >
        {detail && (
          <div className="space-y-3">
            <div className="flex justify-between rounded-xl bg-background px-3 py-2 text-sm">
              <span className="text-muted">Status</span>
              <span className="capitalize">{detail.status === "completed" ? "Completed" : "To do"}</span>
            </div>
            <input value={dTitle} onChange={(e) => setDTitle(e.target.value)} placeholder="Title" className={inputCls} />
            <textarea
              value={dDesc}
              onChange={(e) => setDDesc(e.target.value)}
              placeholder="Description"
              rows={4}
              className={`${inputCls} resize-none`}
            />
            <PriorityPicker value={dPriority} onChange={setDPriority} />
            <div className="grid grid-cols-2 gap-2">
              <DateField value={dDate} onChange={setDDate} label="Due date" />
              <TimeField value={dTime} onChange={setDTime} label="Due time" />
            </div>
            <ErrorBanner message={error} />
            <div className="flex gap-2 pt-1">
              <button
                onClick={toggleDone.bind(null, detail)}
                className={`flex-1 rounded-xl py-3 text-sm font-semibold ${
                  detail.status === "completed"
                    ? "border border-line text-muted"
                    : "bg-success/15 text-success"
                }`}
              >
                {detail.status === "completed" ? "Reopen" : "Mark Done"}
              </button>
              <button
                onClick={() => setConfirmDel(true)}
                className="flex items-center justify-center gap-1.5 rounded-xl bg-danger/10 px-4 py-3 text-sm font-semibold text-danger"
              >
                <TrashIcon className="h-4 w-4" />
                Delete
              </button>
            </div>
            <button
              onClick={saveDetail}
              disabled={submitting}
              className="w-full rounded-xl bg-primary py-3 text-sm font-semibold text-white shadow-lg shadow-primary/25 disabled:opacity-60"
            >
              {submitting ? "Saving…" : "Save changes"}
            </button>
          </div>
        )}
      </Sheet>

      <ConfirmSheet
        open={confirmDel}
        onClose={() => setConfirmDel(false)}
        onConfirm={() => detail && removeTask(detail.id)}
        title="Delete task?"
        message={detail ? `“${detail.title}” will be permanently removed.` : ""}
        confirmLabel="Delete"
      />
    </div>
  );
}