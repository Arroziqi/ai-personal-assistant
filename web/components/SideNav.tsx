"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChatIcon, GearIcon, HomeIcon, InboxIcon, NotesIcon, SparklesIcon } from "./icons";

const items = [
  { href: "/app", label: "Home", Icon: HomeIcon },
  { href: "/app/inbox", label: "Inbox", Icon: InboxIcon },
  { href: "/app/notes", label: "Notes", Icon: NotesIcon },
  { href: "/app/assistant", label: "Assistant", Icon: ChatIcon },
  { href: "/app/settings", label: "Settings", Icon: GearIcon },
];

export function SideNav() {
  // The static export adds a trailing slash to every path.
  const pathname = usePathname().replace(/(.)\/$/, "$1");
  const onAuth = pathname === "/login" || pathname === "/register";
  if (onAuth) return null;
  return (
    <aside
      className="hidden w-64 shrink-0 flex-col border-r border-line bg-surface md:flex"
      aria-label="Primary navigation"
    >
      <div className="flex items-center gap-2 px-5 py-6">
        <Link href="/" className="flex items-center gap-2" aria-label="Home">
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <SparklesIcon className="h-5 w-5" />
          </span>
          <span className="truncate text-lg font-semibold tracking-tight">AI Assistant</span>
        </Link>
      </div>
      <nav className="flex flex-1 flex-col gap-1 px-3">
        {items.map(({ href, label, Icon }) => {
          const active = pathname === href;
          return (
            <Link
              key={href}
              href={href}
              className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors ${
                active ? "bg-primary/10 text-primary" : "text-muted hover:bg-muted/5 hover:text-foreground"
              }`}
            >
              <Icon className="h-5 w-5 shrink-0" />
              {label}
            </Link>
          );
        })}
      </nav>
      <div className="px-5 py-4 text-xs text-muted">Personal AI Assistant · v0.1</div>
    </aside>
  );
}