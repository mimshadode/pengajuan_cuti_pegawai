"use client";

import { useEffect, useState } from "react";
import { downloadAttachment, getEmployees, getLeaveApplications, verifyLeave } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { formatDate, leaveStatusClass, leaveStatusLabel } from "@/lib/format";
import type { Employee, LeaveApplication } from "@/lib/types";

export default function VerificationPage() {
  const { profile, token } = useAuth();
  const [items, setItems] = useState<LeaveApplication[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [employeeID, setEmployeeID] = useState("");
  const [leaveType, setLeaveType] = useState("");
  const [statusFilter, setStatusFilter] = useState("1");
  const [reload, setReload] = useState(0);
  const [loading, setLoading] = useState(true);
  const [busyID, setBusyID] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [employeeError, setEmployeeError] = useState("");

  useEffect(() => {
    if (!token || profile?.role !== 1) return;
    let active = true;
    getEmployees(token)
      .then((result) => {
        if (active) setEmployees(result.items);
      })
      .catch((cause: unknown) => {
        if (active) setEmployeeError(cause instanceof Error ? cause.message : "Daftar pegawai gagal dimuat.");
      });
    return () => {
      active = false;
    };
  }, [profile?.role, token]);

  useEffect(() => {
    if (!token || profile?.role !== 1) return;
    let active = true;
    getLeaveApplications(token, {
      page: 1,
      limit: 100,
      status: statusFilter ? Number(statusFilter) : undefined,
      kode_jenis: leaveType || undefined,
      pegawai_id: employeeID ? Number(employeeID) : undefined,
    })
      .then((result) => {
        if (active) {
          setItems(result.items);
          setError("");
        }
      })
      .catch((cause: unknown) => {
        if (active) setError(cause instanceof Error ? cause.message : "Pengajuan gagal dimuat.");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [employeeID, leaveType, profile?.role, reload, statusFilter, token]);

  if (!profile) return <p className="text-sm text-slate-500">Memuat sesi...</p>;
  if (profile.role !== 1) {
    return <p className="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700">Halaman ini hanya untuk Admin Kepegawaian.</p>;
  }

  async function handleVerify(item: LeaveApplication, status: 2 | 3) {
    if (!token) return;
    const action = status === 2 ? "menyetujui" : "menolak";
    if (!window.confirm(`Apakah Anda yakin ingin ${action} pengajuan ${item.kode_jenis} dari ${item.nama_pegawai ?? item.nip ?? "pegawai ini"}?`)) return;
    setBusyID(item.id);
    setError("");
    try {
      await verifyLeave(token, item.id, status);
      setItems((current) =>
        statusFilter === "1"
          ? current.filter((entry) => entry.id !== item.id)
          : current.map((entry) => entry.id === item.id ? { ...entry, status } : entry),
      );
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Verifikasi gagal disimpan.");
    } finally {
      setBusyID(null);
    }
  }

  async function handleAttachment(item: LeaveApplication) {
    if (!token) return;
    setBusyID(item.id);
    setError("");
    const preview = window.open("about:blank", "_blank");
    if (!preview) {
      setBusyID(null);
      setError("Izinkan popup untuk membuka lampiran.");
      return;
    }
    preview.opener = null;
    try {
      const blob = await downloadAttachment(token, item.id);
      const url = URL.createObjectURL(blob);
      preview.location.href = url;
      window.setTimeout(() => URL.revokeObjectURL(url), 60_000);
    } catch (cause) {
      preview.close();
      setError(cause instanceof Error ? cause.message : "Lampiran gagal dibuka.");
    } finally {
      setBusyID(null);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm font-medium text-emerald-700">Administrasi</p>
          <h1 className="mt-1 text-2xl font-semibold tracking-tight text-slate-900">Verifikasi pengajuan</h1>
          <p className="mt-2 text-sm text-slate-500">Tinjau tanggal, kuota, dan lampiran sebelum mengambil keputusan.</p>
        </div>
        <button type="button" onClick={() => { setLoading(true); setReload((value) => value + 1); }} className="h-10 rounded-xl border border-slate-200 bg-white px-4 text-sm font-semibold text-slate-600 hover:bg-slate-50">Muat ulang</button>
      </div>

      {error && <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}
      {employeeError && <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{employeeError}</div>}
      <div className="grid gap-3 rounded-2xl border border-slate-200 bg-white p-4 sm:grid-cols-3">
        <label className="text-xs font-semibold text-slate-600">
          Pegawai
          <select value={employeeID} onChange={(event) => { setLoading(true); setEmployeeID(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm font-normal text-slate-700">
            <option value="">Semua pegawai</option>
            {employees.map((employee) => <option key={employee.id} value={employee.id}>{employee.nama} — {employee.nip}</option>)}
          </select>
        </label>
        <label className="text-xs font-semibold text-slate-600">
          Jenis cuti
          <select value={leaveType} onChange={(event) => { setLoading(true); setLeaveType(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm font-normal text-slate-700">
            <option value="">Semua jenis</option>
            <option value="CT">Cuti Tahunan</option>
            <option value="CS">Cuti Sakit</option>
            <option value="CAP">Cuti Alasan Penting</option>
            <option value="CB">Cuti Besar</option>
            <option value="CM">Cuti Melahirkan</option>
          </select>
        </label>
        <label className="text-xs font-semibold text-slate-600">
          Status
          <select value={statusFilter} onChange={(event) => { setLoading(true); setStatusFilter(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm font-normal text-slate-700">
            <option value="">Semua status</option>
            <option value="1">Menunggu</option>
            <option value="2">Disetujui</option>
            <option value="3">Ditolak</option>
          </select>
        </label>
      </div>
      <section className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm shadow-slate-900/[0.02]">
        <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4">
          <div>
            <h2 className="font-semibold text-slate-900">Pengajuan cuti</h2>
            <p className="mt-1 text-xs text-slate-500">Pengajuan pada {profile.opd.nama}</p>
          </div>
          <span className="rounded-full bg-amber-50 px-2.5 py-1 text-xs font-semibold text-amber-700">{items.length} data</span>
        </div>
        {loading ? (
          <p className="px-6 py-12 text-center text-sm text-slate-500">Memuat pengajuan...</p>
        ) : items.length === 0 ? (
          <div className="px-6 py-12 text-center">
            <p className="font-medium text-slate-700">Tidak ada pengajuan ditemukan</p>
            <p className="mt-1 text-sm text-slate-500">Tidak ada pengajuan untuk filter ini.</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[980px] text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3">Pegawai</th>
                  <th className="px-5 py-3">Jenis</th>
                  <th className="px-5 py-3">Tanggal</th>
                  <th className="px-5 py-3">Hari</th>
                  <th className="px-5 py-3">Lampiran</th>
                  <th className="px-5 py-3">Keputusan</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {items.map((item) => (
                  <tr key={item.id} className="align-top text-slate-600">
                    <td className="px-5 py-4">
                      <p className="font-semibold text-slate-800">{item.nama_pegawai ?? "Pegawai"}</p>
                      <p className="mt-0.5 text-xs text-slate-400">{item.nip}</p>
                    </td>
                    <td className="px-5 py-4">
                      <p className="font-semibold text-slate-800">{item.kode_jenis}</p>
                      <p className="mt-0.5 text-xs text-slate-400">{item.nama_jenis}</p>
                    </td>
                    <td className="px-5 py-4">{formatDate(item.tanggal_awal)} – {formatDate(item.tanggal_akhir)}</td>
                    <td className="px-5 py-4">{item.jumlah_hari}</td>
                    <td className="px-5 py-4">
                      {item.lampiran_nama ? (
                        <button type="button" disabled={busyID === item.id} onClick={() => void handleAttachment(item)} className="font-semibold text-emerald-700 hover:text-emerald-900 disabled:opacity-50">
                          {busyID === item.id ? "Membuka..." : "Lihat PDF"}
                        </button>
                      ) : <span className="text-xs text-slate-400">Tidak ada</span>}
                    </td>
                    <td className="px-5 py-4">
                      <div className="flex gap-2">
                        {item.status === 1 && (
                          <>
                            <button type="button" disabled={busyID === item.id} onClick={() => void handleVerify(item, 2)} className="rounded-lg bg-emerald-700 px-3 py-2 text-xs font-semibold text-white hover:bg-emerald-800 disabled:opacity-50">Setujui</button>
                            <button type="button" disabled={busyID === item.id} onClick={() => void handleVerify(item, 3)} className="rounded-lg border border-rose-200 px-3 py-2 text-xs font-semibold text-rose-700 hover:bg-rose-50 disabled:opacity-50">Tolak</button>
                          </>
                        )}
                      </div>
                      <span className={`mt-2 inline-flex rounded-full px-2 py-0.5 text-[10px] font-semibold ring-1 ring-inset ${leaveStatusClass(item.status)}`}>{leaveStatusLabel(item.status)}</span>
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
