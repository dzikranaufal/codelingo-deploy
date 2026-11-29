import { useEffect, useRef, useState, type ReactNode } from "react";
import "./CodeBlock.css";

// Salin teks ke clipboard. Cadangan untuk browser/HTTP yang tidak punya navigator.clipboard.
async function copyToClipboard(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
      return true;
    }
  } catch {
    /* lanjut ke cadangan */
  }
  try {
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.setAttribute("readonly", "");
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    const ok = document.execCommand("copy");
    document.body.removeChild(ta);
    return ok;
  } catch {
    return false;
  }
}

interface CodeBoxProps {
  copyText: string; // teks yang disalin saat tombol Copy ditekan
  label?: string; // nama bahasa di pojok kiri atas
  children: ReactNode;
}

// Kotak kode: font monospace, indentasi terjaga, geser horizontal bila panjang, tombol Copy.
export function CodeBox({ copyText, label = "C", children }: CodeBoxProps) {
  const [state, setState] = useState<"idle" | "copied" | "failed">("idle");
  const timer = useRef<number | undefined>(undefined);

  useEffect(() => () => window.clearTimeout(timer.current), []);

  const handleCopy = async () => {
    const ok = await copyToClipboard(copyText);
    setState(ok ? "copied" : "failed");
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setState("idle"), 2000);
  };

  return (
    <div className="code-box">
      <div className="code-box__bar">
        <span className="code-box__lang">{label}</span>
        <button type="button" className="code-box__copy" onClick={handleCopy} aria-live="polite">
          {state === "copied" ? "Tersalin ✓" : state === "failed" ? "Gagal menyalin" : "Copy Code"}
        </button>
      </div>
      <pre className="code-box__pre">{children}</pre>
    </div>
  );
}

// Kode statis (soal tebak output, soal berkode, info).
export default function CodeBlock({ code, label }: { code: string; label?: string }) {
  return (
    <CodeBox copyText={code} label={label}>
      <code>{code}</code>
    </CodeBox>
  );
}
