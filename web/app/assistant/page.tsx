"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, getToken } from "@/lib/api";

type ChatMsg = { role: "user" | "assistant"; text: string };

export default function AssistantPage() {
  const router = useRouter();
  const [messages, setMessages] = useState<ChatMsg[]>([]);
  const [input, setInput] = useState("");
  const [conversationId, setConversationId] = useState<string>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
      return;
    }
  }, [router]);

  async function send(e: React.FormEvent) {
    e.preventDefault();
    const text = input.trim();
    if (!text || loading) return;
    setError("");
    setInput("");
    setMessages((prev) => [...prev, { role: "user", text }]);
    setLoading(true);
    try {
      const res = await api.chat(text, conversationId);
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
      <header className="border-b border-line p-4">
        <h1 className="text-2xl font-semibold">Assistant</h1>
        <p className="text-muted">Context-aware · tahu data kamu · tidak mengarang.</p>
      </header>

      <div className="flex-1 space-y-3 overflow-y-auto p-4">
        {messages.length === 0 && (
          <p className="text-center text-sm text-muted">
            Coba tanya: &quot;What should I focus on today?&quot;
          </p>
        )}
        {messages.map((m, i) => (
          <div
            key={i}
            className={`max-w-[85%] whitespace-pre-wrap rounded-2xl px-3 py-2 text-sm ${
              m.role === "user"
                ? "rounded-bl-sm bg-primary text-white"
                : "ml-auto rounded-br-sm bg-surface"
            }`}
          >
            {m.text}
          </div>
        ))}
        {loading && <p className="text-sm text-muted">Thinking...</p>}
        {error && <p className="text-sm text-danger">{error}</p>}
      </div>

      <form onSubmit={send} className="flex items-center gap-2 border-t border-line p-3 pb-safe">
        <input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Message assistant..."
          disabled={loading}
          className="flex-1 rounded-2xl border border-line bg-surface px-3 py-2.5 text-sm outline-none focus:border-primary"
        />
        <button
          disabled={loading}
          className="rounded-full bg-primary px-4 py-2.5 text-sm font-medium text-white disabled:opacity-50"
        >
          Send
        </button>
      </form>
    </div>
  );
}
