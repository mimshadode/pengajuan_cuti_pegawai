"use client";

import { useEffect, useState, type FormEvent } from "react";
import {
  deleteLeave,
  downloadAttachment,
  getEmployees,
  getLeaveApplications,
  updateLeave,
} from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { formatDate, leaveStatusClass, leaveStatusLabel } from "@/lib/format";
import type { Employee, LeaveApplication } from "@/lib/types";

export default function LeaveReportPage() {
  const { profile, token } = useAuth();
  const [items, setItems] = useState<LeaveApplication[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [status, setStatus] = useState("");
  const [leaveType, setLeaveType] = useState("");
  const [employeeID, setEmployeeID] = useState("");
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [editing, setEditing] = useState<LeaveApplication | null>(null);
  const [editStart, setEditStart] = useState("");
  const [editEnd, setEditEnd] = useState("");
  const [editFile, setEditFile] = useState<File | null>(null);
  const [savingEdit, setSavingEdit] = useState(false);
  const [reload, setReload] = useState(0);
  const [loading, setLoading] = useState(true);
  const [busyAttachment, setBusyAttachment] = useState<number | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!token || profile?.role !== 1) return;
    getEmployees(token)
      .then((result) => setEmployees(result.items))
      .catch((cause: unknown) => setError(cause instanceof Error ? cause.message : "Daftar pegawai gagal dimuat."));
  }, [profile?.role, token]);

  useEffect(() => {
    if (!token || !profile) return;
    let active = true;
    const params: Parameters<typeof getLeaveApplications>[1] = {
      page: 1,
      limit: 100,
      status: status ? Number(status) : undefined,
      kode_jenis: leaveType || undefined,
      tanggal_dari: dateFrom || undefined,
      tanggal_sampai: dateTo || undefined,
      pegawai_id: profile.role === 1 && employeeID ? Number(employeeID) : undefined,
    };
    getLeaveApplications(token, params)
      .then((result) => {
        if (active) {
          setItems(result.items);
          setError("");
        }
      })
      .catch((cause: unknown) => {
        if (active) setError(cause instanceof Error ? cause.message : "Laporan gagal dimuat.");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [dateFrom, dateTo, employeeID, leaveType, profile, reload, status, token]);

  if (!profile) return <p className="text-sm text-slate-500">Memuat sesi...</p>;

  async function handlePreview(item: LeaveApplication) {
    if (!token) return;
    setBusyAttachment(item.id);
    setError("");
    const preview = window.open("about:blank", "_blank");
    if (!preview) {
      setBusyAttachment(null);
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
      setBusyAttachment(null);
    }
  }

  function startEdit(item: LeaveApplication) {
    setEditing(item);
    setEditStart(item.tanggal_awal.slice(0, 10));
    setEditEnd(item.tanggal_akhir.slice(0, 10));
    setEditFile(null);
    setError("");
  }

  async function handleUpdate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token || !editing) return;
    if (editFile && (editFile.size > 2 * 1024 * 1024 || !editFile.name.toLowerCase().endsWith(".pdf"))) {
      setError("Lampiran harus berupa PDF dengan ukuran maksimal 2 MB.");
      return;
    }
    const form = new FormData();
    form.set("kode_jenis", editing.kode_jenis);
    form.set("tanggal_awal", editStart);
    form.set("tanggal_akhir", editEnd);
    if (editFile) form.set("lampiran", editFile);

    setSavingEdit(true);
    setError("");
    try {
      await updateLeave(token, editing.id, form);
      setEditing(null);
      setReload((value) => value + 1);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Pengajuan gagal diperbarui.");
    } finally {
      setSavingEdit(false);
    }
  }

  async function handleDelete(item: LeaveApplication) {
    if (!token || !profile || profile.role !== 1) return;
    if (!window.confirm(`Hapus pengajuan ${item.kode_jenis} milik ${item.nama_pegawai ?? "pegawai ini"}?`)) return;
    setError("");
    setLoading(true);
    try {
      await deleteLeave(token, item.id);
      setReload((value) => value + 1);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Pengajuan gagal dihapus.");
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <p className="text-sm font-medium text-emerald-700">Laporan</p>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight text-slate-900">Riwayat pengajuan cuti</h1>
        <p className="mt-2 text-sm text-slate-500">Data ditampilkan sesuai hak akses akun Anda.</p>
      </div>

      <div className="grid gap-3 rounded-2xl border border-slate-200 bg-white p-4 sm:grid-cols-2 lg:grid-cols-5">
        <label className="text-xs font-semibold text-slate-600">
          Status
          <select value={status} onChange={(event) => { setLoading(true); setStatus(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm font-normal text-slate-700">
            <option value="">Semua status</option>
            <option value="1">Menunggu</option>
            <option value="2">Disetujui</option>
            <option value="3">Ditolak</option>
          </select>
        </label>
        <label className="text-xs font-semibold text-slate-600">
          Jenis cuti
          <select value={leaveType} onChange={(event) => { setLoading(true); setLeaveType(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm font-normal text-slate-700">
            <option value="">Semua jenis</option>
            <option value="CT">Cuti Tahunan</option>
            <option value="CS">Cuti Sakit</option>
            <option value="CAP">Alasan Penting</option>
            <option value="CB">Cuti Besar</option>
            <option value="CM">Cuti Melahirkan</option>
          </select>
        </label>
        {profile.role === 1 && (
          <label className="text-xs font-semibold text-slate-600">
            Pegawai
            <select value={employeeID} onChange={(event) => { setLoading(true); setEmployeeID(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm font-normal text-slate-700">
              <option value="">Semua pegawai</option>
              {employees.map((employee) => <option key={employee.id} value={employee.id}>{employee.nama}</option>)}
            </select>
          </label>
        )}
        <label className="text-xs font-semibold text-slate-600">
          Dari tanggal
          <input type="date" value={dateFrom} onChange={(event) => { setLoading(true); setDateFrom(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-2.5 text-sm font-normal text-slate-700" />
        </label>
        <label className="text-xs font-semibold text-slate-600">
          Sampai tanggal
          <input type="date" value={dateTo} onChange={(event) => { setLoading(true); setDateTo(event.target.value); }} className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-2.5 text-sm font-normal text-slate-700" />
        </label>
      </div>

      {error && <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}

      {editing && (
        <form onSubmit={handleUpdate} className="grid gap-4 rounded-2xl border border-slate-200 bg-white p-5 sm:grid-cols-2">
          <div className="sm:col-span-2">
            <h2 className="font-semibold text-slate-900">Ubah pengajuan {editing.kode_jenis}</h2>
            <p className="mt-1 text-xs text-slate-500">Lampiran CS yang sudah ada tetap tersimpan jika tidak diganti.</p>
          </div>
          <label className="text-sm font-medium text-slate-700">
            Tanggal mulai
            <input required type="date" value={editStart} onChange={(event) => setEditStart(event.target.value)} className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 text-sm font-normal" />
          </label>
          <label className="text-sm font-medium text-slate-700">
            Tanggal selesai
            <input required type="date" min={editStart || undefined} value={editEnd} onChange={(event) => setEditEnd(event.target.value)} className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 text-sm font-normal" />
          </label>
          {editing.kode_jenis === "CS" && (
            <label className="text-sm font-medium text-slate-700 sm:col-span-2">
              Ganti lampiran PDF (opsional)
              <input type="file" accept=".pdf,application/pdf" onChange={(event) => setEditFile(event.target.files?.[0] ?? null)} className="mt-2 block w-full rounded-lg border border-slate-200 px-3 py-2 text-sm font-normal" />
              <span className="mt-1 block text-xs font-normal text-slate-400">Maksimal 2 MB. Lampiran lama tetap digunakan jika file baru tidak dipilih.</span>
            </label>
          )}
          <div className="flex gap-2 sm:col-span-2 sm:justify-end">
            <button type="button" onClick={() => setEditing(null)} className="h-10 rounded-lg border border-slate-200 px-4 text-sm font-semibold text-slate-600">Batal</button>
            <button type="submit" disabled={savingEdit} className="h-10 rounded-lg bg-emerald-700 px-4 text-sm font-semibold text-white disabled:opacity-50">{savingEdit ? "Menyimpan..." : "Simpan perubahan"}</button>
          </div>
        </form>
      )}

      <section className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm shadow-slate-900/[0.02]">
        <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4">
          <h2 className="font-semibold text-slate-900">Daftar pengajuan</h2>
          <span className="text-xs text-slate-500">{items.length} data</span>
        </div>
        {loading ? (
          <p className="px-6 py-12 text-center text-sm text-slate-500">Memuat laporan...</p>
        ) : items.length === 0 ? (
          <p className="px-6 py-12 text-center text-sm text-slate-500">Tidak ada pengajuan untuk filter ini.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[850px] text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  {profile.role === 1 && <th className="px-5 py-3">Pegawai</th>}
                  <th className="px-5 py-3">OPD</th>
                  <th className="px-5 py-3">Jenis</th>
                  <th className="px-5 py-3">Tanggal</th>
                  <th className="px-5 py-3">Hari</th>
                  <th className="px-5 py-3">Status</th>
                  <th className="px-5 py-3">Lampiran</th>
                  <th className="px-5 py-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {items.map((item) => (
                  <tr key={item.id} className="text-slate-600">
                    {profile.role === 1 && (
                      <td className="px-5 py-4">
                        <p className="font-semibold text-slate-800">{item.nama_pegawai ?? "Pegawai"}</p>
                        <p className="mt-0.5 text-xs text-slate-400">{item.nip}</p>
                      </td>
                    )}
                    <td className="px-5 py-4">{item.nama_opd ?? "—"}</td>
                    <td className="px-5 py-4">
                      <p className="font-semibold text-slate-800">{item.kode_jenis}</p>
                      <p className="mt-0.5 text-xs text-slate-400">{item.nama_jenis}</p>
                    </td>
                    <td className="px-5 py-4">{formatDate(item.tanggal_awal)} – {formatDate(item.tanggal_akhir)}</td>
                    <td className="px-5 py-4">{item.jumlah_hari}</td>
                    <td className="px-5 py-4"><span className={`rounded-full px-2.5 py-1 text-xs font-semibold ring-1 ring-inset ${leaveStatusClass(item.status)}`}>{leaveStatusLabel(item.status)}</span></td>
                    <td className="px-5 py-4">
                      {item.lampiran_nama ? (
                        <button type="button" disabled={busyAttachment === item.id} onClick={() => void handlePreview(item)} className="text-xs font-semibold text-emerald-700 hover:text-emerald-900 disabled:opacity-50">
                          {busyAttachment === item.id ? "Membuka..." : "Lihat PDF"}
                        </button>
                      ) : <span className="text-xs text-slate-400">—</span>}
                    </td>
                    <td className="px-5 py-4">
                      <div className="flex justify-end gap-3">
                        {item.status === 1 && <button type="button" onClick={() => startEdit(item)} className="text-xs font-semibold text-emerald-700 hover:text-emerald-900">Ubah</button>}
                        {profile.role === 1 && item.status !== 2 && <button type="button" onClick={() => void handleDelete(item)} className="text-xs font-semibold text-rose-600 hover:text-rose-800">Hapus</button>}
                      </div>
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
