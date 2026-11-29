import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { resetPassword } from "../services/authService";
import { apiErrorMessage } from "../services/errors";
import "./LoginPage.css";
import "./AuthEmail.css";

// Tujuan tautan di email reset: /reset-password?token=...
export default function ResetPasswordPage() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  // Token dibaca sekali lalu dihapus dari alamat (riwayat browser).
  const tokenRef = useRef(params.get("token") ?? "");
  const token = tokenRef.current;

  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [doneMessage, setDoneMessage] = useState("");

  useEffect(() => {
    window.history.replaceState(null, "", window.location.pathname);
  }, []);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    if (password.length < 8 || password.length > 72) {
      setError("Password harus 8 sampai 72 karakter.");
      return;
    }
    if (password !== confirm) {
      setError("Konfirmasi password tidak sama.");
      return;
    }
    setLoading(true);
    try {
      const r = await resetPassword(token, password);
      setDoneMessage(r.message);
    } catch (err) {
      setError(apiErrorMessage(err, "Gagal mengubah password. Coba lagi."));
    } finally {
      setLoading(false);
    }
  };

  if (!token) {
    return (
      <div className="login-page">
        <main className="login-container">
          <h1 className="login-title">Reset password</h1>
          <p className="auth-note auth-note--error" role="alert">Tautan reset tidak lengkap.</p>
          <button className="btn btn-primary" onClick={() => navigate("/lupa-password")}>
            MINTA TAUTAN BARU
          </button>
        </main>
      </div>
    );
  }

  return (
    <div className="login-page">
      <main className="login-container">
        <h1 className="login-title">Password baru</h1>

        {doneMessage ? (
          <>
            <p className="auth-note auth-note--ok" role="status">{doneMessage}</p>
            <button className="btn btn-primary" onClick={() => navigate("/login", { replace: true })}>
              LOG IN
            </button>
          </>
        ) : (
          <form onSubmit={handleSubmit} noValidate>
            <input
              className="login-input"
              type="password"
              placeholder="Password baru (min. 8 karakter)"
              autoComplete="new-password"
              autoFocus
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <input
              className="login-input"
              type="password"
              placeholder="Ulangi password baru"
              autoComplete="new-password"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
            />
            {error && <p className="login-error" role="alert">{error}</p>}
            <button type="submit" className="btn btn-primary" disabled={loading}>
              {loading ? "MENYIMPAN..." : "SIMPAN PASSWORD"}
            </button>
            <button type="button" className="auth-link" onClick={() => navigate("/lupa-password")}>
              Minta tautan baru
            </button>
          </form>
        )}
      </main>
    </div>
  );
}
