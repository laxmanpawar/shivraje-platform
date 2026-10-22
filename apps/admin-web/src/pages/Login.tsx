import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { api, setSession } from "../shared/api";
import { Alert, Button, Field, Input } from "../shared/ui";

export default function Login() {
  const nav = useNavigate();
  const [identifier, setIdentifier] = useState("SH0001");
  const [password, setPassword] = useState("Shivraje@123");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      const data = await api.login(identifier, password);
      setSession(data.accessToken, data.refreshToken, JSON.stringify(data.user));
      nav("/");
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "Login failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="login-wrap">
      <section className="login-hero">
        <div className="brand-mark" style={{ width: 56, height: 56, borderRadius: 16 }}>
          <svg width="32" height="32" viewBox="0 0 32 32" aria-hidden>
            <circle cx="16" cy="16" r="6" fill="#f5b400" />
            <g stroke="#f5b400" strokeWidth="2" strokeLinecap="round">
              <path d="M16 3v3M16 26v3M3 16h3M26 16h3M6.5 6.5l2.2 2.2M23.3 23.3l2.2 2.2M25.5 6.5l-2.2 2.2M8.7 23.3l-2.2 2.2" />
            </g>
          </svg>
        </div>
        <h1>Shivraje Enterprises</h1>
        <p>Solar installation workforce and payment management. From installation to payment, in one place.</p>
        <ul className="login-points">
          <li>Track sites from assignment through approval</li>
          <li>Manage installers, helpers, and rate cards</li>
          <li>Calculate earnings and record payments</li>
        </ul>
      </section>
      <div className="login-panel">
        <form className="login-card" onSubmit={onSubmit}>
          <h2>Sign in</h2>
          <p className="muted">Use an employee code or mobile number.</p>
          <Field label="Employee code or mobile">
            <Input value={identifier} onChange={(e) => setIdentifier(e.target.value)} autoComplete="username" />
          </Field>
          <Field label="Password">
            <Input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" />
          </Field>
          <Alert>{err}</Alert>
          <Button type="submit" disabled={busy}>
            {busy ? "Signing in…" : "Sign in"}
          </Button>
        </form>
      </div>
    </div>
  );
}
