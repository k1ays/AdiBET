import { FormEvent, useEffect, useState } from "react";
import { api } from "../api/client";

type Wallet = { balance: string; currency: string };

type Transaction = {
  id: string;
  type: string;
  amount: string;
  status: string;
  description: string;
  created_at: string;
};

export default function WalletPage() {
  const [wallet, setWallet] = useState<Wallet | null>(null);
  const [txs, setTxs] = useState<Transaction[]>([]);
  const [amount, setAmount] = useState("100");
  const [busy, setBusy] = useState(false);

  async function load() {
    const [w, t] = await Promise.all([api.get("/wallet"), api.get("/transactions")]);
    setWallet(w.data);
    setTxs(t.data.items ?? []);
  }

  useEffect(() => {
    load();
  }, []);

  async function action(kind: "deposit" | "withdraw") {
    const e = (ev: FormEvent) => ev.preventDefault();
    e;
    setBusy(true);
    try {
      await api.post(`/wallet/${kind}`, { amount, description: `manual ${kind}` });
      await load();
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="glass rounded-2xl p-6 flex items-end justify-between">
        <div>
          <p className="text-xs uppercase tracking-wide text-slate-400">Balance</p>
          <h1 className="text-4xl font-bold">
            {wallet ? `${wallet.balance} ${wallet.currency}` : "..."}
          </h1>
        </div>
        <div className="flex flex-col gap-2 w-44">
          <input
            type="number"
            min="1"
            step="0.01"
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            className="bg-slate-950/60 border border-white/10 rounded-lg px-3 py-2"
          />
          <div className="flex gap-2">
            <button
              disabled={busy}
              onClick={() => action("deposit")}
              className="flex-1 py-1.5 rounded-lg bg-brand-500 hover:bg-brand-400 disabled:opacity-40 font-semibold text-sm"
            >
              Deposit
            </button>
            <button
              disabled={busy}
              onClick={() => action("withdraw")}
              className="flex-1 py-1.5 rounded-lg bg-white/10 hover:bg-white/20 disabled:opacity-40 font-semibold text-sm"
            >
              Withdraw
            </button>
          </div>
        </div>
      </div>

      <div className="glass rounded-2xl p-6">
        <h2 className="font-semibold mb-4">Transactions</h2>
        {txs.length === 0 ? (
          <p className="text-slate-400 text-sm">No transactions yet.</p>
        ) : (
          <ul className="divide-y divide-white/5">
            {txs.map((t) => (
              <li key={t.id} className="py-3 flex justify-between items-center text-sm">
                <div>
                  <p className="font-medium capitalize">{t.type.replace(/_/g, " ")}</p>
                  <p className="text-xs text-slate-400">
                    {t.description || "—"} · {new Date(t.created_at).toLocaleString()}
                  </p>
                </div>
                <div
                  className={`font-semibold ${
                    isPositive(t.type) ? "text-emerald-300" : "text-rose-300"
                  }`}
                >
                  {isPositive(t.type) ? "+" : "-"}
                  {t.amount}
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}

function isPositive(type: string) {
  return type === "deposit" || type === "bet_payout" || type === "refund";
}
