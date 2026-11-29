import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { MouseEvent as ReactMouseEvent, PointerEvent as ReactPointerEvent } from "react";
import CodeBlock, { CodeBox } from "./CodeBlock";
import type {
  AnswerValue,
  ChoiceStep,
  DragFillStep,
  InfoStep,
  LessonStep,
  PlaygroundStep,
  TakeawayStep,
} from "../types/lesson";

// onReady: null = belum bisa diperiksa; selain itu = jawaban yang siap dikirim
type OnReady = (answer: AnswerValue | null) => void;
interface Props<T> {
  step: T;
  locked: boolean;
  onReady: OnReady;
}

/* ---------- Info ---------- */
function InfoView({ step }: { step: InfoStep }) {
  return (
    <div>
      <h1 className="ls-title">{step.title}</h1>
      {step.paragraphs?.map((p, i) => (
        <p key={i} className="ls-text">{p}</p>
      ))}
      {step.bullets && (
        <ul className="ls-list">
          {step.bullets.map((b, i) => (
            <li key={i}>{b}</li>
          ))}
        </ul>
      )}
      {step.footer && <p className="ls-text">{step.footer}</p>}
      {step.code && <CodeBlock code={step.code} />}
    </div>
  );
}

/* ---------- Takeaway ---------- */
function TakeawayView({ step }: { step: TakeawayStep }) {
  return (
    <div>
      <h1 className="ls-title">{step.title}</h1>
      <p className="ls-text">Awesome! You completed your lesson 🚀. Remember:</p>
      {step.points.map((p, i) => (
        <p key={i} className="ls-text">💡 {p}</p>
      ))}
      <h2 className="ls-subtitle">What's next?</h2>
      <p className="ls-text">{step.next}</p>
    </div>
  );
}

/* ---------- Drag & drop melengkapi kode ---------- */
// Dibangun di atas Pointer Events agar sama di desktop (mouse) dan mobile (sentuh);
// HTML5 drag-and-drop tidak bekerja di layar sentuh. Selain menarik, potongan bisa
// diketuk: potongan di bank mengisi slot kosong pertama, potongan di slot kembali ke bank.
const DRAG_THRESHOLD = 6; // px sebelum gerakan dianggap tarikan, bukan ketukan

interface DragState {
  chip: number;
  from: number | null; // slot asal; null = dari bank
  x: number;
  y: number;
}

