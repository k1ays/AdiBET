import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";

type Team = { id: string; name: string; country: string; strength: number };

type Match = {
  id: string;
  sport_id: string;
  sport_name: string;
  home_team: Team;
  away_team: Team;
  start_time: string;
  status: string;
};

type Sport = { id: string; name: string };

export default function MatchesPage() {
  const [sports, setSports] = useState<Sport[]>([]);
  const [matches, setMatches] = useState<Match[]>([]);
  const [status, setStatus] = useState<string>("");
  const [sportId, setSportId] = useState<string>("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get("/matches/sports").then((r) => setSports(r.data));
  }, []);

  useEffect(() => {
    setLoading(true);
    const params: Record<string, string> = { page_size: "30" };
    if (status) params.status = status;
    if (sportId) params.sport_id = sportId;
    api
      .get("/matches", { params })
      .then((r) => setMatches(r.data.items ?? []))
      .finally(() => setLoading(false));
  }, [status, sportId]);

  return (
    <div>
      <div className="mb-6 flex items-end justify-between gap-4 flex-wrap">
        <div>
          <h1 className="text-3xl font-bold">Live & upcoming matches</h1>
          <p className="text-slate-400 text-sm">
            Pick odds and build your bet slip on the right.
          </p>
        </div>
        <div className="flex gap-3">
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            className="bg-slate-950/70 border border-white/10 rounded-lg px-3 py-2 text-sm"
          >
            <option value="">All statuses</option>
            <option value="scheduled">Scheduled</option>
            <option value="live">Live</option>
            <option value="finished">Finished</option>
          </select>
          <select
            value={sportId}
            onChange={(e) => setSportId(e.target.value)}
            className="bg-slate-950/70 border border-white/10 rounded-lg px-3 py-2 text-sm"
          >
            <option value="">All sports</option>
            {sports.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </div>
      </div>

      {loading ? (
        <p className="text-slate-400">Loading...</p>
      ) : matches.length === 0 ? (
        <div className="glass rounded-2xl p-8 text-center text-slate-400">
          No matches to display.
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {matches.map((m) => (
            <Link
              key={m.id}
              to={`/matches/${m.id}`}
              className="glass rounded-2xl p-5 hover:bg-white/10 transition-colors"
            >
              <div className="flex justify-between text-xs text-slate-400">
                <span>{m.sport_name}</span>
                <span
                  className={`px-2 py-0.5 rounded-full text-[10px] uppercase tracking-wider ${statusClass(
                    m.status,
                  )}`}
                >
                  {m.status}
                </span>
              </div>
              <div className="mt-3 flex items-center justify-between">
                <div className="font-semibold">{m.home_team.name}</div>
                <span className="text-slate-500">vs</span>
                <div className="font-semibold text-right">{m.away_team.name}</div>
              </div>
              <p className="text-xs text-slate-500 mt-3">
                {new Date(m.start_time).toLocaleString()}
              </p>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}

function statusClass(s: string) {
  switch (s) {
    case "live":
      return "bg-emerald-500/20 text-emerald-200";
    case "scheduled":
      return "bg-brand-500/20 text-brand-100";
    case "finished":
      return "bg-slate-500/20 text-slate-300";
    default:
      return "bg-slate-500/20 text-slate-300";
  }
}
