export type Role = 1 | 2;
export type LeaveStatus = 1 | 2 | 3;
export type DayCountMode = "KERJA" | "KALENDER";

export interface Opd {
  kode: number;
  nama: string;
}

export interface User {
  id: number;
  nip: string;
  nama: string;
  role: Role;
  opd: Opd;
}

export interface Profile extends User {
  sisa_kuota: Record<string, number | null>;
  ct_nonaktif: boolean;
}

export interface LeaveType {
  kode: string;
  nama: string;
  kuota_tahunan: number | null;
  potong_kuota: boolean;
  hitung_hari: DayCountMode;
  wajib_lampiran: boolean;
}

export interface Employee {
  id: number;
  nip: string;
  nama: string;
  kode_opd: number;
  role: Role;
  ct_terpakai_awal: number;
  sisa_kuota_ct?: number;
}

export interface LeaveApplication {
  id: number;
  pegawai_id: number;
  kode_opd: number;
  kode_jenis: string;
  tanggal_awal: string;
  tanggal_akhir: string;
  jumlah_hari: number;
  lampiran_nama: string | null;
  lampiran_size: number | null;
  status: LeaveStatus;
  dibuat_oleh: number;
  diverifikasi_oleh: number | null;
  diverifikasi_at: string | null;
  created_at: string;
  nip?: string;
  nama_pegawai?: string;
  nama_jenis?: string;
  nama_opd?: string;
}

export interface PageResult<T> {
  items: T[];
  pagination: {
    page: number;
    limit: number;
    total: number;
  };
}

export interface ApiEnvelope<T> {
  success: boolean;
  message: string;
  data: T;
  errors: unknown;
}