function DragFillView({
  step,
  locked,
  onReady,
  slotResults,
}: Props<DragFillStep> & { slotResults: boolean[] | null }) {
  const parts = step.template.split("{{}}");
  const slotCount = parts.length - 1;

  const [placed, setPlaced] = useState<(number | null)[]>(() =>
    Array.from({ length: slotCount }, () => null)
  );
  const [drag, setDrag] = useState<DragState | null>(null);
  const [hover, setHover] = useState<number | "bank" | null>(null);
  const lockedRef = useRef(locked);
  useEffect(() => {
    lockedRef.current = locked;
  }, [locked]);

  useEffect(() => {
    if (placed.some((p) => p === null)) onReady(null);
    else onReady(placed.map((p) => step.bank[p as number]));
  }, [placed, step, onReady]);

  // ---- aksi pada state ----
  const placeFirstEmpty = (chip: number) =>
    setPlaced((prev) => {
      if (prev.includes(chip)) return prev;
      const target = prev.indexOf(null);
      if (target < 0) return prev;
      const next = [...prev];
      next[target] = chip;
      return next;
    });

  // Memindahkan potongan ke slot tertentu. Slot terisi + potongan dari slot lain = tukar;
  // slot terisi + potongan dari bank = ganti (potongan lama kembali ke bank).
  const moveToSlot = (chip: number, slot: number) =>
    setPlaced((prev) => {
      const cur = prev.indexOf(chip);
      if (cur === slot) return prev;
      const next = [...prev];
      const occupant = next[slot];
      if (cur >= 0) next[cur] = occupant;
      next[slot] = chip;
      return next;
    });

  const returnToBank = (chip: number) =>
    setPlaced((prev) => prev.map((p) => (p === chip ? null : p)));

  const dropTargetAt = (x: number, y: number): number | "bank" | null => {
    const el = document.elementFromPoint(x, y);
    const slotEl = el?.closest<HTMLElement>("[data-slot]");
    if (slotEl) return Number(slotEl.dataset.slot);
    if (el?.closest("[data-bank]")) return "bank";
    return null;
  };

  const startPointer = (e: ReactPointerEvent, chip: number, from: number | null) => {
    if (lockedRef.current) return;
    if (e.pointerType === "mouse" && e.button !== 0) return;

    const startX = e.clientX;
    const startY = e.clientY;
    let moved = false;

    const onMove = (ev: PointerEvent) => {
      if (!moved && Math.hypot(ev.clientX - startX, ev.clientY - startY) < DRAG_THRESHOLD) return;
      moved = true;
      setDrag({ chip, from, x: ev.clientX, y: ev.clientY });
      setHover(dropTargetAt(ev.clientX, ev.clientY));
    };
    const cleanup = () => {
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", onUp);
      window.removeEventListener("pointercancel", onCancel);
      setDrag(null);
      setHover(null);
    };
    const onUp = (ev: PointerEvent) => {
      cleanup();
      if (!moved) {
        // ketukan
        if (from === null) placeFirstEmpty(chip);
        else returnToBank(chip);
        return;
      }
      const target = dropTargetAt(ev.clientX, ev.clientY);
      if (typeof target === "number") moveToSlot(chip, target);
      else if (target === "bank" || from !== null) returnToBank(chip); // dilepas di bank/di luar slot
    };
    const onCancel = () => cleanup();

    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", onUp);
    window.addEventListener("pointercancel", onCancel);
  };

  // Klik dari keyboard (Enter/Spasi) punya detail === 0; klik mouse/sentuh sudah ditangani pointer.
  const keyboardTap = (e: ReactMouseEvent, chip: number, from: number | null) => {
    if (e.detail !== 0 || lockedRef.current) return;
    if (from === null) placeFirstEmpty(chip);
    else returnToBank(chip);
  };

  const slotClass = (i: number) => {
    let cls = "ls-blank";
    if (placed[i] !== null) cls += " ls-blank--filled";
    if (hover === i) cls += " ls-blank--hover";
    if (slotResults) cls += slotResults[i] ? " ls-blank--correct" : " ls-blank--wrong";
    return cls;
  };

  const chipClass = (i: number, base: string) => {
    let cls = base;
    if (drag?.chip === i) cls += " ls-chip--lifting";
    return cls;
  };

  // Teks untuk tombol Copy: slot kosong ditulis ___
  const copyText = parts
    .map((text, i) => text + (i < slotCount ? (placed[i] !== null ? step.bank[placed[i] as number] : "___") : ""))
    .join("");

  return (
    <div>
      <h1 className="ls-title">{step.prompt}</h1>
      <p className="ls-hint">Tarik potongan kode ke slot, atau ketuk untuk mengisi.</p>

      <CodeBox copyText={copyText}>
        {parts.map((text, i) => (
          <span key={i}>
            {text}
            {i < slotCount && (
              <span className={slotClass(i)} data-slot={i} role="group" aria-label={`Slot ${i + 1}`}>
                {placed[i] !== null && (
                  <button
                    type="button"
                    className={chipClass(
                      placed[i] as number,
                      `ls-chip ls-chip--in${slotResults ? (slotResults[i] ? " ls-chip--correct" : " ls-chip--wrong") : ""}`
                    )}
                    disabled={locked}
                    onPointerDown={(e) => startPointer(e, placed[i] as number, i)}
                    onClick={(e) => keyboardTap(e, placed[i] as number, i)}
                  >
                    {step.bank[placed[i] as number]}
                  </button>
                )}
              </span>
            )}
          </span>
        ))}
      </CodeBox>

      <div className={`ls-bank${hover === "bank" ? " ls-bank--hover" : ""}`} data-bank>
        {step.bank.map((label, idx) =>
          placed.includes(idx) ? (
            <span key={idx} className="ls-chip ls-chip--ghost" aria-hidden="true">{label}</span>
          ) : (
            <button
              key={idx}
              type="button"
              className={chipClass(idx, "ls-chip")}
              disabled={locked}
              onPointerDown={(e) => startPointer(e, idx, null)}
              onClick={(e) => keyboardTap(e, idx, null)}
            >
              {label}
            </button>
          )
        )}
      </div>

      {drag &&
        createPortal(
          <div className="ls-chip ls-chip--drag" style={{ left: drag.x, top: drag.y }}>
            {step.bank[drag.chip]}
          </div>,
          document.body
        )}
    </div>
  );
}

/* ---------- Playground (SIMULASI di browser, bukan compiler asli) ---------- */
interface RunResult {
  output: string;
  error?: string;
}

