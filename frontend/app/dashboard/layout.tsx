"use client";

import Link from "next/link";
import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";

const employeeLinks = [
  { href: "/dashboard", label: "Ringkasan", mark: "⌂" },
  { href: "/dashboard/pengajuan", label: "Ajukan cuti", mark: "+" },
  { href: "/dashboard/laporan", label: "Riwayat cuti", mark: "▤" },
];

const adminLinks = [
  { href: "/dashboard", label: "Ringkasan", mark: "⌂" },
  { href: "/dashboard/pengajuan", label: "Buat pengajuan", mark: "+" },
  { href: "/dashboard/verifikasi", label: "Verifikasi", mark: "✓" },
  { href: "/dashboard/laporan", label: "Laporan cuti", mark: "▤" },
  { href: "/dashboard/pegawai", label: "Master pegawai", mark: "♙" },
];

export default function DashboardLayout({
  children,
}: LayoutProps<"/dashboard">) {
  const { profile, loading, error, signOut } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && !profile && !error) router.replace("/");
  }, [loading, profile, error, router]);

  const links = profile?.role === 1 ? adminLinks : employeeLinks;
  const roleLabel = profile?.role === 1 ? "Admin Kepegawaian" : "Pegawai";

  return (
    <>
      <div className={profile ? "min-h-screen bg-[#f5f7fb] md:flex" : "hidden"}>
        {profile && (
          <aside className="flex w-full flex-col bg-[#102c48] text-white md:fixed md:inset-y-0 md:w-64 print:hidden">
            <div className="flex items-center gap-3 border-b border-white/10 px-5 py-5">
              <div className="grid h-10 w-10 place-items-center rounded-xl bg-emerald-400 font-black text-[#102c48]">BK</div>
              <div>
                <p className="text-sm font-bold tracking-wide">CutiKita</p>
                <p className="text-xs text-white/55">BKPSDM Yogyakarta</p>
              </div>
            </div>
            <nav aria-label="Navigasi utama" className="flex gap-1 overflow-x-auto px-3 py-3 md:flex-1 md:flex-col md:overflow-visible md:px-3 md:py-6">
              <p className="hidden px-3 pb-3 text-[10px] font-bold uppercase tracking-[0.18em] text-white/40 md:block">Menu utama</p>
              {links.map((link) => (
                <Link
                  key={link.href}
                  href={link.href}
                  className="flex shrink-0 items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-white/70 transition hover:bg-white/10 hover:text-white md:w-full"
                >
                  <span className="grid h-6 w-6 place-items-center rounded-lg bg-white/10 text-xs">{link.mark}</span>
                  {link.label}
                </Link>
              ))}
            </nav>
            <div className="hidden border-t border-white/10 p-4 md:block">
              <div className="rounded-xl bg-white/[0.06] p-3">
                <p className="truncate text-sm font-semibold">{profile.opd.nama}</p>
                <p className="mt-1 text-xs text-white/50">Kode OPD {profile.opd.kode}</p>
              </div>
            </div>
          </aside>
        )}

        <div className="min-w-0 flex-1 md:ml-64 print:ml-0">
          {profile && (
            <header className="flex items-center justify-between border-b border-slate-200 bg-white px-5 py-4 sm:px-8 print:hidden">
              <div>
                <p className="text-sm font-semibold text-slate-800">{roleLabel}</p>
                <p className="mt-0.5 text-xs text-slate-500">{profile.opd.nama}</p>
              </div>
              <div className="flex items-center gap-3">
                <div className="hidden text-right sm:block">
                  <p className="text-sm font-semibold text-slate-800">{profile.nama}</p>
                  <p className="text-xs text-slate-500">{profile.nip}</p>
                </div>
                <button
                  type="button"
                  onClick={() => {
                    signOut();
                    router.replace("/");
                  }}
                  className="rounded-lg border border-slate-200 px-3 py-2 text-xs font-semibold text-slate-600 transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-700"
                >
                  Keluar
                </button>
              </div>
            </header>
          )}
          <main className="mx-auto w-full max-w-7xl px-5 py-7 sm:px-8 sm:py-9">{children}</main>
        </div>
      </div>
      {!profile && (
        <div className="grid min-h-screen place-items-center px-6 text-center">
          <div>
            <p className="font-semibold text-slate-800">
              {loading ? "Memeriksa sesi..." : error ?? "Sesi login tidak ditemukan."}
            </p>
            <Link href="/" className="mt-4 inline-block text-sm font-semibold text-emerald-700">
              Kembali ke halaman login
            </Link>
          </div>
        </div>
      )}
    </>
  );
}
