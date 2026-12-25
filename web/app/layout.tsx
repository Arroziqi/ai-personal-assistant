import type { Metadata } from "next";
import "./globals.css";

const title = "AI Assistant: free text to tasks and reminders";
const description =
  "A personal assistant that turns free text from the web or Telegram into tasks and reminders. Try the demo without an account.";

export const metadata: Metadata = {
  title,
  description,
  openGraph: { title, description, type: "website" },
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" className="h-full antialiased">
      <body className="h-full bg-background text-foreground">{children}</body>
    </html>
  );
}