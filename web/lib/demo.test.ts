import assert from "node:assert/strict";
import { test } from "node:test";
import { createDemoDb, demoChat, demoOrganize, demoRequest, localDate } from "./demo.ts";

// Clock of the E2E contract, section 5: Tuesday 2026-09-01 09:00.
const now = new Date(2026, 8, 1, 9, 0);

test("clear text becomes a dated reminder", () => {
  const r = demoOrganize("Remind me tomorrow at 10 AM to call Budi", now);
  assert.equal(r.intent, "create_reminder");
  assert.equal(r.title, "Call Budi");
  assert.equal(r.dueDate, "2026-09-02");
  assert.equal(r.dueTime, "10:00");
  assert.ok(r.confidence! >= 0.8);
});

test("a missing time is not invented", () => {
  const r = demoOrganize("Call Budi tomorrow", now);
  assert.equal(r.intent, "create_task");
  assert.equal(r.dueDate, "2026-09-02");
  assert.equal(r.dueTime, undefined);
});

test("unclear dates need confirmation and get no date", () => {
  for (const text of ["remind me about the dentist sometime next week", "Call Budi next Friday", "Remind me to stretch"]) {
    const r = demoOrganize(text, now);
    assert.ok(r.confidence! < 0.8, text);
    assert.equal(r.dueDate, undefined, text);
  }
});

test("12 AM and 12 PM", () => {
  assert.equal(demoOrganize("Call Budi today at 12 PM", now).dueTime, "12:00");
  assert.equal(demoOrganize("Call Budi today at 12 AM", now).dueTime, "00:00");
});

test("chat answers from the data and admits what it does not know", () => {
  const db = createDemoDb(now);
  assert.match(demoChat("What should I focus on today?", db, now), /Send project proposal to Budi \(overdue\)/);
  assert.match(demoChat("When should I prepare my tax report?", db, now), /don't have information/);
  db.tasks = [];
  assert.match(demoChat("What should I focus on today?", db, now), /Nothing is due/);
});

test("created items show up in later requests", () => {
  const db = createDemoDb(now);
  const call = (method: string, path: string, body = {}) => demoRequest(db, method, path, body, now);
  call("POST", "/reminders", { title: "Water the plants", remindAt: new Date(2026, 8, 1, 18).toISOString() });
  const upcoming = call("GET", "/reminders/upcoming") as { title: string }[];
  assert.equal(upcoming[0].title, "Water the plants");

  const task = call("POST", "/tasks", { title: "Buy milk" }) as { id: string };
  call("PATCH", `/tasks/${task.id}`, { status: "completed", title: undefined });
  const saved = (call("GET", "/tasks") as { id: string; title: string; status: string }[]).find((t) => t.id === task.id);
  assert.deepEqual([saved?.title, saved?.status], ["Buy milk", "completed"]);
  call("DELETE", `/tasks/${task.id}`);
  assert.throws(() => call("DELETE", `/tasks/${task.id}`));
});

test("dates are local, not UTC", () => {
  assert.equal(localDate(new Date(2026, 8, 1, 0, 30)), "2026-09-01");
  assert.equal(localDate(new Date(2026, 8, 1, 23, 30)), "2026-09-01");
});
