export default function InboxPage() {
  return (
    <div className="space-y-4 p-4">
      <header>
        <h1 className="text-2xl font-semibold">Inbox</h1>
        <p className="text-muted">All your captured items</p>
      </header>

      <ul className="space-y-2">
        {[
          "Meeting with Budi...",
          "Buy MacBook charger",
          "Screenshot — Q3 budget",
          "Voice note — ideas",
        ].map((item) => (
          <li
            key={item}
            className="flex items-center justify-between rounded-2xl border border-line bg-surface p-3 text-sm"
          >
            <span>{item}</span>
            <span className="text-muted">→</span>
          </li>
        ))}
      </ul>

      <div className="rounded-2xl border border-line bg-surface p-3 text-sm">
        <h2 className="mb-1 font-medium">AI Processing</h2>
        <p className="text-muted">
          Ask AI to organize your latest capture, then convert to task / note.
        </p>
      </div>
    </div>
  );
}
