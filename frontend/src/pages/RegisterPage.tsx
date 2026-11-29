import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import axios from "axios";
import { register, resendVerification } from "../services/authService";
import { apiErrorMessage } from "../services/errors";
import type { RegisterResponse } from "../types/auth";
import "./LoginPage.css"; // dipakai ulang untuk gaya tombol, input, dll
import "./RegisterPage.css";
import "./AuthEmail.css";

const RESEND_COOLDOWN = 60; // detik, sama dengan jeda di backend

const MIN_AGE = 5;
const MAX_AGE = 120;
const EMAIL_REGEX = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export default function RegisterPage() {
  const navigate = useNavigate();

  const [step, setStep] = useState<1 | 2>(1);
  const [age, setAge] = useState("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  // Setelah mendaftar: akun harus diverifikasi lewat email sebelum bisa login.
  const [registered, setRegistered] = useState<RegisterResponse | null>(null);
  const [resendNote, setResendNote] = useState("");
  const [resendError, setResendError] = useState("");
  const [cooldown, setCooldown] = useState(0);

  useEffect(() => {
    if (cooldown <= 0) return;
    const t = window.setTimeout(() => setCooldown((c) => c - 1), 1000);
    return () => window.clearTimeout(t);
  }, [cooldown]);

  const handleResend = async () => {
    if (!registered || cooldown > 0) return;
    setResendNote("");
    setResendError("");
    try {
      const r = await resendVerification(registered.email);
      setResendNote(r.message);
      setCooldown(RESEND_COOLDOWN);
    } catch (err) {
      setResendError(apiErrorMessage(err, "Gagal mengirim ulang. Coba lagi."));
    }
  };

  // ---------- Langkah 1: umur ----------
  const handleAgeSubmit = (e: FormEvent) => {
    e.preventDefault();
    setError("");

    const ageNumber = Number(age);
    if (!age || !Number.isInteger(ageNumber)) {
      setError("Masukkan umur kamu dalam angka.");
      return;
    }
    if (ageNumber < MIN_AGE || ageNumber > MAX_AGE) {
      setError(`Umur harus antara ${MIN_AGE} dan ${MAX_AGE} tahun.`);
      return;
    }
    setStep(2);
  };

  // ---------- Langkah 2: akun ----------
  const handleRegisterSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");

    if (!username.trim() || !email.trim() || !password) {
      setError("Semua kolom wajib diisi.");
      return;
    }
    if (!EMAIL_REGEX.test(email.trim())) {
      setError("Format email tidak valid.");
      return;
    }
    if (password.length < 8) {
      setError("Password minimal 8 karakter.");
      return;
    }

    setLoading(true);
    try {
      const data = await register({
        age: Number(age),
        username: username.trim(),
        email: email.trim(),
        password,
      });
      setRegistered(data);
      setCooldown(RESEND_COOLDOWN);
    } catch (err) {
      if (axios.isAxiosError(err)) {
        if (!err.response) {
          setError("Tidak dapat terhubung ke server. Coba lagi nanti.");
        } else if (err.response.status === 409) {
          setError("Email atau username sudah terdaftar.");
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

  if (registered) {
    return (
      <div className="login-page">
        <main className="login-container">
          <h1 className="login-title">Cek email kamu</h1>
          <p className={`auth-note ${registered.email_sent ? "auth-note--ok" : "auth-note--error"}`} role="status">
            {registered.message}
          </p>
          <p className="auth-note">Tautan berlaku 24 jam. Cek juga folder spam.</p>
          {resendNote && <p className="auth-note auth-note--ok" role="status">{resendNote}</p>}
          {resendError && <p className="login-error" role="alert">{resendError}</p>}
          <button className="btn btn-primary" onClick={() => navigate("/login", { replace: true })}>
            KE HALAMAN LOGIN
          </button>
          <button type="button" className="auth-link" disabled={cooldown > 0} onClick={handleResend}>
            {cooldown > 0 ? `Kirim ulang email (${cooldown}d)` : "Kirim ulang email verifikasi"}
          </button>
        </main>
      </div>
    );
  }

  const handleBack = () => {
    setError("");
    if (step === 2) setStep(1);
    else navigate("/");
  };

  return (
    <div className="login-page">
      <button
        className="login-close"
        aria-label={step === 2 ? "Kembali" : "Tutup"}
        onClick={handleBack}
      >
        {step === 2 ? "←" : "✕"}
      </button>
      <button className="btn btn-outline login-signup" onClick={() => navigate("/login")}>
        LOGIN
      </button>

      <main className="login-container">
        {step === 1 ? (
          <>
            <h1 className="login-title">How old are you?</h1>

            <form onSubmit={handleAgeSubmit} noValidate>
              <div className="input-wrapper">
                <input
                  className="login-input"
                  type="number"
                  inputMode="numeric"
                  placeholder="Age"
                  value={age}
                  autoFocus
                  onChange={(e) => setAge(e.target.value)}
                />
                {age && (
                  <button
                    type="button"
                    className="clear-btn"
                    aria-label="Hapus"
                    onClick={() => setAge("")}
                  >
                    ✕
                  </button>
                )}
              </div>

              <p className="login-hint">
                Providing your age ensures you get the right CodeLingo experience.
              </p>

              {error && <p className="login-error" role="alert">{error}</p>}

              <button type="submit" className="btn btn-primary">NEXT</button>
            </form>

            

            {/* Belum ada backend OAuth, jadi sementara disabled */}
            <div className="social-row">
              
              
            </div>
          </>
        ) : (
          <>
            <h1 className="login-title">Create your profile</h1>

            <form onSubmit={handleRegisterSubmit} noValidate>
              <input
                className="login-input"
                type="text"
                placeholder="Username"
                autoComplete="username"
                value={username}
                autoFocus
                onChange={(e) => setUsername(e.target.value)}
              />
              <input
                className="login-input"
                type="email"
                placeholder="Email"
                autoComplete="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
              <input
                className="login-input"
                type="password"
                placeholder="Password (min. 8 karakter)"
                autoComplete="new-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />

              {error && <p className="login-error" role="alert">{error}</p>}

              <button type="submit" className="btn btn-primary" disabled={loading}>
                {loading ? "LOADING..." : "CREATE ACCOUNT"}
              </button>
            </form>
          </>
        )}

        <p className="login-terms">
          By signing in to CodeLingo, you agree to our <strong>Terms</strong> and{" "}
          <strong>Privacy Policy</strong>.
        </p>
      </main>
    </div>
  );
}