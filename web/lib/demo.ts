// Demo backend: answers the same REST calls as the Go API, but inside the browser
// tab. Sample data only, no network, and scripted rules instead of an LLM.
import type {
  AiResult,
  Extracted,
  InboxItem,
  Integration,
  Note,
  Reminder,
  SearchResult,
  Summary,
  Task,
} from "./api";

export type DemoDb = {
  nextId: number;
  tasks: Task[];
  reminders: Reminder[];
  notes: Note[];
  inbox: InboxItem[];
  integrations: Integration[];
};

const DAY = 24 * 60 * 60 * 1000;
const USER = "demo";
const WEEKDAYS = ["sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"];

const pad = (n: number) => String(n).padStart(2, "0");

export function localDate(d: Date): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function addDays(now: Date, days: number, hour = 9, minute = 0): Date {
  return new Date(now.getFullYear(), now.getMonth(), now.getDate() + days, hour, minute);
}

export function createDemoDb(now: Date): DemoDb {
  const created = new Date(now.getTime() - DAY).toISOString();
  const stamp = { userId: USER, createdAt: created, updatedAt: created };
  const task = (id: number, title: string, priority: string, due?: number, dueTime?: string, description?: string): Task => ({
    id: `t${id}`, ...stamp, title, description, status: "todo", priority,
    dueDate: due === undefined ? undefined : localDate(addDays(now, due)), dueTime,
  });
  const inbox = (id: number, source: string, content: string, aiResult?: AiResult): InboxItem => ({
    id: `i${id}`, userId: USER, source, content, contentType: "text", createdAt: created,
    processingStatus: aiResult ? "processed" : "unprocessed", aiResult,
  });
  return {
    nextId: 100,
    tasks: [
      task(1, "Send project proposal to Budi", "high", -1, undefined, "Include the revised timeline and the cost table."),
      task(2, "Review pull request for the billing service", "high", 0, "14:00"),
      task(3, "Pay the electricity bill", "medium", 0),
      task(4, "Prepare slides for the design review", "medium", 2, "10:00"),
      task(5, "Update portfolio", "low"),
    ],
    reminders: [
      { id: "r1", ...stamp, title: "Call Budi about the proposal", remindAt: addDays(now, 1, 10).toISOString() },
      { id: "r2", ...stamp, title: "Renew the domain name", remindAt: addDays(now, 3, 9).toISOString() },
    ],
    notes: [
      {
        id: "n1", ...stamp, title: "Client meeting",
        content:
          "<p>Met Budi and Sari about the portfolio site. They like the new layout.</p><p>Send the proposal before Friday.</p><p>Update the pricing page.</p>",
      },
      { id: "n2", ...stamp, title: "Blog ideas", content: "<p>Why reminders need a delivery log. Write a draft about timezones.</p>" },
    ],
    inbox: [
      inbox(1, "telegram", "remind me about the dentist sometime next week"),
      inbox(2, "web", "Buy a new laptop charger", { intent: "create_task", type: "task", confidence: 0.95, title: "Buy a new laptop charger", priority: "medium" }),
    ],
    integrations: [{ id: "g1", ...stamp, provider: "telegram", status: "disconnected" }],
  };
}

// ---------- scripted "AI" ----------

