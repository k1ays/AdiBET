import { useEffect } from "react";
import { api } from "../api/client";
import { useAuthStore } from "../store/auth";

export default function ProfilePage() {
  const profile = useAuthStore((s) => s.profile);
  const setProfile = useAuthStore((s) => s.setProfile);

  useEffect(() => {
    api.get("/profile").then((r) => setProfile(r.data));
  }, [setProfile]);

  if (!profile) return null;
  return (
    <div className="max-w-xl glass rounded-2xl p-8">
      <h1 className="text-2xl font-bold mb-4">Profile</h1>
      <dl className="space-y-3 text-sm">
        <Row k="Username" v={profile.username} />
        <Row k="Email" v={profile.email} />
        <Row k="Role" v={profile.role} />
        <Row k="Member since" v={new Date(profile.created_at).toLocaleDateString()} />
      </dl>
    </div>
  );
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex justify-between border-b border-white/5 pb-2">
      <dt className="text-slate-400">{k}</dt>
      <dd className="font-medium">{v}</dd>
    </div>
  );
}
