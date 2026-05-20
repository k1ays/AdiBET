import { FormEvent, useEffect, useState } from "react";
import { api } from "../api/client";

type Sport = { id: string; name: string };
type Match = {
  id: string;
  sport_name: string;
  home_team: { name: string };
  away_team: { name: string };
  status: string;
};

export default function AdminPage() {
  const [sports, setSports] = useState<Sport[]>([]);
  const [matches, setMatches] = useState<Match[]>([]);
  const [sportId, setSportId] = useState("");
  const [homeId, setHomeId] = useState("");
  const [awayId, setAwayId] = useState("");
  const [startsIn, setStartsIn] = useState("60");
  const [message, setMessage] = useState<string | null>(null);

  async function load() {
    const [s, m] = await Promise.all([api.get("/matches/sports"), api.get("/matches", { params: { page_size: 30 } })]);
    setSports(s.data ?? []);
    setMatches(m.data.items ?? []);
  }

  useEffect(() => {
    load();
  }, []);

  async function createMatch(e: FormEvent) {
    e.preventDefault();
    const startTime = new Date(Date.now() + parseInt(startsIn, 10) * 1000).toISOString();
    try {
      await api.post("/admin/matches", {
        sport_id: sportId, home_team_id: homeId, away_team_id: awayId, start_time: startTime,
      });
      setMessage("Match created.");
      load();
    } catch (e: any) {
      setMessage(e?.response?.data?.error?.message ?? "Failed");
    }
  }

  async function close(id: string) {
    await api.post(`/admin/matches/${id}/close`);
    load();
  }

  return (
    <div className="space-y-6">
      <div className="glass rounded-2xl p-6">
        <h2 className="text-xl font-bold mb-3">Create match</h2>
        <form onSubmit={createMatch} className="grid grid-cols-2 gap-3 text-sm">
          <select
            value={sportId}
            onChange={(e) => setSportId(e.target.value)}
            required
            className="bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
          >
            <option value="">Sport</option>
            {sports.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
          <input
            type="number"
            min="10"
            value={startsIn}
            onChange={(e) => setStartsIn(e.target.value)}
            placeholder="Starts in (seconds)"
            className="bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
          />
          <input
            value={homeId}
            onChange={(e) => setHomeId(e.target.value)}
            placeholder="Home team UUID"
            required
            className="bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
          />
          <input
            value={awayId}
            onChange={(e) => setAwayId(e.target.value)}
            placeholder="Away team UUID"
            required
            className="bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
          />
          <button className="col-span-2 py-2 rounded-lg bg-brand-500 hover:bg-brand-400 font-semibold">
            Create match
          </button>
        </form>
        {message && <p className="text-sm text-slate-300 mt-3">{message}</p>}
      </div>

      <div className="glass rounded-2xl p-6">
        <h2 className="text-xl font-bold mb-3">Matches</h2>
        <table className="w-full text-sm">
          <thead className="text-slate-400 text-xs uppercase tracking-wider">
            <tr>
              <th className="text-left pb-2">Sport</th>
              <th className="text-left pb-2">Match</th>
              <th className="text-left pb-2">Status</th>
              <th className="text-right pb-2">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-white/5">
            {matches.map((m) => (
              <tr key={m.id}>
                <td className="py-2">{m.sport_name}</td>
                <td>
                  {m.home_team.name} vs {m.away_team.name}
                </td>
                <td>{m.status}</td>
                <td className="text-right">
                  {(m.status === "scheduled" || m.status === "live") && (
                    <button
                      onClick={() => close(m.id)}
                      className="px-3 py-1 rounded-lg bg-white/5 hover:bg-white/10 text-xs"
                    >
                      Finish
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
