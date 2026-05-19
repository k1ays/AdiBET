import { FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { useAuthStore } from "../store/auth";

export default function LoginPage() {
  const navigate = useNavigate();
  const setAuth = useAuthStore((s) => s.setAuth);
  const [email, setEmail] = useState("admin@adibet.local");
  const [password, setPassword] = useState("password");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const { data } = await api.post("/auth/login", { email, password });
      setAuth(data);
      navigate("/");
    } catch (e: any) {
      setError(e?.response?.data?.error?.message ?? "Login failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="max-w-md mx-auto glass rounded-2xl p-8">
      <h1 className="text-2xl font-bold mb-1">Welcome back</h1>
      <p className="text-slate-400 text-sm mb-6">Sign in to your AdiBET account</p>
      <form onSubmit={submit} className="space-y-4">
        <div>
          <label className="text-xs text-slate-400">Email</label>
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            className="mt-1 w-full bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
          />
        </div>
        <div>
          <label className="text-xs text-slate-400">Password</label>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            className="mt-1 w-full bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
          />
        </div>
        {error && <p className="text-rose-300 text-sm">{error}</p>}
        <button
          type="submit"
          disabled={busy}
          className="w-full py-2.5 rounded-xl bg-brand-500 hover:bg-brand-400 disabled:opacity-40 font-semibold"
        >
          {busy ? "Signing in..." : "Sign in"}
        </button>
      </form>
      <p className="mt-6 text-sm text-slate-400">
        No account?{" "}
        <Link to="/register" className="text-brand-200 hover:text-white">
          Create one
        </Link>
      </p>
    </div>
  );
}
