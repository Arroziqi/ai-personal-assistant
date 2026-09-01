import type { Metadata } from "next";
import { TabBar } from "@/components/TabBar";
import { SideNav } from "@/components/SideNav";
import "./globals.css";

export const metadata: Metadata = {
  title: "AI Assistant",
  description: "Personal AI Assistant — just tell your assistant.",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" className="h-full antialiased">
      <body className="h-full bg-background text-foreground">
        <div className="flex h-full">
          <SideNav />
          <div className="mx-auto flex h-full w-full max-w-md flex-col border-x border-line bg-surface md:max-w-4xl xl:max-w-6xl">
            <main className="flex-1 overflow-y-auto">{children}</main>
            <TabBar />
          </div>
        </div>
      </body>
    </html>
  );
}
