"use client";

import Link from "next/link";
import { startTransition, useEffect, useMemo, useState, type FormEvent } from "react";
import { getEmployees, getLeaveTypes, submitLeave } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { countLeaveDays } from "@/lib/format";
import type { Employee, LeaveType } from "@/lib/types";

export default function NewLeavePage() {
  const { profile, token } = useAuth();
  const [leaveTypes, setLeaveTypes] = useState<LeaveType[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [leaveTypeCode, setLeaveTypeCode] = useState("");
  const [employeeID, setEmployeeID] = useState("");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [currentJakartaYear, setCurrentJakartaYear] = useState<number | null>(null);

  useEffect(() => {
    startTransition(() => {
      setCurrentJakartaYear(
        Number(
          new Intl.DateTimeFormat("en", {
            timeZone: "Asia/Jakarta",
            year: "numeric",
          }).format(new Date()),
        ),
      );
    });
  }, []);

  useEffect(() => {
    if (!token || !profile) return;
    let active = true;
    const employeesPromise =
      profile.role === 1
        ? getEmployees(token).then((result) => result.items)
        : Promise.resolve(null);
    Promise.all([getLeaveTypes(token), employeesPromise])
      .then(([types, staff]) => {
        if (!active) return;
        setLeaveTypes(types);
        if (staff) setEmployees(staff);
      })
      .catch((cause: unknown) => {
        if (active) setError(cause instanceof Error ? cause.message : "Data form gagal dimuat.");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [profile, token]);

  const selectedType = leaveTypes.find((type) => type.kode === leaveTypeCode);
  const dayCount = useMemo(
    () => selectedType ? countLeaveDays(startDate, endDate, selectedType.hitung_hari) : 0,
    [endDate, selectedType, startDate],
  );
  const isAdmin = profile?.role === 1;
  const requestedYear = startDate ? Number(startDate.slice(0, 4)) : currentJakartaYear;
  const isCurrentYear = currentJakartaYear !== null && requestedYear === currentJakartaYear;

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token || !selectedType) return;
    setError("");
    setSuccess("");

    if (isAdmin && !employeeID) {
      setError("Pilih pegawai yang akan mengajukan cuti.");
      return;
    }
    if (selectedType.wajib_lampiran && !file) {
      setError("Lampiran PDF wajib diunggah untuk Cuti Sakit.");
      return;
    }
    if (file && (file.size > 2 * 1024 * 1024 || !file.name.toLowerCase().endsWith(".pdf"))) {
      setError("Lampiran harus berupa PDF dengan ukuran maksimal 2 MB.");
      return;
    }
    if (!dayCount) {
      setError("Rentang tanggal tidak menghasilkan hari cuti yang dapat dihitung.");
      return;
    }

    const form = new FormData();
    form.set("kode_jenis", leaveTypeCode);
    form.set("tanggal_awal", startDate);
    form.set("tanggal_akhir", endDate);
    if (isAdmin) form.set("pegawai_id", employeeID);
    if (file && selectedType.wajib_lampiran) form.set("lampiran", file);

    setSubmitting(true);
    try {
      const created = await submitLeave(token, form);
      setSuccess(`Pengajuan ${created.kode_jenis} berhasil dikirim dan menunggu verifikasi.`);
      setLeaveTypeCode("");
      setStartDate("");
      setEndDate("");
      setFile(null);
      setEmployeeID("");
      const fileInput = document.getElementById("lampiran") as HTMLInputElement | null;
      if (fileInput) fileInput.value = "";
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Pengajuan gagal dikirim.");
    } finally {
      setSubmitting(false);
    }
  }

  if (!profile) return <p className="text-sm text-slate-500">Memuat sesi...</p>;

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div>
        <p className="text-sm font-medium text-emerald-700">Pengajuan cuti</p>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight text-slate-900">Buat pengajuan baru</h1>
        <p className="mt-2 text-sm text-slate-500">Isi tanggal cuti. Jumlah hari akan dihitung ulang oleh server.</p>
      </div>

      <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm shadow-slate-900/[0.02] sm:p-7">
        {error && <div role="alert" className="mb-5 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}
        {success && (
          <div role="status" className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
            <span>{success}</span>
            <Link href="/dashboard/laporan" className="font-semibold underline underline-offset-2">Lihat riwayat</Link>
          </div>
        )}
        {loading ? (
          <p className="py-12 text-center text-sm text-slate-500">Memuat data form...</p>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-5">
            {isAdmin && (
              <label className="block">
                <span className="mb-2 block text-sm font-medium text-slate-700">Pegawai</span>
                <select
                  required
                  value={employeeID}
                  onChange={(event) => setEmployeeID(event.target.value)}
                  className="h-12 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm outline-none focus:border-emerald-600 focus:ring-4 focus:ring-emerald-600/10"
                >
                  <option value="">Pilih pegawai pada OPD Anda</option>
                  {employees.map((employee) => (
                    <option key={employee.id} value={employee.id}>{employee.nama} — {employee.nip}</option>
                  ))}
                </select>
              </label>
            )}

            <label className="block">
              <span className="mb-2 block text-sm font-medium text-slate-700">Jenis cuti</span>
              <select
                required
                value={leaveTypeCode}
                onChange={(event) => setLeaveTypeCode(event.target.value)}
                className="h-12 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm outline-none focus:border-emerald-600 focus:ring-4 focus:ring-emerald-600/10"
              >
                <option value="">Pilih jenis cuti</option>
                {leaveTypes.map((type) => {
                  const quota = profile.sisa_kuota[type.kode];
                  const unavailable =
                    !isAdmin &&
                    type.kode === "CT" &&
                    profile.ct_nonaktif &&
                    isCurrentYear;
                  const quotaLabel =
                    currentJakartaYear === null
                      ? "Memuat kuota..."
                      : unavailable
                      ? "Nonaktif tahun ini"
                      : isAdmin || !isCurrentYear
                        ? "Divalidasi server"
                        : quota == null
                          ? "Tanpa batas"
                          : `sisa ${quota} hari`;
                  return (
                    <option key={type.kode} value={type.kode} disabled={unavailable}>
                      {type.nama} ({type.kode}) — {quotaLabel}
                    </option>
                  );
                })}
              </select>
            </label>

            <div className="grid gap-4 sm:grid-cols-2">
              <label className="block">
                <span className="mb-2 block text-sm font-medium text-slate-700">Tanggal mulai</span>
                <input required type="date" value={startDate} onChange={(event) => setStartDate(event.target.value)} className="h-12 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm outline-none focus:border-emerald-600 focus:ring-4 focus:ring-emerald-600/10" />
              </label>
              <label className="block">
                <span className="mb-2 block text-sm font-medium text-slate-700">Tanggal selesai</span>
                <input required type="date" min={startDate || undefined} value={endDate} onChange={(event) => setEndDate(event.target.value)} className="h-12 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm outline-none focus:border-emerald-600 focus:ring-4 focus:ring-emerald-600/10" />
              </label>
            </div>

            <div className="flex items-center justify-between rounded-xl bg-slate-50 px-4 py-3">
              <div>
                <p className="text-sm font-semibold text-slate-800">Perkiraan jumlah hari</p>
                <p className="mt-0.5 text-xs text-slate-500">{selectedType?.hitung_hari === "KALENDER" ? "Hari kalender, termasuk akhir pekan" : "Hari kerja, Senin sampai Jumat"}</p>
              </div>
              <p className="text-xl font-bold text-emerald-700">{dayCount} <span className="text-sm font-medium">hari</span></p>
            </div>

            {selectedType?.wajib_lampiran && (
              <label className="block">
                <span className="mb-2 block text-sm font-medium text-slate-700">Lampiran surat dokter (PDF)</span>
                <input
                  id="lampiran"
                  required
                  type="file"
                  accept=".pdf,application/pdf"
                  onChange={(event) => setFile(event.target.files?.[0] ?? null)}
                  className="block w-full rounded-xl border border-dashed border-slate-300 bg-slate-50 px-3 py-3 text-sm text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-white file:px-3 file:py-2 file:text-xs file:font-semibold file:text-slate-700"
                />
                <span className="mt-2 block text-xs text-slate-400">Maksimal 2 MB. Server akan memeriksa format PDF.</span>
              </label>
            )}

            <div className="flex flex-col-reverse gap-3 border-t border-slate-100 pt-5 sm:flex-row sm:justify-end">
              <Link href="/dashboard" className="inline-flex h-11 items-center justify-center rounded-xl border border-slate-200 px-5 text-sm font-semibold text-slate-600 hover:bg-slate-50">Batal</Link>
              <button type="submit" disabled={submitting || loading} className="h-11 rounded-xl bg-emerald-700 px-5 text-sm font-semibold text-white transition hover:bg-emerald-800 disabled:cursor-not-allowed disabled:opacity-60">
                {submitting ? "Mengirim..." : "Kirim pengajuan"}
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
}
