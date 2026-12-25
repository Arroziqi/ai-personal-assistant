"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, clearToken, getToken, type Integration } from "@/lib/api";
import { GearIcon, InboxIcon, SparklesIcon } from "@/components/icons";
import { ConfirmSheet, ErrorBanner, PageHeader, Spinner } from "@/components/ui";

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
  const [link, setLink] = useState("");
  const [confirmLogout, setConfirmLogout] = useState(false);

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
    setLink("");
    try {
      if (it.status !== "connected") {
        // The bot confirms the link when the user presses Start in Telegram.
        const { deepLink } = await api.startTelegramLink();
        setLink(deepLink);
        return;
      }
      const updated = await api.setIntegration(it.provider, "disconnected");
      setIntegrations((prev) => prev.map((x) => (x.provider === updated.provider ? updated : x)));
      setDone("Telegram disconnected");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not update integration");
    }
  }

  return (
    <div className="space-y-4 p-4">
      <PageHeader title="Settings" subtitle="Appearance, integrations & data." />

      <ErrorBanner message={error} />
      {done && <p className="rounded-xl bg-success/10 px-3 py-2 text-sm text-success">{done}</p>}

      {link && (
        <p className="rounded-xl bg-primary/10 px-3 py-2 text-sm">
          <a href={link} target="_blank" rel="noreferrer" className="font-medium text-primary underline">
            Open the bot in Telegram
          </a>{" "}
          and press Start within 10 minutes, then reload this page.
        </p>
      )}

      <section>
        <h2 className="mb-1.5 px-1 text-xs font-semibold uppercase tracking-wide text-muted">Appearance</h2>
        <div className="flex items-center justify-between rounded-2xl border border-line bg-surface p-4">
          <span className="text-sm font-medium">Dark mode</span>
          <button
            role="switch"
            aria-checked={dark}
            onClick={toggleTheme}
            className={`relative h-7 w-12 rounded-full transition-colors ${dark ? "bg-primary" : "bg-muted/30"}`}
          >
            <span
              className={`absolute top-0.5 h-6 w-6 rounded-full bg-white shadow transition-all ${dark ? "left-[22px]" : "left-0.5"}`}
            />
          </button>
        </div>
      </section>

      <section>
        <h2 className="mb-1.5 px-1 text-xs font-semibold uppercase tracking-wide text-muted">Integrations</h2>
        <div className="divide-y divide-line overflow-hidden rounded-2xl border border-line bg-surface">
          {loading ? (
            <div className="flex items-center justify-center py-6">
              <Spinner className="h-5 w-5 text-primary" />
            </div>
          ) : (
            integrations.map((it) => (
              <div key={it.provider} className="flex items-center justify-between gap-3 p-4">
                <div className="flex items-center gap-3">
                  <span
                    className={`flex h-10 w-10 items-center justify-center rounded-xl ${
                      it.status === "connected" ? "bg-primary/10 text-primary" : "bg-muted/10 text-muted"
                    }`}
                  >
                    <InboxIcon className="h-5 w-5" />
                  </span>
                  <div>
                    <p className="text-sm font-medium capitalize">{it.provider}</p>
                    <p className="text-xs text-muted capitalize">{it.status}</p>
                  </div>
                </div>
                <button
                  onClick={() => toggleIntegration(it)}
                  className={`rounded-lg px-3.5 py-2 text-xs font-medium transition-colors ${
                    it.status === "connected"
                      ? "bg-success/15 text-success"
                      : "border border-line text-muted hover:text-foreground"
                  }`}
                >
                  {it.status === "connected" ? "Disconnect" : "Connect"}
                </button>
              </div>
            ))
          )}
        </div>
      </section>

      <section>
        <h2 className="mb-1.5 px-1 text-xs font-semibold uppercase tracking-wide text-muted">Privacy</h2>
        <div className="rounded-2xl border border-line bg-surface p-4 text-sm">
          <div className="flex items-center gap-2">
            <SparklesIcon className="h-4 w-4 text-primary" />
            <span className="font-medium">AI stays in the backend</span>
          </div>
          <p className="mt-1.5 text-sm leading-relaxed text-muted">
            AI requests go through the backend. The API key never reaches your browser.
          </p>
        </div>
      </section>

      <section>
        <h2 className="mb-1.5 px-1 text-xs font-semibold uppercase tracking-wide text-muted">Account</h2>
        <div className="flex items-center justify-between rounded-2xl border border-line bg-surface p-4">
          <div className="flex items-center gap-3">
            <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-muted/10 text-muted">
              <GearIcon className="h-5 w-5" />
            </span>
            <span className="text-sm font-medium">Sign out</span>
          </div>
          <button
            onClick={() => setConfirmLogout(true)}
            className="rounded-lg bg-danger/10 px-3.5 py-2 text-xs font-medium text-danger"
          >
            Logout
          </button>
        </div>
      </section>

      <p className="px-1 pt-1 text-center text-xs text-muted">Personal AI Assistant · v0.1</p>

      <ConfirmSheet
        open={confirmLogout}
        onClose={() => setConfirmLogout(false)}
        onConfirm={() => {
          clearToken();
          router.replace("/login");
        }}
        title="Sign out?"
        message="You'll need to sign in again to access your data."
        confirmLabel="Logout"
      />
    </div>
  );
}