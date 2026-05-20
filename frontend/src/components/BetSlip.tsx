import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { useAuthStore } from "../store/auth";
import { useBetSlip } from "../store/betslip";

export default function BetSlip() {
  const slip = useBetSlip();
  const profile = useAuthStore((s) => s.profile);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const navigate = useNavigate();

  const totalOdd = useMemo(() => {
    return slip.items.reduce((acc, it) => acc * parseFloat(it.oddValue || "1"), 1);
  }, [slip.items]);

  const possibleWin = useMemo(() => {
    const stake = parseFloat(slip.stake);
    if (Number.isNaN(stake)) return 0;
    return stake * totalOdd;
  }, [slip.stake, totalOdd]);

  async function placeBet() {
    setError(null);
    if (!profile) {
      navigate("/login");
      return;
    }
    if (slip.items.length === 0) return;
    setBusy(true);
    try {
      await api.post("/bets", {
        stake: slip.stake,
        items: slip.items.map((it) => ({ match_id: it.matchId, odd_id: it.oddId })),
      });
      slip.clear();
      navigate("/bets");
    } catch (e: any) {
      setError(e?.response?.data?.error?.message ?? "Failed to place bet");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="glass rounded-2xl p-5 sticky top-24">
      <div className="flex items-center justify-between mb-3">
        <h2 className="font-semibold text-lg">Bet slip</h2>
        {slip.items.length > 0 && (
          <button className="text-xs text-slate-400 hover:text-white" onClick={slip.clear}>
            Clear
          </button>
        )}
      </div>
      {slip.items.length === 0 ? (
        <p className="text-sm text-slate-400">
          Pick odds from matches to build a slip.
        </p>
      ) : (
        <ul className="space-y-2 mb-4">
          {slip.items.map((it) => (
            <li
              key={it.oddId}
              className="flex justify-between items-start text-sm bg-white/5 rounded-xl p-3"
            >
              <div className="min-w-0">
                <p className="font-medium truncate">{it.matchTitle}</p>
                <p className="text-xs text-slate-400">
                  {it.marketType} · {it.outcome}
                </p>
              </div>
              <div className="flex flex-col items-end ml-2">
                <span className="text-brand-200 font-semibold">{it.oddValue}</span>
                <button
                  className="text-xs text-slate-400 hover:text-rose-300"
                  onClick={() => slip.remove(it.oddId)}
                >
                  remove
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}

      <label className="text-xs text-slate-400" htmlFor="stake">
        Stake
      </label>
      <input
        id="stake"
        type="number"
        min="1"
        step="0.01"
        className="w-full mt-1 bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
        value={slip.stake}
        onChange={(e) => slip.setStake(e.target.value)}
      />
      <div className="flex justify-between text-sm mt-3">
        <span className="text-slate-400">Total odd</span>
        <span className="font-semibold">{totalOdd.toFixed(2)}</span>
      </div>
      <div className="flex justify-between text-sm">
        <span className="text-slate-400">Possible win</span>
        <span className="font-semibold text-brand-200">
          {Number.isFinite(possibleWin) ? possibleWin.toFixed(2) : "0.00"}
        </span>
      </div>
      {error && <p className="text-rose-300 text-sm mt-3">{error}</p>}
      <button
        type="button"
        disabled={busy || slip.items.length === 0}
        onClick={placeBet}
        className="mt-4 w-full py-2.5 rounded-xl bg-brand-500 hover:bg-brand-400 disabled:opacity-40 disabled:cursor-not-allowed transition-colors font-semibold"
      >
        {busy ? "Placing..." : "Place bet"}
      </button>
    </div>
  );
}
