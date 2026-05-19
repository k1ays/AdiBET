import { create } from "zustand";

export type SlipItem = {
  matchId: string;
  matchTitle: string;
  oddId: string;
  marketType: string;
  outcome: string;
  oddValue: string;
};

type BetSlipStore = {
  items: SlipItem[];
  stake: string;
  add: (item: SlipItem) => void;
  remove: (oddId: string) => void;
  clear: () => void;
  setStake: (v: string) => void;
};

export const useBetSlip = create<BetSlipStore>((set) => ({
  items: [],
  stake: "10",
  add: (item) =>
    set((state) => {
      const filtered = state.items.filter((i) => i.matchId !== item.matchId);
      return { items: [...filtered, item] };
    }),
  remove: (oddId) => set((state) => ({ items: state.items.filter((i) => i.oddId !== oddId) })),
  clear: () => set({ items: [] }),
  setStake: (v) => set({ stake: v }),
}));
