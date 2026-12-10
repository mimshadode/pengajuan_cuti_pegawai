"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import { createEmployee, deleteEmployee, getEmployee, getEmployees, updateEmployee } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import type { Employee, Role } from "@/lib/types";

interface EmployeeForm {
  nip: string;
  nama: string;
  role: Role;
  ct_terpakai: number;
}

const emptyForm: EmployeeForm = { nip: "", nama: "", role: 2, ct_terpakai: 0 };

export default function EmployeesPage() {
  const { profile, token } = useAuth();
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [search, setSearch] = useState("");
  const [appliedSearch, setAppliedSearch] = useState("");
  const [form, setForm] = useState<EmployeeForm>(emptyForm);
  const [editingID, setEditingID] = useState<number | null>(null);
  const [selectedEmployee, setSelectedEmployee] = useState<Employee | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [showForm, setShowForm] = useState(false);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadEmployees = useCallback(async () => {
    if (!token) return;
    try {
      const result = await getEmployees(token, appliedSearch);
      setEmployees(result.items);
      setError("");
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Daftar pegawai gagal dimuat.");
    } finally {
      setLoading(false);
    }
  }, [appliedSearch, token]);

  useEffect(() => {
    if (!token || profile?.role !== 1) return;
    let active = true;
    getEmployees(token, appliedSearch)
      .then((result) => {
        if (active) {
          setEmployees(result.items);
          setError("");
        }
      })
      .catch((cause: unknown) => {
        if (active) setError(cause instanceof Error ? cause.message : "Daftar pegawai gagal dimuat.");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [appliedSearch, profile?.role, token]);

  if (!profile) return <p className="text-sm text-slate-500">Memuat sesi...</p>;
  if (profile.role !== 1) {
    return <p className="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700">Halaman ini hanya untuk Admin Kepegawaian.</p>;
  }

  function startCreate() {
    setEditingID(null);
    setForm(emptyForm);
    setShowForm(true);
    setError("");
    setSuccess("");
  }

  function startEdit(employee: Employee) {
    setEditingID(employee.id);
    setForm({
      nip: employee.nip,
      nama: employee.nama,
      role: employee.role,
      ct_terpakai: employee.ct_terpakai_awal,
    });
    setShowForm(true);
    setError("");
    setSuccess("");
  }

  async function showDetails(employee: Employee) {
    if (!token) return;
    setDetailLoading(true);
    setSelectedEmployee(null);
    setError("");
    try {
      setSelectedEmployee(await getEmployee(token, employee.id));
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Detail pegawai gagal dimuat.");
    } finally {
      setDetailLoading(false);
    }
  }

  async function handleSave(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token) return;
    setError("");
    setSuccess("");
    setSaving(true);
    try {
      if (editingID) {
        await updateEmployee(token, editingID, form);
        setSuccess("Data pegawai berhasil diperbarui.");
      } else {
        await createEmployee(token, form);
        setSuccess("Pegawai berhasil ditambahkan.");
      }
      setShowForm(false);
      setEditingID(null);
      setForm(emptyForm);
      setLoading(true);
      await loadEmployees();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Data pegawai gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(employee: Employee) {
    if (!token) return;
    if (!window.confirm(`Hapus akun ${employee.nama}? Pegawai dengan riwayat cuti tidak dapat dihapus.`)) return;
    setError("");
    setSuccess("");
    try {
      await deleteEmployee(token, employee.id);
      setSuccess("Pegawai berhasil dihapus.");
      setLoading(true);
      await loadEmployees();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Pegawai gagal dihapus.");
    }
  }

  function applySearch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setAppliedSearch(search.trim());
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm font-medium text-emerald-700">Administrasi</p>
          <h1 className="mt-1 text-2xl font-semibold tracking-tight text-slate-900">Master pegawai</h1>
          <p className="mt-2 text-sm text-slate-500">Pegawai yang tampil hanya berasal dari {profile.opd.nama}.</p>
        </div>
        <div className="flex flex-wrap gap-2 print:hidden">
          <button type="button" onClick={() => window.print()} className="h-10 rounded-xl border border-slate-200 bg-white px-4 text-sm font-semibold text-slate-600 hover:bg-slate-50">Cetak / Simpan PDF</button>
          <button type="button" onClick={startCreate} className="h-10 rounded-xl bg-emerald-700 px-4 text-sm font-semibold text-white hover:bg-emerald-800">+ Tambah pegawai</button>
        </div>
      </div>

      {error && <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 print:hidden">{error}</div>}
      {success && <div role="status" className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800 print:hidden">{success}</div>}

      {detailLoading && <p className="text-sm text-slate-500">Memuat detail pegawai...</p>}
      {selectedEmployee && (
        <section aria-labelledby="employee-details-title" className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm print:hidden">
          <div className="flex items-start justify-between gap-4">
            <div>
              <h2 id="employee-details-title" className="font-semibold text-slate-900">Detail pegawai</h2>
              <p className="mt-1 text-sm text-slate-500">{selectedEmployee.nama}</p>
            </div>
            <button type="button" onClick={() => setSelectedEmployee(null)} className="text-sm font-semibold text-slate-500 hover:text-slate-800">Tutup</button>
          </div>
          <dl className="mt-4 grid gap-4 text-sm sm:grid-cols-2 lg:grid-cols-3">
            <div><dt className="text-slate-500">NIP</dt><dd className="mt-1 font-medium text-slate-800">{selectedEmployee.nip}</dd></div>
            <div><dt className="text-slate-500">OPD</dt><dd className="mt-1 font-medium text-slate-800">{profile.opd.nama} ({selectedEmployee.kode_opd})</dd></div>
            <div><dt className="text-slate-500">Role</dt><dd className="mt-1 font-medium text-slate-800">{selectedEmployee.role === 1 ? "Admin Kepegawaian" : "Pegawai"}</dd></div>
            <div><dt className="text-slate-500">CT terpakai awal</dt><dd className="mt-1 font-medium text-slate-800">{selectedEmployee.ct_terpakai_awal} hari</dd></div>
            <div><dt className="text-slate-500">Sisa kuota CT</dt><dd className="mt-1 font-medium text-slate-800">{selectedEmployee.sisa_kuota_ct ?? 0} hari</dd></div>
          </dl>
        </section>
      )}

      {showForm && (
        <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm sm:p-6 print:hidden">
          <div className="mb-5 flex items-center justify-between">
            <h2 className="font-semibold text-slate-900">{editingID ? "Ubah data pegawai" : "Tambah pegawai"}</h2>
            <button type="button" onClick={() => setShowForm(false)} className="text-sm text-slate-500 hover:text-slate-800">Tutup</button>
          </div>
          <form onSubmit={handleSave} className="grid gap-4 sm:grid-cols-2">
            <label className="text-sm font-medium text-slate-700">
              NIP (18 digit)
              <input required minLength={18} maxLength={18} pattern="[0-9]{18}" inputMode="numeric" value={form.nip} onChange={(event) => setForm({ ...form, nip: event.target.value.replace(/\D/g, "") })} className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 text-sm font-normal outline-none focus:border-emerald-600" />
            </label>
            <label className="text-sm font-medium text-slate-700">
              Nama
              <input required value={form.nama} onChange={(event) => setForm({ ...form, nama: event.target.value })} className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 text-sm font-normal outline-none focus:border-emerald-600" />
            </label>
            <label className="text-sm font-medium text-slate-700">
              Role
              <select value={form.role} onChange={(event) => setForm({ ...form, role: event.target.value === "1" ? 1 : 2 })} className="mt-2 h-11 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm font-normal">
                <option value={2}>Pegawai</option>
                <option value={1}>Admin Kepegawaian</option>
              </select>
            </label>
            <label className="text-sm font-medium text-slate-700">
              CT terpakai awal
              <input required type="number" min={0} max={12} value={form.ct_terpakai} onChange={(event) => setForm({ ...form, ct_terpakai: Number(event.target.value) })} className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 text-sm font-normal outline-none focus:border-emerald-600" />
            </label>
            <div className="flex gap-2 sm:col-span-2 sm:justify-end">
              <button type="button" onClick={() => setShowForm(false)} className="h-10 rounded-lg border border-slate-200 px-4 text-sm font-semibold text-slate-600">Batal</button>
              <button type="submit" disabled={saving} className="h-10 rounded-lg bg-emerald-700 px-4 text-sm font-semibold text-white disabled:opacity-50">{saving ? "Menyimpan..." : editingID ? "Simpan perubahan" : "Simpan pegawai"}</button>
            </div>
          </form>
          {!editingID && <p className="mt-3 text-xs text-slate-400">Kata sandi awal pegawai baru sama dengan NIP.</p>}
        </section>
      )}

      <section className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm shadow-slate-900/[0.02]">
        <form onSubmit={applySearch} className="flex flex-col gap-3 border-b border-slate-100 p-4 sm:flex-row print:hidden">
          <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Cari nama atau NIP" className="h-10 flex-1 rounded-lg border border-slate-200 px-3 text-sm outline-none focus:border-emerald-600" />
          <button type="submit" className="h-10 rounded-lg border border-slate-200 px-4 text-sm font-semibold text-slate-600 hover:bg-slate-50">Cari</button>
        </form>
        {loading ? (
          <p className="px-6 py-12 text-center text-sm text-slate-500">Memuat daftar pegawai...</p>
        ) : employees.length === 0 ? (
          <p className="px-6 py-12 text-center text-sm text-slate-500">Tidak ada pegawai ditemukan.</p>
        ) : (
          <div className="overflow-x-auto print:overflow-visible">
            <table className="w-full min-w-[900px] text-left text-sm print:min-w-full">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3">Pegawai</th>
                  <th className="px-5 py-3">OPD</th>
                  <th className="px-5 py-3">Role</th>
                  <th className="px-5 py-3">Sisa CT</th>
                  <th className="px-5 py-3 text-right print:hidden">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {employees.map((employee) => (
                  <tr key={employee.id} className="text-slate-600">
                    <td className="px-5 py-4">
                      <p className="font-semibold text-slate-800">{employee.nama}</p>
                      <p className="mt-0.5 text-xs text-slate-400">{employee.nip}</p>
                    </td>
                    <td className="px-5 py-4">{profile.opd.nama}</td>
                    <td className="px-5 py-4">{employee.role === 1 ? "Admin Kepegawaian" : "Pegawai"}</td>
                    <td className="px-5 py-4">{employee.sisa_kuota_ct ?? 0} hari</td>
                    <td className="px-5 py-4 print:hidden">
                      <div className="flex justify-end gap-3">
                        <button type="button" onClick={() => void showDetails(employee)} className="text-xs font-semibold text-slate-600 hover:text-slate-900">Detail</button>
                        <button type="button" onClick={() => startEdit(employee)} className="text-xs font-semibold text-emerald-700 hover:text-emerald-900">Ubah</button>
                        {employee.id !== profile.id && <button type="button" onClick={() => void handleDelete(employee)} className="text-xs font-semibold text-rose-600 hover:text-rose-800">Hapus</button>}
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
