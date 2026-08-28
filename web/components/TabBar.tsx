import Link from "next/link";

const tabs = [
  { href: "/", label: "Home", icon: "🏠" },
  { href: "/inbox", label: "Inbox", icon: "📥" },
  { href: "/notes", label: "Notes", icon: "📝" },
  { href: "/assistant", label: "Assistant", icon: "💬" },
  { href: "/settings", label: "Settings", icon: "⚙️" },
];

export function TabBar() {
  return (
    <nav
      aria-label="Primary"
      className="flex border-t border-line bg-surface pb-safe"
    >
      {tabs.map((t) => (
        <Link
          key={t.href}
          href={t.href}
          className="flex flex-1 flex-col items-center gap-0.5 py-2 text-xs text-muted hover:text-foreground"
        >
          <span aria-hidden className="text-lg leading-none">
            {t.icon}
          </span>
          {t.label}
        </Link>
      ))}
    </nav>
  );
}
