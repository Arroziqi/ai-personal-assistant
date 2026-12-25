// API client for the Go backend. The AI key never reaches the client (ADR-003).
import { createDemoDb, demoRequest, type DemoDb } from "./demo";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

export type User = { id: string; name: string; email: string };
export type AuthResp = { accessToken: string; user: User };

export type Task = {
  id: string;
  userId: string;
  title: string;
  description?: string;
  status: string;
  priority: string;
  dueDate?: string;
  dueTime?: string;
  createdAt: string;
  updatedAt: string;
  completedAt?: string;
};

export type InboxItem = {
  id: string;
  userId: string;
  source: string;
  content: string;
  contentType: string;
  processingStatus: string;
  aiResult?: AiResult;
  createdAt: string;
  processedAt?: string;
};

export type AiResult = {
  intent?: string;
  confidence?: number;
  title?: string;
  type?: string;
  dueDate?: string;
  dueTime?: string;
  priority?: string;
};

export type Reminder = {
  id: string;
  userId: string;
  title: string;
  remindAt: string;
  taskId?: string;
  createdAt: string;
  updatedAt: string;
};

export type Note = {
  id: string;
  userId: string;
  title: string;
  content: string;
  createdAt: string;
  updatedAt: string;
};

export type Summary = {
  summary: string;
  keyPoints: string[];
  actionItems: string[];
};

export type Extracted = {
  actionItems: string[];
  people: string[];
  dates: string[];
};

export type ChatResp = {
  reply: string;
  conversationId: string;
};

export type Conversation = {
  id: string;
  createdAt: string;
  updatedAt: string;
};

export type SearchResult = {
  tasks: Task[];
  notes: Note[];
  reminders: Reminder[];
};

export type Integration = {
  id: string;
  userId: string;
  provider: string;
  externalAccountId?: string;
  status: string;
  createdAt: string;
  updatedAt: string;
};

const TOKEN_KEY = "ai_assistant_token";
// Per tab, so trying the demo never touches a real session in another tab.
const DEMO_KEY = "ai_assistant_demo";

export function isDemo(): boolean {
  return typeof window !== "undefined" && window.sessionStorage.getItem(DEMO_KEY) !== null;
}
export function startDemo() {
  window.sessionStorage.setItem(DEMO_KEY, JSON.stringify(createDemoDb(new Date())));
}
export function exitDemo() {
  window.sessionStorage.removeItem(DEMO_KEY);
}

function callDemo<T>(path: string, init: RequestInit): T {
  const db = JSON.parse(window.sessionStorage.getItem(DEMO_KEY)!) as DemoDb;
  const body = init.body ? JSON.parse(init.body as string) : {};
  const res = demoRequest(db, init.method ?? "GET", path, body, new Date());
  window.sessionStorage.setItem(DEMO_KEY, JSON.stringify(db));
  return res as T;
}

export function getToken(): string | null {
  if (typeof window === "undefined") return null;
  if (isDemo()) return "demo";
  return window.localStorage.getItem(TOKEN_KEY);
}
export function setToken(t: string) {
  exitDemo();
  window.localStorage.setItem(TOKEN_KEY, t);
}
export function clearToken() {
  if (isDemo()) return exitDemo();
  window.localStorage.removeItem(TOKEN_KEY);
}

class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  if (isDemo()) return callDemo<T>(path, init);

  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(init.headers as Record<string, string>),
  };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(`${API_URL}${path}`, { ...init, headers, cache: "no-store" });
  if (res.status === 204) return undefined as T;

  let body: T | { message?: string } | null = null;
  try {
    body = await res.json();
  } catch {
    /* no body */
  }
  if (!res.ok) {
    const msg =
      (body as { message?: string } | null)?.message ?? `Request failed (${res.status})`;
    throw new ApiError(res.status, msg);
  }
  return body as T;
}

export const api = {
  register: (name: string, email: string, password: string) =>
    request<AuthResp>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ name, email, password }),
    }),
  login: (email: string, password: string) =>
    request<AuthResp>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),
  listTasks: () => request<Task[]>("/tasks"),
  createTask: (t: {
    title: string;
    description?: string;
    priority?: string;
    dueDate?: string;
    dueTime?: string;
  }) => request<Task>("/tasks", { method: "POST", body: JSON.stringify(t) }),
  updateTask: (
    id: string,
    patch: {
      title?: string;
      description?: string;
      status?: string;
      priority?: string;
      dueDate?: string;
      dueTime?: string;
    },
  ) => request<Task>(`/tasks/${id}`, { method: "PATCH", body: JSON.stringify(patch) }),
  completeTask: (id: string) =>
    request<Task>(`/tasks/${id}`, { method: "PATCH", body: JSON.stringify({ status: "completed" }) }),
  deleteTask: (id: string) => request<void>(`/tasks/${id}`, { method: "DELETE" }),
  listInbox: () => request<InboxItem[]>("/inbox"),
  createInbox: (content: string, source = "web") =>
    request<InboxItem>("/inbox", { method: "POST", body: JSON.stringify({ content, source, contentType: "text" }) }),
  processInbox: (id: string) => request<InboxItem>(`/inbox/${id}/process`, { method: "POST" }),
  deleteInbox: (id: string) => request<void>(`/inbox/${id}`, { method: "DELETE" }),
  organize: (text: string) =>
    request<AiResult>("/ai/organize", { method: "POST", body: JSON.stringify({ text }) }),
  createReminder: (title: string, remindAt: string, taskId?: string) =>
    request<Reminder>("/reminders", {
      method: "POST",
      body: JSON.stringify({ title, remindAt, taskId }),
    }),
  listUpcomingReminders: () => request<Reminder[]>("/reminders/upcoming"),
  listNotes: () => request<Note[]>("/notes"),
  createNote: (title: string, content: string) =>
    request<Note>("/notes", { method: "POST", body: JSON.stringify({ title, content }) }),
  updateNote: (id: string, patch: { title?: string; content?: string }) =>
    request<Note>(`/notes/${id}`, { method: "PATCH", body: JSON.stringify(patch) }),
  deleteNote: (id: string) => request<void>(`/notes/${id}`, { method: "DELETE" }),
  summarize: (content: string) =>
    request<Summary>("/ai/summarize", { method: "POST", body: JSON.stringify({ content }) }),
  extract: (content: string) =>
    request<Extracted>("/ai/extract", { method: "POST", body: JSON.stringify({ content }) }),
  chat: (message: string, conversationId?: string) =>
    request<ChatResp>("/ai/chat", { method: "POST", body: JSON.stringify({ message, conversationId }) }),
  listConversations: () => request<Conversation[]>("/conversations"),
  search: (q: string) => request<SearchResult>(`/search?q=${encodeURIComponent(q)}`),
  listIntegrations: () => request<Integration[]>("/integrations"),
  startTelegramLink: () => request<{ deepLink: string; bot: string }>("/integrations/telegram/start"),
  setIntegration: (provider: string, status: string, externalAccountId?: string) =>
    request<Integration>(`/integrations/${provider}`, {
      method: "PATCH",
      body: JSON.stringify({ status, externalAccountId }),
    }),
};

export { ApiError };
