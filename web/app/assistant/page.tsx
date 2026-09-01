"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken } from "@/lib/api";
import { SendIcon, SparklesIcon } from "@/components/icons";
import { Spinner } from "@/components/ui";

type ChatMsg = { role: "user" | "assistant"; text: string };

const SUGGESTIONS = [
  "What should I focus on today?",
  "Remind me tomorrow to water the plants",
  "Draft a task: buy groceries this weekend",
];

export default function AssistantPage() {
  const router = useRouter();
  const [messages, setMessages] = useState<ChatMsg[]>([]);
  const [input, setInput] = useState("");
  const [conversationId, setConversationId] = useState<string>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
      return;
    }
  }, [router]);

  useEffect(() => {
    scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight, behavior: "smooth" });
  }, [messages, loading]);

  async function send(text?: string) {
    const msg = (text ?? input).trim();
    if (!msg || loading) return;
    setError("");
    setInput("");
    setMessages((prev) => [...prev, { role: "user", text: msg }]);
    setLoading(true);
    try {
      const res = await api.chat(msg, conversationId);
      setConversationId(res.conversationId);
      setMessages((prev) => [...prev, { role: "assistant", text: res.reply }]);
    } catch (err) {
      setError(
        err instanceof Error && err.message.includes("503")
          ? "AI unavailable — Gemini key belum di-set?"
          : err instanceof Error
            ? err.message
            : "Could not reach assistant",
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex h-full flex-col">
      <header className="border-b border-line px-4 py-3">
        <h1 className="text-xl font-semibold tracking-tight">Assistant</h1>
        <p className="text-xs text-muted">Context-aware · tahu data kamu · tidak mengarang.</p>
      </header>

      <div ref={scrollRef} className="flex-1 space-y-3 overflow-y-auto p-4">
        {messages.length === 0 && (
          <div className="space-y-2 pt-6">
            <SparklesIcon className="mx-auto h-8 w-8 text-primary/60" />
            <p className="text-center text-sm text-muted">Ask about your tasks, notes & reminders.</p>
            <div className="flex flex-col items-stretch gap-2 pt-2">
              {SUGGESTIONS.map((s) => (
                <button
                  key={s}
                  onClick={() => send(s)}
                  className="rounded-xl border border-line bg-surface px-3 py-2.5 text-left text-sm text-muted transition-colors hover:border-primary hover:text-foreground"
                >
                  {s}
                </button>
              ))}
            </div>
          </div>
        )}

        {messages.map((m, i) => (
          <div key={i} className={m.role === "user" ? "flex justify-end" : "flex justify-start"}>
            <div
              className={`max-w-[85%] whitespace-pre-wrap px-3.5 py-2.5 text-sm leading-relaxed ${
                m.role === "user"
                  ? "rounded-2xl rounded-br-sm bg-primary text-white"
                  : "animate-pop rounded-2xl rounded-bl-sm border border-line bg-surface"
              }`}
            >
              {m.text}
            </div>
          </div>
        ))}

        {loading && (
          <div className="flex justify-start">
            <div className="flex items-center gap-2 rounded-2xl rounded-bl-sm border border-line bg-surface px-3.5 py-2.5 text-sm text-muted">
              <Spinner className="h-3.5 w-3.5 text-primary" />
              Thinking…
            </div>
          </div>
        )}
      </div>

      {error && (
        <p className="border-t border-line bg-danger/5 px-4 py-2 text-xs text-danger">{error}</p>
      )}

      <form
        onSubmit={(e) => {
          e.preventDefault();
          send();
        }}
        className="flex items-center gap-2 border-t border-line p-3 pb-safe"
      >
        <input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Message assistant…"
          disabled={loading}
          className="flex-1 rounded-2xl border border-line bg-surface px-3.5 py-2.5 text-sm outline-none transition-colors focus:border-primary disabled:opacity-60"
        />
        <button
          disabled={loading || !input.trim()}
          className="flex h-11 w-11 items-center justify-center rounded-full bg-primary text-white shadow-lg shadow-primary/25 transition-transform active:scale-95 disabled:opacity-50"
          aria-label="Send"
        >
          <SendIcon className="h-5 w-5" />
        </button>
      </form>
    </div>
  );
}