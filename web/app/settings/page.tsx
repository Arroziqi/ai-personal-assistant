export default function SettingsPage() {
  const rows = [
    "Account",
    "Connected Integrations",
    "Notifications",
    "AI Settings",
    "Privacy",
    "Appearance",
    "Logout",
  ];
  return (
    <div className="space-y-4 p-4">
      <header>
        <h1 className="text-2xl font-semibold">Settings</h1>
      </header>
      <ul className="overflow-hidden rounded-2xl border border-line bg-surface">
        {rows.map((r, i) => (
          <li
            key={r}
            className={`flex items-center justify-between px-4 py-3 text-sm ${
              i !== rows.length - 1 ? "border-b border-line" : ""
            }`}
          >
            <span>{r}</span>
            <span className="text-muted">• Telegram</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
