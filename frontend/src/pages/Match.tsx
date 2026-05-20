import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { api } from "../api/client";
import { useBetSlip } from "../store/betslip";

type Odd = {
  id: string;
  match_id: string;
  market_type: string;
  outcome: string;
  odd_value: string;
  active: boolean;
};

type Match = {
  id: string;
  sport_name: string;
  home_team: { id: string; name: string };
  away_team: { id: string; name: string };
  start_time: string;
  status: string;
};

type Football = {
  total_corners: number;
  total_shots: number;
  yellow_cards: number;
  red_cards: number;
  possession_home: number;
  possession_away: number;
};

type Details = {
  match: Match;
  result?: { home_score: number; away_score: number; football?: Football };
  odds: Odd[];
};

export default function MatchPage() {
  const { id } = useParams<{ id: string }>();
  const [data, setData] = useState<Details | null>(null);
  const slip = useBetSlip();

  useEffect(() => {
    if (!id) return;
    let stop = false;
    const load = () =>
      api.get(`/matches/${id}`).then((r) => {
        if (!stop) setData(r.data);
      });
    load();
    const t = setInterval(load, 5000);
    return () => {
      stop = true;
      clearInterval(t);
    };
  }, [id]);

  if (!data) return <p className="text-slate-400">Loading...</p>;

  const groups = groupOdds(data.odds);
  const matchTitle = `${data.match.home_team.name} vs ${data.match.away_team.name}`;

  return (
    <div className="space-y-6">
      <div className="glass rounded-2xl p-6">
        <p className="text-xs text-slate-400 uppercase tracking-wide">{data.match.sport_name}</p>
        <h1 className="text-2xl font-bold mt-1">{matchTitle}</h1>
        <p className="text-sm text-slate-400 mt-1">
          Status: <span className="font-medium text-slate-200">{data.match.status}</span> ·{" "}
          {new Date(data.match.start_time).toLocaleString()}
        </p>
        {data.result && (
          <div className="mt-4 flex items-center gap-4 text-3xl font-bold">
            <span>{data.result.home_score}</span>
            <span className="text-slate-500">:</span>
            <span>{data.result.away_score}</span>
          </div>
        )}
        {data.result?.football && (
          <div className="mt-4 grid grid-cols-3 gap-2 text-sm">
            <Stat label="Corners" value={data.result.football.total_corners} />
            <Stat label="Shots" value={data.result.football.total_shots} />
            <Stat label="Yellow" value={data.result.football.yellow_cards} />
            <Stat label="Red" value={data.result.football.red_cards} />
            <Stat
              label="Possession home"
              value={`${data.result.football.possession_home}%`}
            />
            <Stat
              label="Possession away"
              value={`${data.result.football.possession_away}%`}
            />
          </div>
        )}
      </div>

      <div className="space-y-4">
        {Object.entries(groups).map(([market, odds]) => (
          <div key={market} className="glass rounded-2xl p-5">
            <h2 className="font-semibold mb-3 capitalize">{prettyMarket(market)}</h2>
            <div className="grid grid-cols-2 md:grid-cols-3 gap-3">
              {odds.map((o) => (
                <button
                  key={o.id}
                  disabled={!o.active}
                  onClick={() =>
                    slip.add({
                      matchId: data.match.id,
                      matchTitle,
                      oddId: o.id,
                      marketType: o.market_type,
                      outcome: o.outcome,
                      oddValue: o.odd_value,
                    })
                  }
                  className="rounded-xl bg-slate-900/60 border border-white/5 hover:border-brand-400/60 hover:bg-brand-500/10 transition-colors px-4 py-3 text-left disabled:opacity-40 disabled:cursor-not-allowed"
                >
                  <div className="text-xs text-slate-400 capitalize">{o.outcome}</div>
                  <div className="text-xl font-semibold text-brand-200">{o.odd_value}</div>
                </button>
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="bg-slate-900/60 rounded-lg p-3 text-center">
      <div className="text-xs text-slate-400">{label}</div>
      <div className="text-lg font-semibold">{value}</div>
    </div>
  );
}

function groupOdds(odds: Odd[]): Record<string, Odd[]> {
  return odds.reduce<Record<string, Odd[]>>((acc, o) => {
    (acc[o.market_type] = acc[o.market_type] ?? []).push(o);
    return acc;
  }, {});
}

function prettyMarket(market: string): string {
  return market.replace(/_/g, " ");
}
