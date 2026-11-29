import { useState } from "react";
import type { FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { forgotPassword } from "../services/authService";
import { apiErrorMessage } from "../services/errors";
import "./LoginPage.css";
import "./AuthEmail.css";

const EMAIL_REGEX = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export default function ForgotPasswordPage() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [sentMessage, setSentMessage] = useState("");

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    if (!EMAIL_REGEX.test(email.trim())) {
      setError("Masukkan email yang valid.");
      return;
    }
    setLoading(true);
    try {
      const r = await forgotPassword(email.trim());
      setSentMessage(r.message);
    } catch (err) {
      setError(apiErrorMessage(err, "Gagal memproses permintaan. Coba lagi."));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-page">
      <button className="login-close" aria-label="Kembali" onClick={() => navigate("/login")}>
        ←
      </button>

      <main className="login-container">
        <h1 className="login-title">Lupa password</h1>

        {sentMessage ? (
          <>
            <p className="auth-note auth-note--ok" role="status">{sentMessage}</p>
            <p className="auth-note">Tautan berlaku 1 jam. Cek juga folder spam.</p>
            <button className="btn btn-primary" onClick={() => navigate("/login")}>
              KEMBALI KE LOGIN
            </button>
          </>
        ) : (
          <form onSubmit={handleSubmit} noValidate>
            <p className="auth-note">Masukkan email akunmu. Kami akan mengirim tautan untuk membuat password baru.</p>
            <input
              className="login-input"
              type="email"
              placeholder="Email"
              autoComplete="email"
              autoFocus
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
            {error && <p className="login-error" role="alert">{error}</p>}
            <button type="submit" className="btn btn-primary" disabled={loading}>
              {loading ? "MENGIRIM..." : "KIRIM TAUTAN RESET"}
            </button>
          </form>
        )}
      </main>
    </div>
  );
}
