"use client";

import { useEffect, useSyncExternalStore } from "react";
import { useRouter } from "next/navigation";
import { exitDemo, isDemo, startDemo } from "@/lib/api";

// Set on deployments that have no backend: only the demo works there.
export const DEMO_ONLY = process.env.NEXT_PUBLIC_DEMO_ONLY === "true";

const noSubscription = () => () => {};

export function useDemo(): boolean {
  return useSyncExternalStore(noSubscription, isDemo, () => false);
}

export function DemoBanner() {
  const router = useRouter();
  if (!useDemo()) return null;
  return (
    <div
      role="status"
      className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-amber-500/30 bg-amber-500/10 px-4 py-2 text-xs"
    >
      <p className="min-w-0 flex-1">
        <strong>Demo mode.</strong> Sample data, kept in this browser tab. AI answers are scripted; no model is called.
      </p>
      <button
        onClick={() => {
          startDemo();
          window.location.reload();
        }}
        className="font-medium underline"
      >
        Reset
      </button>
      <button
        onClick={() => {
          exitDemo();
          router.push("/");
        }}
        className="font-medium underline"
      >
        Exit
      </button>
    </div>
  );
}

/** Marks every scripted AI result, so it cannot be mistaken for model output. */
export function DemoTag() {
  if (!useDemo()) return null;
  return (
    <span className="mb-1 block w-fit rounded-md bg-amber-500/15 px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-amber-700 dark:text-amber-400">
      Demo answer, scripted
    </span>
  );
}

/** Wraps pages that need the backend. A demo-only site sends visitors to the demo instead. */
export function DemoOnlyRedirect({ children }: Readonly<{ children: React.ReactNode }>) {
  const router = useRouter();
  useEffect(() => {
    if (DEMO_ONLY) router.replace("/demo");
  }, [router]);
  return DEMO_ONLY ? <p className="p-6 text-muted">Opening the demo…</p> : children;
}
