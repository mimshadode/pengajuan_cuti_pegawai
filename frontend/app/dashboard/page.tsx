"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { getLeaveApplications } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { formatDate, leaveStatusClass, leaveStatusLabel } from "@/lib/format";
import type { LeaveApplication } from "@/lib/types";

export default function DashboardPage() {
  const { profile, token } = useAuth();
  const [items, setItems] = useState<LeaveApplication[]>([]);
  const [total, setTotal] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!token) return;
    let active = true;
    getLeaveApplications(token, { page: 1, limit: 5 })
      .then((result) => {
        if (!active) return;
        setItems(result.items);
        setTotal(result.pagination.total);
      })
      .catch((cause: unknown) => {
        if (active) setError(cause instanceof Error ? cause.message : "Data gagal dimuat.");
      });
    return () => {
      active = false;
    };
  }, [token]);

  if (!profile) return <p className="text-sm text-slate-500">Memuat sesi...</p>;

  const cards =
    profile.role === 1
      ? [
          { label: "Total pengajuan", value: String(total), hint: "Dalam OPD Anda" },
          { label: "Menunggu verifikasi", value: String(items.filter((item) => item.status === 1).length), hint: "Dari 5 data terbaru" },
          { label: "Jumlah pegawai", value: "Kelola", hint: "Buka master pegawai", href: "/dashboard/pegawai" },
        ]
      : [
          { label: "Sisa cuti tahunan", value: String(profile.sisa_kuota.CT ?? 0), hint: "Hari tersedia" },
          { label: "Cuti tahun berjalan", value: String(total), hint: "Total pengajuan Anda" },
          { label: "Status CT", value: profile.ct_nonaktif ? "Nonaktif" : "Aktif", hint: "Berlaku untuk tahun ini" },
        ];

  return (
    <div className="space-y-8">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm font-medium text-emerald-700">Ringkasan</p>
          <h1 className="mt-1 text-2xl font-semibold tracking-tight text-slate-900">
            Selamat datang, {profile.nama.split(" ")[0]}
          </h1>
          <p className="mt-2 text-sm text-slate-500">Pantau informasi cuti dan pengajuan terbaru Anda.</p>
        </div>
        <Link
          href="/dashboard/pengajuan"
          className="inline-flex h-10 items-center justify-center rounded-xl bg-emerald-700 px-4 text-sm font-semibold text-white transition hover:bg-emerald-800"
        >
          + Buat pengajuan
        </Link>
      </div>

      <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {cards.map((card) => (
          <div key={card.label} className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm shadow-slate-900/[0.02]">
            <p className="text-sm font-medium text-slate-500">{card.label}</p>
            {card.href ? (
              <Link href={card.href} className="mt-4 block text-2xl font-semibold text-emerald-700 hover:text-emerald-800">{card.value}</Link>
            ) : (
              <p className="mt-4 text-2xl font-semibold text-slate-900">{card.value}</p>
            )}
            <p className="mt-1 text-xs text-slate-400">{card.hint}</p>
          </div>
        ))}
      </section>

      <section className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm shadow-slate-900/[0.02]">
        <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4 sm:px-6">
          <div>
            <h2 className="font-semibold text-slate-900">Pengajuan terbaru</h2>
            <p className="mt-1 text-xs text-slate-500">Riwayat cuti yang dapat Anda akses</p>
          </div>
          <Link href="/dashboard/laporan" className="text-sm font-semibold text-emerald-700 hover:text-emerald-800">Lihat semua</Link>
        </div>
        {error ? (
          <p role="alert" className="px-6 py-8 text-sm text-rose-700">{error}</p>
        ) : items.length === 0 ? (
          <div className="px-6 py-12 text-center">
            <p className="font-medium text-slate-700">Belum ada pengajuan cuti</p>
            <p className="mt-1 text-sm text-slate-500">Pengajuan baru akan muncul di sini.</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[640px] text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-6 py-3">Jenis</th>
                  {profile.role === 1 && <th className="px-6 py-3">Pegawai</th>}
                  <th className="px-6 py-3">Tanggal</th>
                  <th className="px-6 py-3">Hari</th>
                  <th className="px-6 py-3">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {items.map((item) => (
                  <tr key={item.id} className="text-slate-700">
                    <td className="px-6 py-4 font-semibold text-slate-900">{item.kode_jenis}</td>
                    {profile.role === 1 && <td className="px-6 py-4">{item.nama_pegawai ?? item.nip ?? "—"}</td>}
                    <td className="px-6 py-4">{formatDate(item.tanggal_awal)} – {formatDate(item.tanggal_akhir)}</td>
                    <td className="px-6 py-4">{item.jumlah_hari}</td>
                    <td className="px-6 py-4">
                      <span className={`rounded-full px-2.5 py-1 text-xs font-semibold ring-1 ring-inset ${leaveStatusClass(item.status)}`}>
                        {leaveStatusLabel(item.status)}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
