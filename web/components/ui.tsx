"use client";

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { CalendarIcon, ChevronLeft, ChevronRight, ClockIcon, XIcon } from "./icons";

/* ---------- Basic ---------- */

export function Spinner({ className = "h-4 w-4" }: { className?: string }) {
  return (
    <span
      aria-hidden
      className={`inline-block animate-spin rounded-full border-2 border-current border-t-transparent ${className}`}
    />
  );
}

export function Empty({
  icon,
  title,
  hint,
  action,
}: {
  icon?: ReactNode;
  title: string;
  hint?: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center rounded-2xl border border-dashed border-line p-8 text-center">
      {icon && <span className="text-3xl">{icon}</span>}
      <p className="mt-2 text-sm font-medium">{title}</p>
      {hint && <p className="mt-0.5 text-xs text-muted">{hint}</p>}
      {action && <div className="mt-3">{action}</div>}
    </div>
  );
}

export function ErrorBanner({ message }: { message: string }) {
  if (!message) return null;
  return (
    <p role="alert" className="rounded-xl bg-danger/10 px-3 py-2 text-sm text-danger">
      {message}
    </p>
  );
}

export function PageHeader({
  title,
  subtitle,
  right,
}: {
  title: string;
  subtitle?: string;
  right?: ReactNode;
}) {
  return (
    <header className="mb-4 flex items-start justify-between gap-3">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        {subtitle && <p className="mt-0.5 text-sm text-muted">{subtitle}</p>}
      </div>
      {right}
    </header>
  );
}

/* ---------- Sheet / Modal (always closable) ---------- */

