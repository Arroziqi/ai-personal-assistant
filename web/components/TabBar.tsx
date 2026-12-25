"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChatIcon, GearIcon, HomeIcon, InboxIcon, NotesIcon } from "./icons";

const tabs = [
  { href: "/app", label: "Home", Icon: HomeIcon },
  { href: "/app/inbox", label: "Inbox", Icon: InboxIcon },
  { href: "/app/notes", label: "Notes", Icon: NotesIcon },
  { href: "/app/assistant", label: "Assistant", Icon: ChatIcon },
  { href: "/app/settings", label: "Settings", Icon: GearIcon },
];

export function TabBar() {
  // The static export adds a trailing slash to every path.
  const pathname = usePathname().replace(/(.)\/$/, "$1");
  const isAuth = pathname === "/login" || pathname === "/register";
  if (isAuth) return null;
  return (
    <nav
      aria-label="Primary"
      className="flex border-t border-line bg-surface pb-safe md:hidden"
    >
      {tabs.map(({ href, label, Icon }) => {
        const active = pathname === href;
        return (
          <Link
            key={href}
            href={href}
            className={`relative flex flex-1 flex-col items-center gap-0.5 py-2 text-[11px] transition-colors ${
              active ? "text-primary" : "text-muted hover:text-foreground"
            }`}
          >
            <Icon className="h-[22px] w-[22px]" />
            {label}
            {active && <span className="absolute top-0 h-0.5 w-8 rounded-full bg-primary" />}
          </Link>
        );
      })}
    </nav>
  );
}