/** Rule-based stand-in for POST /ai/organize. Unclear dates get a low confidence. */
export function demoOrganize(text: string, now: Date): AiResult {
  const input = text.trim();
  const lower = input.toLowerCase();
  if (/\?$/.test(lower) || /^(what|when|which|who|how|do i|am i)\b/.test(lower)) {
    return { intent: "answer", confidence: 0.95, title: input };
  }

  let days: number | undefined;
  if (/\btoday\b|\btonight\b/.test(lower)) days = 0;
  if (/\btomorrow\b/.test(lower)) days = 1;
  const weekday = WEEKDAYS.findIndex((d) => new RegExp(`\\b${d}\\b`).test(lower));
  if (weekday >= 0) days = (weekday - now.getDay() + 7) % 7 || 7;
  // "next Friday" can mean this week or the one after (E2E-CAPTURE-004).
  const vague = /\bnext\b|\bsometime\b|\bsoon\b|\blater\b|\bthis weekend\b/.test(lower);

  let dueTime: string | undefined;
  const clock = lower.match(/\b(\d{1,2})(?::(\d{2}))?\s*(am|pm)\b/) ?? lower.match(/\bat (\d{1,2})(?::(\d{2}))?\b/);
  if (clock) {
    let hour = Number(clock[1]);
    if (clock[3]) hour = (hour % 12) + (clock[3] === "pm" ? 12 : 0);
    if (hour < 24 && Number(clock[2] ?? 0) < 60) dueTime = `${pad(hour)}:${clock[2] ?? "00"}`;
  }

  const reminder = /\bremind\b/.test(lower) || (dueTime !== undefined && days !== undefined);
  const title = input
    .replace(/^(please\s+)?(remind me|draft a task|create a task|add a task)\s*:?/i, "")
    .replace(/\b(today|tonight|tomorrow|sometime|soon|later|this weekend|next week)\b/gi, "")
    .replace(new RegExp(`\\b(on |next |by )?(${WEEKDAYS.join("|")})\\b`, "gi"), "")
    .replace(/\b(at )?\d{1,2}(:\d{2})?\s*(am|pm)\b|\bat \d{1,2}(:\d{2})?\b/gi, "")
    .replace(/\s+/g, " ")
    .replace(/^\s*(to|about|that)\s+/i, "")
    .replace(/[\s.,!]+$/, "")
    .trim();

  return {
    intent: reminder ? "create_reminder" : "create_task",
    type: reminder ? "reminder" : "task",
    confidence: vague || !title || (reminder && days === undefined) ? 0.5 : 0.95,
    title: title ? title[0].toUpperCase() + title.slice(1) : input,
    dueDate: days === undefined || vague ? undefined : localDate(addDays(now, days)),
    dueTime,
    priority: /\burgent\b|\basap\b/.test(lower) ? "urgent" : "medium",
  };
}

const bullets = (items: string[]) => items.map((i) => `• ${i}`).join("\n");

/** Scripted stand-in for POST /ai/chat. It only repeats what is in the demo data. */
export function demoChat(message: string, db: DemoDb, now: Date): string {
  const q = message.toLowerCase();
  const today = localDate(now);
  const open = db.tasks.filter((t) => t.status !== "completed");
  const when = (r: Reminder) =>
    `${r.title} (${new Date(r.remindAt).toLocaleString("en-GB", { weekday: "short", day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" })})`;

  if (/\bfocus\b|\btoday\b|\boverdue\b/.test(q)) {
    const overdue = open.filter((t) => t.dueDate && t.dueDate < today).map((t) => `${t.title} (overdue)`);
    const due = open.filter((t) => t.dueDate === today).map((t) => t.title + (t.dueTime ? ` (${t.dueTime})` : ""));
    const items = /\boverdue\b/.test(q) ? overdue : [...overdue, ...due];
    return items.length ? `From your tasks:\n${bullets(items)}` : "Nothing is due in your tasks.";
  }
  if (/\breminders?\b/.test(q)) {
    const upcoming = db.reminders.filter((r) => new Date(r.remindAt) >= now);
    return upcoming.length ? `Your upcoming reminders:\n${bullets(upcoming.map(when))}` : "You have no upcoming reminders.";
  }

  const words = (q.match(/[a-z]{4,}/g) ?? []).filter(
    (w) => !/^(what|when|which|have|about|with|should|does|there|tell|know|need|prepare|task|tasks|note|notes|from|that|this|will)$/.test(w),
  );
  const hit = (s: string) => words.some((w) => s.toLowerCase().includes(w));
  const found = [
    ...open.filter((t) => hit(`${t.title} ${t.description ?? ""}`)).map((t) => `Task: ${t.title}${t.dueDate ? `, due ${t.dueDate}` : ""}`),
    ...db.reminders.filter((r) => hit(r.title)).map((r) => `Reminder: ${when(r)}`),
    ...db.notes.filter((n) => hit(`${n.title} ${plain(n.content)}`)).map((n) => `Note: ${n.title}`),
  ];
  return found.length
    ? `I found this in your data:\n${bullets(found)}`
    : "I don't have information about that in your tasks, notes or reminders.";
}

function plain(html: string): string {
  return html.replace(/<[^>]*>/g, " ").replace(/&nbsp;/g, " ").replace(/\s+/g, " ").trim();
}

function sentences(text: string): string[] {
  return plain(text).split(/(?<=[.!?])\s+/).filter(Boolean);
}