function runSimulated(code: string): RunResult {
  if (!/#include\s*<stdio\.h>/.test(code)) {
    return { output: "", error: "error: tambahkan #include <stdio.h> di baris pertama." };
  }
  if (!/int\s+main\s*\(\s*\)\s*\{/.test(code)) {
    return { output: "", error: "error: fungsi int main() { ... } tidak ditemukan." };
  }
  const calls = code.match(/printf\s*\(/g) ?? [];
  const valid = [...code.matchAll(/printf\s*\(\s*"((?:[^"\\]|\\.)*)"\s*\)\s*;/g)];
  if (valid.length !== calls.length) {
    return {
      output: "",
      error: 'error: periksa penulisan printf("teks"); (tanda kutip, kurung, dan titik koma).',
    };
  }
  const output = valid
    .map((m) =>
      m[1].replace(/\\(n|t|"|\\)/g, (_, c: string) =>
        c === "n" ? "\n" : c === "t" ? "\t" : c
      )
    )
    .join("");
  return { output };
}

function PlaygroundView({ step, locked, onReady }: Props<PlaygroundStep>) {
  const [code, setCode] = useState(step.initialCode);
  const [result, setResult] = useState<RunResult | null>(null);
  const [runs, setRuns] = useState(0);

  // Playground tidak dinilai backend: cukup sudah dijalankan tanpa error.
  useEffect(() => {
    onReady(result !== null && !result.error ? 1 : null);
  }, [result, onReady]);

  const lineCount = code.split("\n").length;

  const handleRun = () => {
    setResult(runSimulated(code));
    setRuns((n) => n + 1);
  };

  return (
    <div>
      {step.title && <h1 className="ls-title">{step.title}</h1>}
      <p className="ls-text">{step.prompt}</p>

      <div className="ls-editor">
        <div className="ls-editor__body">
          <div className="ls-editor__lines" aria-hidden="true">
            {Array.from({ length: lineCount }, (_, i) => (
              <div key={i}>{i + 1}</div>
            ))}
          </div>
          <textarea
            className="ls-editor__input"
            value={code}
            spellCheck={false}
            wrap="off"
            readOnly={!step.editable || locked}
            style={{ height: lineCount * 24 + 24 }}
            onChange={(e) => setCode(e.target.value)}
          />
        </div>
        <div className="ls-editor__bar">
          <button
            type="button"
            className="ls-editor__reset"
            disabled={!step.editable}
            onClick={() => {
              setCode(step.initialCode);
              setResult(null);
            }}
          >
            ↺ Reset code
          </button>
          <button type="button" className="ls-editor__run" onClick={handleRun}>
            RUN ▶
          </button>
        </div>
      </div>

      {result && (
        <div key={runs} className={`ls-output ${result.error ? "ls-output--error" : ""}`}>
          <div className="ls-output__label">OUTPUT</div>
          <pre className="ls-output__text">{result.error ?? result.output}</pre>
        </div>
      )}
      <p className="ls-note">Simulasi sederhana, bukan compiler C asli.</p>
    </div>
  );
}

/* ---------- Pilihan ganda ---------- */
function ChoiceView({
  step,
  locked,
  onReady,
  correctIndex,
  wrongIndex,
}: Props<ChoiceStep> & { correctIndex: number | null; wrongIndex: number | null }) {
  const [selected, setSelected] = useState<number | null>(null);

  useEffect(() => {
    onReady(selected);
  }, [selected, onReady]);

  return (
    <div>
      <h1 className="ls-title">{step.prompt}</h1>
      {step.code && <CodeBlock code={step.code} />}
      {step.options.map((opt, i) => {
        let cls = "ls-option";
        if (selected === i) cls += " ls-option--selected";
        if (correctIndex === i) cls += " ls-option--correct";
        if (wrongIndex === i) cls += " ls-option--wrong";
        return (
          <button
            key={i}
            type="button"
            className={cls}
            disabled={locked}
            onClick={() => setSelected(i)}
          >
            {opt}
          </button>
        );
      })}
    </div>
  );
}

/* ---------- Dispatcher ---------- */
export function StepView({
  step,
  locked,
  onReady,
  correctIndex = null,
  wrongIndex = null,
  slotResults = null,
}: Props<LessonStep> & {
  correctIndex?: number | null;
  wrongIndex?: number | null;
  slotResults?: boolean[] | null;
}) {
  switch (step.type) {
    case "info":
      return <InfoView step={step} />;
    case "takeaway":
      return <TakeawayView step={step} />;
    case "dragfill":
      return <DragFillView step={step} locked={locked} onReady={onReady} slotResults={slotResults} />;
    case "playground":
      return <PlaygroundView step={step} locked={locked} onReady={onReady} />;
    case "choice":
      return (
        <ChoiceView
          step={step}
          locked={locked}
          onReady={onReady}
          correctIndex={correctIndex}
          wrongIndex={wrongIndex}
        />
      );
  }
}

export function isInteractive(step: LessonStep): boolean {
  return step.type === "dragfill" || step.type === "playground" || step.type === "choice";
}