"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, clearToken, getToken, type Integration } from "@/lib/api";

const THEME_KEY = "ai_assistant_theme";

function applyTheme(dark: boolean) {
  document.documentElement.classList.toggle("dark", dark);
  window.localStorage.setItem(THEME_KEY, dark ? "dark" : "light");
}

export default function SettingsPage() {
  const router = useRouter();
  const [dark, setDark] = useState(() => {
    if (typeof window === "undefined") return false;
    return window.localStorage.getItem(THEME_KEY) === "dark";
  });
  const [integrations, setIntegrations] = useState<Integration[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [done, setDone] = useState("");

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
      return;
    }
    document.documentElement.classList.toggle("dark", dark);
    let active = true;
    (async () => {
      try {
        const list = await api.listIntegrations();
        if (active) setIntegrations(list);
      } catch {
        if (active) setError("Could not load integrations");
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [router, dark]);

  function toggleTheme() {
    const next = !dark;
    setDark(next);
    applyTheme(next);
  }

  async function toggleIntegration(it: Integration) {
    setError("");
    setDone("");
    const connect = it.status !== "connected";
    try {
      const updated = await api.setIntegration(
        it.provider,
        connect ? "connected" : "disconnected",
        connect ? "tg-demo" : undefined,
      );
      setIntegrations((prev) => prev.map((x) => (x.provider === updated.provider ? updated : x)));
      setDone(`Telegram ${connect ? "connected" : "disconnected"}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not update integration");
    }
  }

  function logout() {
    clearToken();
    router.replace("/login");
  }

  return (
    <div className="space-y-4 p-4">
      <header>
        <h1 className="text-2xl font-semibold">Settings</h1>
      </header>

      {error && <p className="text-sm text-danger">{error}</p>}
      {done && <p className="text-sm text-success">{done}</p>}

      <section className="overflow-hidden rounded-2xl border border-line bg-surface">
        <div className="flex items-center justify-between border-b border-line px-4 py-3">
          <span className="text-sm font-medium">Appearance</span>
          <button
            onClick={toggleTheme}
            className="rounded-lg bg-primary/10 px-3 py-1 text-xs text-primary"
          >
            {dark ? "Light mode" : "Dark mode"}
          </button>
        </div>

        <div className="flex items-center justify-between border-b border-line px-4 py-3">
          <span className="text-sm font-medium">Account</span>
          <button onClick={logout} className="rounded-lg border border-line px-3 py-1 text-xs text-danger">
            Logout
          </button>
        </div>

        <div className="flex items-center justify-between border-b border-line px-4 py-3 text-sm">
          <span>Connected Integrations</span>
          {loading ? (
            <span className="text-muted">...</span>
          ) : (
            <span className="flex flex-col items-end gap-1">
              {integrations.map((it) => (
                <button
                  key={it.provider}
                  onClick={() => toggleIntegration(it)}
                  className={`rounded-lg px-3 py-1 text-xs ${
                    it.status === "connected"
                      ? "bg-success/15 text-success"
                      : "border border-line text-muted"
                  }`}
                >
                  {it.provider} · {it.status}
                </button>
              ))}
            </span>
          )}
        </div>

        <div className="border-b border-line px-4 py-3 text-sm">
          <span className="font-medium">Privacy</span>
          <p className="mt-1 text-muted">
            Data kamu disimpan aman. AI requests lewat backend, key tak pernah di client.
          </p>
        </div>

        <div className="px-4 py-3 text-xs text-muted">Personal AI Assistant · v0.1</div>
      </section>
    </div>
  );
}
