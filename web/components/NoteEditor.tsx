"use client";

import { useEditor, EditorContent } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import Underline from "@tiptap/extension-underline";
import TaskList from "@tiptap/extension-task-list";
import TaskItem from "@tiptap/extension-task-item";
import Placeholder from "@tiptap/extension-placeholder";
import { Mark, mergeAttributes } from "@tiptap/core";

type EditorProps = {
  content: string;
  onChange: (html: string) => void;
};

// Inline heading marks — applied only to selected text (like bold/italic).
const SIZES: Record<number, { size: string; weight: string; name: string; cmd: string }> = {
  1: { size: "1.5rem",  weight: "700", name: "headingL", cmd: "toggleHeadingL" },
  2: { size: "1.25rem", weight: "600", name: "headingM", cmd: "toggleHeadingM" },
  3: { size: "1.1rem",  weight: "600", name: "headingS", cmd: "toggleHeadingS" },
};

function makeHeadingMark(level: 1 | 2 | 3) {
  const cfg = SIZES[level];
  return Mark.create({
    name: cfg.name,
    addOptions() { return { HTMLAttributes: {} }; },
    parseHTML() { return [{ tag: `span[data-heading="${level}"]` }]; },
    renderHTML({ HTMLAttributes }) {
      return ["span", mergeAttributes(this.options.HTMLAttributes, HTMLAttributes, {
        "data-heading": String(level),
        style: `font-size:${cfg.size};font-weight:${cfg.weight}`,
      }), 0];
    },
    addCommands() {
      const others = Object.entries(SIZES)
        .filter(([l]) => Number(l) !== level)
        .map(([, v]) => v.name) as string[];
      type CmdCtx = {
        commands: { toggleMark: (name: string) => boolean; unsetMark: (name: string) => boolean; [k: string]: unknown };
      };
      return {
        [cfg.cmd]: () => (ctx: CmdCtx) => {
          // buang heading lain dulu, biar hanya satu font-size yg aktif
          others.forEach((n) => ctx.commands.unsetMark(n));
          return ctx.commands.toggleMark(cfg.name);
        },
      };
    },
    addKeyboardShortcuts() {
      const key = `Mod-Alt-${level}`;
      const run = () => {
        const cmd = (this.editor.commands as unknown as Record<string, () => boolean>)[cfg.cmd];
        return cmd();
      };
      return { [key]: run };
    },
  });
}

const I = (props: React.SVGProps<SVGSVGElement>) => (
  <svg
    viewBox="0 0 24 24"
    width="18"
    height="18"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
    strokeLinecap="round"
    strokeLinejoin="round"
    {...props}
  />
);

const ToolIcons: Record<string, React.ReactNode> = {
  undo: <I><path d="M9 14 4 9l5-5" /><path d="M4 9h11a5 5 0 0 1 0 10h-3" /></I>,
  redo: <I><path d="m15 14 5-5-5-5" /><path d="M20 9H9a5 5 0 0 0 0 10h3" /></I>,
  bulletList: <I><path d="M8 6h13M8 12h13M8 18h13" /><path d="M3 6h.01M3 12h.01M3 18h.01" /></I>,
  orderedList: <I><path d="M10 6h11M10 12h11M10 18h11" /><path d="M4 6h1v4M4 10h2M6 18H4c0-1 2-2 2-3s-1-1.5-2-1" /></I>,
  taskList: <I><path d="M9 6h11M9 12h11M9 18h11" /><path d="m3 6 1 1 2-2M3 12l1 1 2-2M3 18l1 1 2-2" /></I>,
  headingL: <I><path d="M4 5v14M4 12h8M12 5v14" /><path d="M18 18.5c0-1.2 1.2-1.8 1.2-2.6s-.8-1.4-2-1.4S17 14.6 17 15.4s.8 1.4 1.2 1.8" /><path d="M18 19.7c.6-.4 1.2-1.2 1.2-2.2" /></I>,
  headingM: <I><path d="M4 5v14M4 12h8M12 5v14" /><path d="M17.5 16.2a2.2 2.2 0 0 1-.8 2.3c.5.1 1 .5 1.3 1.1.5.9.3 2.1-.5 2.8a3.1 3.1 0 0 1-2.2.9 2.2 2.2 0 0 1-2.3-.8" /></I>,
  headingS: <I><path d="M4 5v14M4 12h8M12 5v14" /><path d="M18 15.2c0-1.2 1.2-1.8 1.2-2.6s-.8-1.4-2-1.4-2.2.8-2.2 2c0 1.8 2 2 2 3.2 0 1.2-1.2 1.8-1.2 2.6" /></I>,
  clear: <I><path d="M18 6 6 18M6 6l12 12" /></I>,
};

