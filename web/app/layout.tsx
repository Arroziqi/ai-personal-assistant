import type { Metadata } from "next";
import { TabBar } from "@/components/TabBar";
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
        <div className="mx-auto flex h-full max-w-md flex-col border-x border-line bg-surface">
          <main className="flex-1 overflow-y-auto">{children}</main>
          <TabBar />
        </div>
      </body>
    </html>
  );
}