export function Sheet({
  open,
  onClose,
  title,
  children,
  footer,
}: {
  open: boolean;
  onClose: () => void;
  title?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
}) {
  const [shown, setShown] = useState(open);
  const [closing, setClosing] = useState(false);

  // mount saat pertama dibuka; tetap di DOM saat closing biar animasi-in keliatan
  useEffect(() => {
    if (open) {
      window.setTimeout(() => {
        setShown(true);
        setClosing(false);
      }, 0);
    } else if (shown) {
      window.setTimeout(() => setClosing(true), 0);
      window.setTimeout(() => setShown(false), 200);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  useEffect(() => {
    if (!shown || closing) {
      document.body.style.overflow = "";
      return;
    }
    document.body.style.overflow = "hidden";
  }, [shown, closing]);

  if (!shown) return null;
  return (
    <div className="fixed inset-0 z-50" role="dialog" aria-modal="true">
      <div
        className={`absolute inset-0 bg-black/40 ${closing ? "animate-fade-out" : "animate-fade"}`}
        onClick={onClose}
      />
      <div
        className={`absolute inset-x-0 bottom-0 mx-auto flex max-h-[92dvh] w-full max-w-md flex-col rounded-t-3xl border-t border-line bg-background shadow-2xl ${
          closing ? "animate-down" : "animate-up"
        }`}
      >
        <div className="mx-auto mt-3 h-1 w-10 shrink-0 rounded-full bg-muted/30" />
        {title && (
          <div className="flex items-center justify-between px-5 pb-4 pt-4">
            <h3 className="text-lg font-semibold">{title}</h3>
            <button
              type="button"
              onClick={onClose}
              className="flex h-8 w-8 items-center justify-center rounded-lg text-muted hover:bg-muted/10"
              aria-label="Close"
            >
              <XIcon className="h-4 w-4" />
            </button>
          </div>
        )}
        <div className="border-t border-line px-5 pb-4 pt-4">{children}</div>
        {footer && <div className="border-t border-line px-5 py-3 pb-safe">{footer}</div>}
      </div>
    </div>
  );
}

export function ConfirmSheet({
  open,
  onClose,
  onConfirm,
  title,
  message,
  confirmLabel = "Delete",
}: {
  open: boolean;
  onClose: () => void;
  onConfirm: () => void;
  title: string;
  message: string;
  confirmLabel?: string;
}) {
  return (
    <Sheet open={open} onClose={onClose}>
      <div className="pb-2 pt-1">
        <p className="text-base font-semibold">{title}</p>
        <p className="mt-1 text-sm text-muted">{message}</p>
        <div className="mt-4 flex gap-2">
          <button
            type="button"
            onClick={onClose}
            className="flex-1 rounded-xl border border-line py-2.5 text-sm font-medium"
          >
            Cancel
          </button>
          <button
            type="button"
            onClick={() => {
              onConfirm();
              onClose();
            }}
            className="flex-1 rounded-xl bg-danger py-2.5 text-sm font-medium text-white"
          >
            {confirmLabel}
          </button>
        </div>
      </div>
    </Sheet>
  );
}

/* ---------- Date & time picking ---------- */

// bungkus popover field biar ada animasi masuk + keluar
function FieldPopover({ open, children }: { open: boolean; children: ReactNode }) {
  const [shown, setShown] = useState(open);
  const [closing, setClosing] = useState(false);
  useEffect(() => {
    if (open) {
      window.setTimeout(() => {
        setShown(true);
        setClosing(false);
      }, 0);
    } else if (shown) {
      window.setTimeout(() => setClosing(true), 0);
      window.setTimeout(() => setShown(false), 160);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);
  if (!shown) return null;
  return (
    <div className={closing ? "animate-pop-out" : "animate-pop"}>{children}</div>
  );
}

function toDateStr(d: Date): string {
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

export function fmtShortDate(iso: string | undefined): string {
  if (!iso) return "";
  const [y, m, d] = iso.split("-").map(Number);
  if (!y || !m || !d) return iso;
  const dt = new Date(y, m - 1, d);
  const now = new Date();
  if (dt.toDateString() === now.toDateString()) return "Today";
  const opt: Intl.DateTimeFormatOptions =
    dt.getFullYear() === now.getFullYear()
      ? { weekday: "short", month: "short", day: "numeric" }
      : { month: "short", day: "numeric", year: "numeric" };
  return dt.toLocaleDateString(undefined, opt);
}

export function Calendar({
  value,
  onChange,
}: {
  value?: string;
  onChange: (v: string) => void;
}) {
  const now = new Date();
  const todayStr = toDateStr(now);
  const [view, setView] = useState(() => {
    const base = value ? new Date(...(value.split("-").map(Number) as [number, number, number])) : now;
    if (!value) return new Date(now.getFullYear(), now.getMonth(), 1);
    // month pada new Date 0-index, sedangkan format "YYYY-MM-DD" 1-index
    return new Date(base.getFullYear(), base.getMonth() - 1, 1);
  });

  const cells = useMemo(() => {
    const first = new Date(view.getFullYear(), view.getMonth(), 1);
    const start = new Date(first);
    start.setDate(1 - first.getDay());
    const days: (Date | null)[] = [];
    for (let i = 0; i < 42; i++) {
      const d = new Date(start);
      d.setDate(start.getDate() + i);
      const inMonth = d.getMonth() === view.getMonth();
      days.push(inMonth ? d : null);
    }
    return days;
  }, [view]);

  const monthLabel = view.toLocaleDateString(undefined, { month: "long", year: "numeric" });

  return (
    <div className="select-none rounded-2xl border border-line bg-surface p-3">
      <div className="mb-2 flex items-center justify-between">
        <button type="button"
          onClick={() => setView(new Date(view.getFullYear(), view.getMonth() - 1, 1))}
          className="flex h-8 w-8 items-center justify-center rounded-lg text-muted hover:bg-muted/10"
          aria-label="Previous month"
        >
          <ChevronLeft className="h-4 w-4" />
        </button>
        <span className="text-sm font-medium capitalize">{monthLabel}</span>
        <button type="button"
          onClick={() => setView(new Date(view.getFullYear(), view.getMonth() + 1, 1))}
          className="flex h-8 w-8 items-center justify-center rounded-lg text-muted hover:bg-muted/10"
          aria-label="Next month"
        >
          <ChevronRight className="h-4 w-4" />
        </button>
      </div>
      <div className="grid grid-cols-7 gap-0.5 text-center text-[10px] font-medium uppercase text-muted">
        {["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"].map((d) => (
          <span key={d} className="py-0.5">
            {d}
          </span>
        ))}
      </div>
      <div className="grid grid-cols-7 gap-0.5">
        {cells.map((d, i) => {
          if (!d) return <span key={i} />;
          const str = toDateStr(d);
          const isToday = str === todayStr;
          const selected = value ? value === str : isToday;
          return (
            <button type="button"
              key={i}
              onClick={() => onChange(str)}
              className={`flex h-9 items-center justify-center rounded-lg text-sm transition-colors ${
                selected
                  ? "bg-primary font-semibold text-white"
                  : isToday
                    ? "font-semibold text-primary"
                    : "text-foreground hover:bg-muted/10"
              }`}
            >
              {d.getDate()}
            </button>
          );
        })}
      </div>
    </div>
  );
}

export function DateField({
  value,
  onChange,
  label = "Due date",
}: {
  value: string;
  onChange: (v: string) => void;
  label?: string;
}) {
  const [open, setOpen] = useState(false);
  const boxRef = useRef<HTMLDivElement>(null);

  // dismiss saat klik di luar field
  useEffect(() => {
    if (!open) return;
    const onDoc = (e: MouseEvent) => {
      if (boxRef.current && !boxRef.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", onDoc);
    return () => document.removeEventListener("mousedown", onDoc);
  }, [open]);

  // default selected = hari ini kalau belum ada value, langsung dipilih di tengah
  const [displayValue, setDisplayValue] = useState(value);

  return (
    <div ref={boxRef} className="space-y-1.5">
      <p className="text-xs font-medium text-muted">{label}</p>
      <div className="flex items-center gap-1.5">
        <button type="button"
          onClick={() => setOpen((o) => !o)}
          className={`flex flex-1 items-center justify-between rounded-xl border px-3 py-2 text-sm ${
            value ? "border-line text-foreground" : "border-dashed border-line text-muted"
          }`}
        >
          <span className="flex items-center gap-2">
            <CalendarIcon className="h-4 w-4 text-muted" />
            {value ? fmtShortDate(value) : "Add date"}
          </span>
        </button>
        {value && (
          <button
            type="button"
            onClick={() => {
              onChange("");
              setDisplayValue("");
            }}
            className="rounded-xl border border-line px-2.5 py-2 text-xs text-muted hover:text-danger"
            aria-label="Clear date"
          >
            <XIcon className="h-4 w-4" />
          </button>
        )}
      </div>
      {open && (
        <FieldPopover open={open}>
          <Calendar value={value || displayValue} onChange={(v) => { onChange(v); setOpen(false); }} />
        </FieldPopover>
      )}
    </div>
  );
}

export function TimeField({
  value,
  onChange,
  label = "Time",
}: {
  value: string;
  onChange: (v: string) => void;
  label?: string;
}) {
  const [open, setOpen] = useState(false);
  const boxRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDoc = (e: MouseEvent) => {
      if (boxRef.current && !boxRef.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", onDoc);
    return () => document.removeEventListener("mousedown", onDoc);
  }, [open]);

  return (
    <div ref={boxRef} className="space-y-1.5">
      <p className="text-xs font-medium text-muted">{label}</p>
      <div className="flex items-center gap-1.5">
        <button type="button"
          onClick={() => setOpen((o) => !o)}
          className={`flex flex-1 items-center justify-between rounded-xl border px-3 py-2 text-sm ${
            value ? "border-line text-foreground" : "border-dashed border-line text-muted"
          }`}
        >
          <span className="flex items-center gap-2">
            <ClockIcon className="h-4 w-4 text-muted" />
            {value ? formatTime(value) : "Add time"}
          </span>
        </button>
        {value && (
          <button
            type="button"
            onClick={() => onChange("")}
            className="rounded-xl border border-line px-2.5 py-2 text-xs text-muted hover:text-danger"
            aria-label="Clear time"
          >
            <XIcon className="h-4 w-4" />
          </button>
        )}
      </div>
      {open && (
        <FieldPopover open={open}>
          <div className="rounded-2xl border border-line bg-surface p-3">
            <TimeWheel value={value} onChange={onChange} />
          </div>
        </FieldPopover>
      )}
    </div>
  );
}

function formatTime(v: string): string {
  if (!v) return "";
  const [h, m] = v.split(":").map(Number);
  if (isNaN(h) || isNaN(m)) return v;
  const ampm = h >= 12 ? "PM" : "AM";
  const hh = h % 12 === 0 ? 12 : h % 12;
  return `${String(hh).padStart(2, "0")}:${String(m).padStart(2, "0")} ${ampm}`;
}

function HourWheel({
  value,
  onChange,
}: {
  value: number;
  onChange: (n: number) => void;
}) {
  const selRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    selRef.current?.scrollIntoView({ block: "center", behavior: "auto" });
  }, []);
  return (
    <div className="wheels relative flex-1 overflow-hidden">
      <div className="wheel-scroll flex-1 overflow-y-auto">
        {Array.from({ length: 12 }, (_, i) => i + 1).map((hh) => (
          <button
            key={hh}
            ref={value === hh ? selRef : undefined}
            type="button"
            onClick={() => onChange(hh)}
            className={`wheel-item w-full ${value === hh ? "wheel-selected" : ""}`}
          >
            {String(hh).padStart(2, "0")}
          </button>
        ))}
      </div>
    </div>
  );
}

const MINUTES = Array.from({ length: 60 }, (_, i) => String(i).padStart(2, "0"));

function MinuteWheel({
  value,
  onChange,
}: {
  value: number;
  onChange: (n: number) => void;
}) {
  const selRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    selRef.current?.scrollIntoView({ block: "center", behavior: "auto" });
  }, []);
  return (
    <div className="wheels relative flex-1 overflow-hidden">
      <div className="wheel-scroll flex-1 overflow-y-auto">
        {MINUTES.map((mm) => (
          <button
            key={mm}
            ref={value === Number(mm) ? selRef : undefined}
            type="button"
            onClick={() => onChange(Number(mm))}
            className={`wheel-item w-full ${value === Number(mm) ? "wheel-selected" : ""}`}
          >
            {mm}
          </button>
        ))}
      </div>
    </div>
  );
}

function meridiemFrom(v: string): "AM" | "PM" {
  const h = Number(v.split(":")[0]);
  return h >= 12 ? "PM" : "AM";
}
function hourFrom(v: string): number {
  const h = Number(v.split(":")[0]) % 12;
  return h === 0 ? 12 : h;
}
function minuteFrom(v: string): number {
  return Number(v.split(":")[1]) || 0;
}

function nowTime(): string {
  const d = new Date();
  const p = (n: number) => String(n).padStart(2, "0");
  return `${p(d.getHours())}:${p(d.getMinutes())}`;
}

export function TimeWheel({
  value,
  onChange,
}: {
  value: string;
  onChange: (v: string) => void;
}) {
  const init = value || nowTime();
  const [hour, setHour] = useState(hourFrom(init));
  const [minute, setMinute] = useState(minuteFrom(init));
  const [meridiem, setMeridiem] = useState<"AM" | "PM">(meridiemFrom(init));

  function commit(h: number, m: number, amp: "AM" | "PM") {
    let hh = h % 12;
    if (amp === "PM") hh += 12;
    if (hh === 24) hh = 12;
    if (amp === "AM" && hh === 12) hh = 0;
    onChange(`${String(hh).padStart(2, "0")}:${String(m).padStart(2, "0")}`);
  }

  return (
    <div>
      <div className="flex items-stretch gap-1 pb-2">
        <HourWheel value={hour} onChange={(n) => { setHour(n); commit(n, minute, meridiem); }} />
        <span className="wheel-colon flex items-center text-xl font-semibold text-muted">:</span>
        <MinuteWheel value={minute} onChange={(n) => { setMinute(n); commit(hour, n, meridiem); }} />
      </div>
      <div className="flex gap-1.5">
        {(["AM", "PM"] as const).map((m) => (
          <button
            key={m}
            type="button"
            onClick={() => { setMeridiem(m); commit(hour, minute, m); }}
            className={`flex-1 rounded-lg py-1.5 text-sm font-medium transition-colors ${
              meridiem === m ? "bg-primary text-white" : "border border-line text-muted"
            }`}
          >
            {m}
          </button>
        ))}
      </div>
    </div>
  );
}