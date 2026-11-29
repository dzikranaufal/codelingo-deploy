import { useState } from "react";
import type { FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import axios from "axios";
import { login, resendVerification } from "../services/authService";
import { apiErrorMessage } from "../services/errors";
import "./LoginPage.css";
import "./AuthEmail.css";

export default function LoginPage() {
  const navigate = useNavigate();
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  // Muncul bila login ditolak karena email belum diverifikasi (HTTP 403, code email_not_verified).
  const [needsVerify, setNeedsVerify] = useState(false);
  const [verifyEmail, setVerifyEmail] = useState("");
  const [verifyNote, setVerifyNote] = useState("");
  const [verifyError, setVerifyError] = useState("");
  const [resending, setResending] = useState(false);

  const handleResend = async () => {
    setVerifyNote("");
    setVerifyError("");
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(verifyEmail.trim())) {
      setVerifyError("Masukkan email yang dipakai saat mendaftar.");
      return;
    }
    setResending(true);
    try {
      const r = await resendVerification(verifyEmail.trim());
      setVerifyNote(r.message);
    } catch (err) {
      setVerifyError(apiErrorMessage(err, "Gagal mengirim ulang. Coba lagi."));
    } finally {
      setResending(false);
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setNeedsVerify(false);
    setVerifyNote("");
    setVerifyError("");

    if (!identifier.trim() || !password) {
      setError("Email/username dan password wajib diisi.");
      return;
    }

    setLoading(true);
    try {
      const data = await login({ identifier: identifier.trim(), password });
      localStorage.setItem("token", data.token);
      navigate("/profile", { replace: true });
    } catch (err) {
      if (axios.isAxiosError(err)) {
        if (!err.response) {
          setError("Tidak dapat terhubung ke server. Coba lagi nanti.");
        } else if (err.response.status === 401) {
          setError("Email/username atau password salah.");
        } else if (err.response.status === 403 && err.response.data?.code === "email_not_verified") {
          setError(err.response.data?.error ?? "Email belum diverifikasi.");
          setNeedsVerify(true);
          setVerifyEmail(identifier.includes("@") ? identifier.trim() : "");
        } else {
          setError(err.response.data?.error ?? err.response.data?.message ?? "Terjadi kesalahan. Coba lagi.");
        }
      } else {
        setError("Terjadi kesalahan yang tidak diketahui.");
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-page">
      <button className="login-close" aria-label="Tutup" onClick={() => navigate("/")}>
        ✕
      </button>
      <button className="btn btn-outline login-signup" onClick={() => navigate("/register")}>
        SIGN UP
      </button>

      <main className="login-container">
        <h1 className="login-title">Log in</h1>

        <form onSubmit={handleSubmit} noValidate>
          <input
            className="login-input"
            type="text"
            placeholder="Email or username"
            autoComplete="username"
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
          />

          <div className="password-wrapper">
            <input
              className="login-input"
              type="password"
              placeholder="Password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <button type="button" className="forgot-btn" onClick={() => navigate("/lupa-password")}>
              FORGOT?
            </button>
          </div>

          {error && <p className="login-error" role="alert">{error}</p>}

          {needsVerify && (
            <div className="auth-panel">
              <input
                className="login-input"
                type="email"
                placeholder="Email akun kamu"
                autoComplete="email"
                value={verifyEmail}
                onChange={(e) => setVerifyEmail(e.target.value)}
              />
              {verifyNote && <p className="auth-note auth-note--ok" role="status">{verifyNote}</p>}
              {verifyError && <p className="login-error" role="alert">{verifyError}</p>}
              <button type="button" className="btn btn-outline" disabled={resending} onClick={handleResend}>
                {resending ? "MENGIRIM..." : "KIRIM ULANG EMAIL VERIFIKASI"}
              </button>
            </div>
          )}

          <button type="submit" className="btn btn-primary" disabled={loading}>
            {loading ? "LOADING..." : "LOG IN"}
          </button>
        </form>

        

        {/* Social login belum ada endpoint backend, jadi sementara disabled */}
        
        
        

        <p className="login-terms">
          By signing in to CodeLingo, you agree to our <strong>Terms</strong> and{" "}
          <strong>Privacy Policy</strong>.
        </p>
      </main>
    </div>
  );
}