export function demoExtract(content: string): Extracted {
  const all = sentences(content);
  const stop = /^(Met|Send|Update|They|The|Why|Write|Call|Buy|Prepare|Review|Pay|Include|Friday|Monday|Tuesday|Wednesday|Thursday|Saturday|Sunday)$/;
  return {
    actionItems: all.filter((s) => /^(send|update|write|call|buy|prepare|review|pay|follow up)\b/i.test(s)).map((s) => s.replace(/[.!]$/, "")),
    people: [...new Set(all.flatMap((s) => s.split(" ").slice(1).join(" ").match(/\b[A-Z][a-z]+\b/g) ?? []))].filter((p) => !stop.test(p)),
    dates: [...new Set(content.match(/\b(today|tomorrow|(mon|tues|wednes|thurs|fri|satur|sun)day)\b/gi) ?? [])],
  };
}

export function demoSummarize(content: string): Summary {
  const all = sentences(content);
  return { summary: all.slice(0, 2).join(" "), keyPoints: all.slice(0, 3), actionItems: demoExtract(content).actionItems };
}

// ---------- REST routes ----------

export class DemoError extends Error {}

/** Handles one API call against db (mutated in place) and returns the response body. */
export function demoRequest(db: DemoDb, method: string, path: string, body: Record<string, unknown>, now: Date): unknown {
  const [route, query = ""] = path.split("?");
  const [resource, id, action] = route.split("/").filter(Boolean);
  const stamp = () => ({ userId: USER, createdAt: now.toISOString(), updatedAt: now.toISOString() });
  const newId = () => `d${db.nextId++}`;
  const find = <T extends { id: string }>(list: T[]): T => {
    const item = list.find((x) => x.id === id);
    if (!item) throw new DemoError("Not found");
    return item;
  };
  const remove = (list: { id: string }[]) => {
    list.splice(list.indexOf(find(list)), 1);
  };
  const patch = <T extends { id: string }>(list: T[]): T => {
    const changes = Object.fromEntries(Object.entries(body).filter(([, v]) => v !== undefined));
    return Object.assign(find(list), changes, { updatedAt: now.toISOString() });
  };

  switch (`${method} ${resource}`) {
    case "GET tasks":
      return db.tasks;
    case "POST tasks": {
      const t = { priority: "medium", ...body, status: "todo", id: newId(), ...stamp() } as Task;
      db.tasks.unshift(t);
      return t;
    }
    case "PATCH tasks":
      return patch(db.tasks);
    case "DELETE tasks":
      return remove(db.tasks);

    case "GET reminders":
      return db.reminders
        .filter((r) => id !== "upcoming" || new Date(r.remindAt) >= now)
        .sort((a, b) => a.remindAt.localeCompare(b.remindAt));
    case "POST reminders": {
      const r = { ...body, id: newId(), ...stamp() } as Reminder;
      db.reminders.push(r);
      return r;
    }

    case "GET notes":
      return db.notes;
    case "POST notes": {
      const n = { ...body, id: newId(), ...stamp() } as Note;
      db.notes.unshift(n);
      return n;
    }
    case "PATCH notes":
      return patch(db.notes);
    case "DELETE notes":
      return remove(db.notes);

    case "GET inbox":
      return db.inbox;
    case "POST inbox": {
      if (action === "process") {
        const item = find(db.inbox);
        return Object.assign(item, {
          aiResult: demoOrganize(item.content, now),
          processingStatus: "processed",
          processedAt: now.toISOString(),
        });
      }
      const item = { ...body, processingStatus: "unprocessed", id: newId(), ...stamp() } as unknown as InboxItem;
      db.inbox.unshift(item);
      return item;
    }
    case "DELETE inbox":
      return remove(db.inbox);

    case "POST ai": {
      const content = String(body.content ?? "");
      if (id === "organize") return demoOrganize(String(body.text ?? ""), now);
      if (id === "summarize") return demoSummarize(content);
      if (id === "extract") return demoExtract(content);
      return { reply: demoChat(String(body.message ?? ""), db, now), conversationId: "demo" };
    }

    case "GET search": {
      const q = (new URLSearchParams(query).get("q") ?? "").toLowerCase();
      const has = (...s: (string | undefined)[]) => s.some((x) => x?.toLowerCase().includes(q));
      return {
        tasks: db.tasks.filter((t) => has(t.title, t.description)),
        notes: db.notes.filter((n) => has(n.title, plain(n.content))).map((n) => ({ ...n, content: plain(n.content) })),
        reminders: db.reminders.filter((r) => has(r.title)),
      } satisfies SearchResult;
    }

    case "GET integrations":
      if (action === "start") throw new DemoError("Linking Telegram needs the real backend, so it is off in the demo.");
      return db.integrations;
  }
  throw new DemoError("This action is not part of the demo.");
}
