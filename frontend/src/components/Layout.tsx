import { Link, NavLink, Outlet, useNavigate } from "react-router-dom";
import { useAuthStore } from "../store/auth";
import BetSlip from "./BetSlip";

const navLinkClass = ({ isActive }: { isActive: boolean }) =>
  `px-3 py-2 rounded-lg text-sm font-medium transition-colors ${
    isActive ? "bg-brand-500/20 text-brand-100" : "text-slate-300 hover:text-white hover:bg-white/5"
  }`;

export default function Layout() {
  const profile = useAuthStore((s) => s.profile);
  const logout = useAuthStore((s) => s.logout);
  const navigate = useNavigate();

  return (
    <div className="min-h-screen flex flex-col">
      <header className="sticky top-0 z-30 backdrop-blur bg-slate-950/60 border-b border-white/5">
        <div className="max-w-7xl mx-auto px-4 lg:px-8 py-4 flex items-center gap-6">
          <Link to="/" className="text-2xl font-bold tracking-tight">
            <span className="text-brand-400">Adi</span>BET
          </Link>
          <nav className="flex items-center gap-1 flex-1">
            <NavLink to="/" className={navLinkClass} end>
              Matches
            </NavLink>
            <NavLink to="/leaderboard" className={navLinkClass}>
              Leaderboard
            </NavLink>
            {profile && (
              <>
                <NavLink to="/bets" className={navLinkClass}>
                  My Bets
                </NavLink>
                <NavLink to="/wallet" className={navLinkClass}>
                  Wallet
                </NavLink>
                {profile.role === "admin" && (
                  <NavLink to="/admin" className={navLinkClass}>
                    Admin
                  </NavLink>
                )}
              </>
            )}
          </nav>
          <div className="flex items-center gap-3 text-sm">
            {profile ? (
              <>
                <Link to="/profile" className="text-slate-200 hover:text-white">
                  {profile.username}
                </Link>
                <button
                  type="button"
                  className="px-3 py-1.5 rounded-lg bg-white/5 hover:bg-white/10 text-slate-200"
                  onClick={() => {
                    logout();
                    navigate("/");
                  }}
                >
                  Logout
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="text-slate-200 hover:text-white">
                  Sign in
                </Link>
                <Link
                  to="/register"
                  className="px-3 py-1.5 rounded-lg bg-brand-500 text-white hover:bg-brand-400 transition-colors"
                >
                  Register
                </Link>
              </>
            )}
          </div>
        </div>
      </header>

      <div className="flex-1 max-w-7xl w-full mx-auto px-4 lg:px-8 py-8 grid grid-cols-1 lg:grid-cols-[1fr_320px] gap-8">
        <main className="min-w-0">
          <Outlet />
        </main>
        <aside className="hidden lg:block">
          <BetSlip />
        </aside>
      </div>

      <footer className="text-center text-xs text-slate-500 py-6 border-t border-white/5">
        © {new Date().getFullYear()} AdiBET. For demo purposes only.
      </footer>
    </div>
  );
}
