import { useEffect, useRef, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { verifyEmail } from "../services/authService";
import { apiErrorMessage } from "../services/errors";
import "./LoginPage.css";
import "./AuthEmail.css";

// Tujuan tautan di email verifikasi: /verifikasi-email?token=...
export default function VerifyEmailPage() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const token = params.get("token") ?? "";
  const [state, setState] = useState<"loading" | "ok" | "error">(token ? "loading" : "error");
  const [message, setMessage] = useState(token ? "" : "Tautan verifikasi tidak lengkap.");
  const started = useRef(false); // token sekali pakai: jangan dikirim dua kali (React StrictMode)

  useEffect(() => {
    if (!token || started.current) return;
    started.current = true;
    // Hapus token dari alamat agar tidak tersisa di riwayat browser.
    window.history.replaceState(null, "", window.location.pathname);

    verifyEmail(token)
      .then((r) => {
        setMessage(r.message);
        setState("ok");
      })
      .catch((err) => {
        setMessage(apiErrorMessage(err, "Verifikasi gagal. Coba lagi."));
        setState("error");
      });
  }, [token]);

  return (
    <div className="login-page">
      <main className="login-container">
        <h1 className="login-title">Verifikasi email</h1>
        {state === "loading" && <p className="auth-note" role="status">Memverifikasi email kamu...</p>}
        {state === "ok" && (
          <>
            <p className="auth-note auth-note--ok" role="status">{message}</p>
            <button className="btn btn-primary" onClick={() => navigate("/login", { replace: true })}>
              LOG IN
            </button>
          </>
        )}
        {state === "error" && (
          <>
            <p className="auth-note auth-note--error" role="alert">{message}</p>
            <p className="auth-note">Minta email verifikasi baru dari halaman login.</p>
            <button className="btn btn-primary" onClick={() => navigate("/login", { replace: true })}>
              KE HALAMAN LOGIN
            </button>
          </>
        )}
      </main>
    </div>
  );
}
