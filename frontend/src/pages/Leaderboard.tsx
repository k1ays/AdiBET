import { useEffect, useState } from "react";
import { api } from "../api/client";

type Entry = {
  user_id: string;
  username: string;
  total_won: string;
  won_bets: number;
};

export default function LeaderboardPage() {
  const [entries, setEntries] = useState<Entry[]>([]);

  useEffect(() => {
    api.get("/bets/leaderboard").then((r) => setEntries(r.data ?? []));
  }, []);

  return (
    <div className="glass rounded-2xl p-6">
      <h1 className="text-2xl font-bold mb-4">Leaderboard</h1>
      {entries.length === 0 ? (
        <p className="text-slate-400 text-sm">No winners yet.</p>
      ) : (
        <table className="w-full text-sm">
          <thead>
            <tr className="text-slate-400 text-left text-xs uppercase tracking-wider">
              <th className="pb-2">#</th>
              <th className="pb-2">User</th>
              <th className="pb-2">Won bets</th>
              <th className="pb-2 text-right">Total winnings</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-white/5">
            {entries.map((e, idx) => (
              <tr key={e.user_id} className="py-2">
                <td className="py-3 font-semibold">{idx + 1}</td>
                <td>{e.username || e.user_id.slice(0, 8)}</td>
                <td>{e.won_bets}</td>
                <td className="text-right text-emerald-200 font-semibold">{e.total_won}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