export default function TipTapEditor({ content, onChange }: EditorProps) {
  const editor = useEditor({
    extensions: [
      StarterKit.configure({ heading: false }),
      Underline,
      TaskList,
      TaskItem.configure({ nested: true }),
      Placeholder.configure({ placeholder: "Start writing your note…" }),
      makeHeadingMark(1),
      makeHeadingMark(2),
      makeHeadingMark(3),
    ],
    content,
    editorProps: {
      attributes: {
        class: "note-editor min-h-[55dvh] pt-4 focus:outline-none",
      },
    },
    onUpdate: ({ editor }) => onChange(editor.getHTML()),
  });

  if (!editor) return <div className="p-4 text-muted">Loading editor…</div>;

  const tools = [
    { key: "undo",     title: "Undo (Ctrl+Z)",         on: () => editor.chain().focus().undo().run(),        active: false },
    { key: "redo",     title: "Redo (Ctrl+Shift+Z)",   on: () => editor.chain().focus().redo().run(),        active: false },
    { key: "headingL", title: "Heading L (teks terpilih)", on: () => (editor.commands as unknown as Record<string, () => boolean>).toggleHeadingL(), active: editor.isActive("headingL") },
    { key: "headingM", title: "Heading M (teks terpilih)", on: () => (editor.commands as unknown as Record<string, () => boolean>).toggleHeadingM(), active: editor.isActive("headingM") },
    { key: "headingS", title: "Heading S (teks terpilih)", on: () => (editor.commands as unknown as Record<string, () => boolean>).toggleHeadingS(), active: editor.isActive("headingS") },
    { key: "bulletList", title: "Bullet list (- di awal)", on: () => editor.chain().focus().toggleBulletList().run(), active: editor.isActive("bulletList") },
    { key: "orderedList", title: "Numbered list (1. di awal)", on: () => editor.chain().focus().toggleOrderedList().run(), active: editor.isActive("orderedList") },
    { key: "taskList", title: "To-do list (ketik [] di awal)", on: () => editor.chain().focus().toggleTaskList().run(), active: editor.isActive("taskList") },
  ];

  return (
    <div className="px-3">
      <div className="scrollbar-none flex items-center gap-0.5 overflow-x-auto border-b border-line py-1">
        {tools.map((t, i) => {
          const divider = i === 1 || i === 5;
          return (
            <span key={t.key} className="flex items-center">
              {divider && <span className="mx-1 h-5 w-px shrink-0 bg-line" />}
              <button
                type="button"
                title={t.title}
                onMouseDown={(e) => {
                  e.preventDefault();
                  t.on();
                }}
                className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-muted transition-colors hover:bg-muted/10 hover:text-foreground ${
                  t.active ? "bg-primary/15 text-primary" : ""
                }`}
              >
                {ToolIcons[t.key]}
              </button>
            </span>
          );
        })}
        <span className="mx-1 h-5 w-px shrink-0 bg-line" />
        <button
          type="button"
          title="Bold (Ctrl+B)"
          onMouseDown={(e) => { e.preventDefault(); editor.chain().focus().toggleBold().run(); }}
          className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-sm font-bold text-muted transition-colors hover:bg-muted/10 hover:text-foreground ${editor.isActive("bold") ? "bg-primary/15 text-primary" : ""}`}
        >
          B
        </button>
        <button
          type="button"
          title="Italic (Ctrl+I)"
          onMouseDown={(e) => { e.preventDefault(); editor.chain().focus().toggleItalic().run(); }}
          className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-sm italic text-muted transition-colors hover:bg-muted/10 hover:text-foreground ${editor.isActive("italic") ? "bg-primary/15 text-primary" : ""}`}
        >
          I
        </button>
        <button
          type="button"
          title="Underline (Ctrl+U)"
          onMouseDown={(e) => { e.preventDefault(); editor.chain().focus().toggleUnderline().run(); }}
          className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-sm text-muted underline underline-offset-4 transition-colors hover:bg-muted/10 hover:text-foreground ${editor.isActive("underline") ? "bg-primary/15 text-primary" : ""}`}
        >
          U
        </button>
        <button
          type="button"
          title="Strikethrough (Ctrl+Shift+X)"
          onMouseDown={(e) => { e.preventDefault(); editor.chain().focus().toggleStrike().run(); }}
          className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-sm text-muted line-through transition-colors hover:bg-muted/10 hover:text-foreground ${editor.isActive("strike") ? "bg-primary/15 text-primary" : ""}`}
        >
          S
        </button>
        <button
          type="button"
          title="Clear formatting"
          onMouseDown={(e) => { e.preventDefault(); editor.chain().focus().unsetAllMarks().run(); }}
          className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-muted transition-colors hover:bg-muted/10 hover:text-foreground"
        >
          {ToolIcons.clear}
        </button>
      </div>
      <div
        onClick={() => editor.chain().focus().run()}
        className="min-h-[55dvh]"
      >
        <EditorContent editor={editor} />
      </div>
    </div>
  );
}