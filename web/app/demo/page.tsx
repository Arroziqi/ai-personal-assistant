"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { startDemo } from "@/lib/api";

// Entry point for visitors: /demo opens the app with sample data, no account needed.
export default function DemoPage() {
  const router = useRouter();
  useEffect(() => {
    startDemo();
    router.replace("/app");
  }, [router]);
  return <p className="p-6 text-muted">Opening the demo…</p>;
}
