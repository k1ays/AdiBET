import { create } from "zustand";
import { persist } from "zustand/middleware";

export type Profile = {
  id: string;
  username: string;
  email: string;
  role: string;
  created_at: string;
};

export type AuthData = {
  access_token: string;
  refresh_token: string;
  profile: Profile;
};

type AuthStore = {
  accessToken: string | null;
  refreshToken: string | null;
  profile: Profile | null;
  setAuth: (data: AuthData) => void;
  setProfile: (p: Profile | null) => void;
  logout: () => void;
};

export const useAuthStore = create<AuthStore>()(
  persist(
    (set) => ({
      accessToken: null,
      refreshToken: null,
      profile: null,
      setAuth: (data) =>
        set({
          accessToken: data.access_token,
          refreshToken: data.refresh_token,
          profile: data.profile,
        }),
      setProfile: (p) => set({ profile: p }),
      logout: () => set({ accessToken: null, refreshToken: null, profile: null }),
    }),
    { name: "adibet-auth" },
  ),
);
