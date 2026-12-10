"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";

export default function LoginPage() {
  const { signIn, profile, loading, error: sessionError } = useAuth();
  const router = useRouter();
  const [nip, setNip] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (profile) router.replace("/dashboard");
  }, [profile, router]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      await signIn(nip.trim(), password);
      router.replace("/dashboard");
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Login gagal. Silakan coba lagi.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="grid min-h-screen bg-white lg:grid-cols-[1.05fr_0.95fr]">
      <section className="relative hidden overflow-hidden bg-[#102c48] px-12 py-10 text-white lg:flex lg:flex-col lg:justify-between xl:px-20">
        <div className="absolute -right-32 -top-32 h-96 w-96 rounded-full border border-white/10" />
        <div className="absolute -bottom-48 -left-20 h-[32rem] w-[32rem] rounded-full border border-white/10" />
        <div className="relative flex items-center gap-3">
          <div className="grid h-11 w-11 place-items-center rounded-xl bg-emerald-400 text-lg font-black text-[#102c48]">BK</div>
          <div>
            <p className="text-sm font-bold tracking-wide">BKPSDM</p>
            <p className="text-xs text-white/60">Kota Yogyakarta</p>
          </div>
        </div>
        <div className="relative max-w-xl pb-16">
          <p className="mb-5 text-sm font-bold uppercase tracking-[0.24em] text-emerald-300">Layanan Kepegawaian</p>
          <h1 className="text-5xl font-semibold leading-[1.12] tracking-tight xl:text-6xl">
            Urusan cuti,
            <br />
            lebih mudah.
          </h1>
          <p className="mt-6 max-w-lg text-lg leading-8 text-blue-100/75">
            Ajukan, pantau, dan kelola cuti pegawai dengan alur yang jelas dan transparan.
          </p>
          <div className="mt-10 flex items-center gap-3 text-sm text-blue-100/70">
            <span className="h-px w-10 bg-emerald-300" />
            Sistem Pengajuan Cuti Pegawai
          </div>
        </div>
        <p className="relative text-xs text-white/45">Badan Kepegawaian dan Pengembangan Sumber Daya Manusia</p>
      </section>

      <section className="flex min-h-screen items-center justify-center px-6 py-12 sm:px-10">
        <div className="w-full max-w-md">
          <div className="mb-10 flex items-center gap-3 lg:hidden">
            <div className="grid h-11 w-11 place-items-center rounded-xl bg-[#102c48] text-lg font-black text-white">BK</div>
            <div>
              <p className="text-sm font-bold text-slate-900">BKPSDM</p>
              <p className="text-xs text-slate-500">Kota Yogyakarta</p>
            </div>
          </div>

          <div className="mb-8">
            <p className="text-sm font-semibold text-emerald-700">Selamat datang</p>
            <h2 className="mt-2 text-3xl font-semibold tracking-tight text-slate-900">Masuk ke akun Anda</h2>
            <p className="mt-3 text-sm leading-6 text-slate-500">
              Gunakan NIP dan kata sandi untuk melanjutkan ke layanan pengajuan cuti.
            </p>
          </div>

          {(error || sessionError) && (
            <div role="alert" className="mb-5 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
              {error || sessionError}
            </div>
          )}

          <form onSubmit={handleSubmit} className="space-y-5">
            <label className="block">
              <span className="mb-2 block text-sm font-medium text-slate-700">NIP</span>
              <input
                autoComplete="username"
                inputMode="numeric"
                maxLength={18}
                minLength={18}
                pattern="[0-9]{18}"
                required
                value={nip}
                onChange={(event) => setNip(event.target.value.replace(/\D/g, ""))}
                placeholder="Masukkan 18 digit NIP"
                className="h-12 w-full rounded-xl border border-slate-200 bg-white px-4 text-sm outline-none transition placeholder:text-slate-400 focus:border-emerald-600 focus:ring-4 focus:ring-emerald-600/10"
              />
            </label>
            <label className="block">
              <span className="mb-2 block text-sm font-medium text-slate-700">Kata sandi</span>
              <input
                autoComplete="current-password"
                required
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder="Masukkan kata sandi"
                className="h-12 w-full rounded-xl border border-slate-200 bg-white px-4 text-sm outline-none transition placeholder:text-slate-400 focus:border-emerald-600 focus:ring-4 focus:ring-emerald-600/10"
              />
            </label>
            <button
              type="submit"
              disabled={submitting || loading}
              className="flex h-12 w-full items-center justify-center rounded-xl bg-[#102c48] px-4 text-sm font-semibold text-white transition hover:bg-[#17436a] disabled:cursor-not-allowed disabled:opacity-60"
            >
              {submitting ? "Memeriksa akun..." : "Masuk"}
            </button>
          </form>

          <p className="mt-8 text-center text-xs leading-5 text-slate-400">
            Akses hanya untuk pegawai dan Admin Kepegawaian OPD yang terdaftar.
          </p>
        </div>
      </section>
    </main>
  );
}
