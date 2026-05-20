import { useEffect, useState } from "react";
import { api } from "../api/client";

type BetItem = {
  match_id: string;
  market_type: string;
  selected_outcome: string;
  odd_value: string;
  result: string;
};

type Bet = {
  id: string;
  total_amount: string;
  total_odd: string;
  possible_win: string;
  status: string;
  created_at: string;
  items: BetItem[];
};

export default function BetsPage() {
  const [bets, setBets] = useState<Bet[]>([]);
  const [status, setStatus] = useState<string>("");

  async function load() {
    const params: Record<string, string> = { page_size: "50" };
    if (status) params.status = status;
    const { data } = await api.get("/bets", { params });
    setBets(data.items ?? []);
  }

  useEffect(() => {
    load();
  }, [status]);

  async function cancel(id: string) {
    await api.post(`/bets/${id}/cancel`);
    load();
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-end">
        <h1 className="text-3xl font-bold">My bets</h1>
        <select
          value={status}
          onChange={(e) => setStatus(e.target.value)}
          className="bg-slate-950/70 border border-white/10 rounded-lg px-3 py-2 text-sm"
        >
          <option value="">All</option>
          <option value="pending">Pending</option>
          <option value="won">Won</option>
          <option value="lost">Lost</option>
          <option value="cancelled">Cancelled</option>
        </select>
      </div>

      {bets.length === 0 ? (
        <div className="glass rounded-2xl p-8 text-center text-slate-400">
          You haven't placed any bets yet.
        </div>
      ) : (
        <div className="space-y-4">
          {bets.map((b) => (
            <div key={b.id} className="glass rounded-2xl p-5">
              <div className="flex justify-between items-center text-sm">
                <div>
                  <span className="text-slate-400">Bet ID</span>{" "}
                  <span className="font-mono text-xs">{b.id.slice(0, 8)}</span>
                </div>
                <div className="flex items-center gap-3">
                  <span
                    className={`px-2 py-0.5 rounded-full text-[10px] uppercase tracking-wider ${statusClass(
                      b.status,
                    )}`}
                  >
                    {b.status}
                  </span>
                  {b.status === "pending" && (
                    <button
                      onClick={() => cancel(b.id)}
                      className="text-xs text-rose-300 hover:text-rose-200"
                    >
                      Cancel
                    </button>
                  )}
                </div>
              </div>
              <div className="grid grid-cols-3 gap-4 mt-3 text-sm">
                <Info label="Stake" value={b.total_amount} />
                <Info label="Total odd" value={b.total_odd} />
                <Info label="Possible win" value={b.possible_win} />
              </div>
              <ul className="mt-4 divide-y divide-white/5">
                {b.items.map((it, idx) => (
                  <li key={idx} className="py-2 text-sm flex justify-between">
                    <span className="text-slate-400">
                      {it.market_type} · {it.selected_outcome}
                    </span>
                    <span className="flex gap-3 items-center">
                      <span>{it.odd_value}</span>
                      <span
                        className={`text-xs px-2 py-0.5 rounded-full ${resultClass(it.result)}`}
                      >
                        {it.result}
                      </span>
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function Info({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <div className="text-xs text-slate-400">{label}</div>
      <div className="font-semibold">{value}</div>
    </div>
  );
}

function statusClass(s: string) {
  switch (s) {
    case "won":
      return "bg-emerald-500/20 text-emerald-200";
    case "lost":
      return "bg-rose-500/20 text-rose-200";
    case "pending":
      return "bg-brand-500/20 text-brand-100";
    case "cancelled":
      return "bg-slate-500/20 text-slate-300";
    default:
      return "bg-slate-500/20 text-slate-300";
  }
}

function resultClass(s: string) {
  switch (s) {
    case "won":
      return "bg-emerald-500/20 text-emerald-200";
    case "lost":
      return "bg-rose-500/20 text-rose-200";
    default:
      return "bg-slate-500/20 text-slate-300";
  }
}
