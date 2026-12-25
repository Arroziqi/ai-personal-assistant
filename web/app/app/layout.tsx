"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { TabBar } from "@/components/TabBar";
import { SideNav } from "@/components/SideNav";
import { DemoBanner } from "@/components/Demo";
import { getToken } from "@/lib/api";

export default function DashLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  const router = useRouter();

  useEffect(() => {
    if (!getToken()) {
      router.replace("/login");
    }
  }, [router]);

  return (
    <div className="flex h-full">
      <SideNav />
      <div className="mx-auto flex h-full w-full max-w-md flex-col border-x border-line bg-surface md:max-w-4xl xl:max-w-6xl">
        <DemoBanner />
        <main className="flex-1 overflow-y-auto">{children}</main>
        <TabBar />
      </div>
    </div>
  );
}