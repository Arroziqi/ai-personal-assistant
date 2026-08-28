export default function AssistantPage() {
  return (
    <div className="flex h-full flex-col p-4">
      <header>
        <h1 className="text-2xl font-semibold">Assistant</h1>
        <p className="text-muted">Just tell me what you need.</p>
      </header>

      <div className="mt-4 flex-1 space-y-3 text-sm">
        <div className="max-w-[80%] rounded-2xl rounded-tl-sm bg-primary px-3 py-2 text-white">
          Create a task to update my portfolio tomorrow.
        </div>
        <div className="ml-auto max-w-[80%] rounded-2xl rounded-tr-sm bg-surface px-3 py-2">
          Done — I created &quot;Update portfolio&quot; for tomorrow.
        </div>
      </div>

      <div className="mt-4 flex items-center gap-2 rounded-2xl border border-line bg-surface p-2">
        <input
          type="text"
          placeholder="Message assistant..."
          className="flex-1 bg-transparent px-2 text-sm outline-none placeholder:text-muted"
        />
        <button className="rounded-full bg-primary px-4 py-2 text-sm font-medium text-white">
          Send
        </button>
      </div>
    </div>
  );
}
