import type {
  ApiEnvelope,
  Employee,
  LeaveApplication,
  LeaveType,
  PageResult,
  Profile,
  User,
} from "@/lib/types";

const API_BASE_URL = (
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly details: unknown = null,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {},
  token?: string,
): Promise<T> {
  const headers = new Headers(options.headers);
  if (token) headers.set("Authorization", `Bearer ${token}`);
  if (options.body && !(options.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      ...options,
      headers,
      cache: "no-store",
    });
  } catch {
    throw new ApiError("Tidak dapat terhubung ke server. Periksa backend dan koneksi Anda.", 0);
  }

  let envelope: ApiEnvelope<T>;
  try {
    envelope = (await response.json()) as ApiEnvelope<T>;
  } catch {
    throw new ApiError("Server mengirim respons yang tidak dapat dibaca.", response.status);
  }

  if (!response.ok || !envelope.success) {
    throw new ApiError(
      envelope.message || "Permintaan gagal.",
      response.status,
      envelope.errors,
    );
  }
  return envelope.data;
}

export async function login(nip: string, password: string) {
  return request<{ token: string; user: User }>("/api/auth/login", {
    method: "POST",
    body: JSON.stringify({ nip, password }),
  });
}

export function getProfile(token: string) {
  return request<Profile>("/api/auth/me", {}, token);
}

export function getLeaveTypes(token: string) {
  return request<LeaveType[]>("/api/jenis-cuti", {}, token);
}

export function getEmployees(token: string, search = "") {
  const params = new URLSearchParams({ page: "1", limit: "100" });
  if (search) params.set("search", search);
  return request<PageResult<Employee>>(`/api/pegawai?${params}`, {}, token);
}

export function getEmployee(token: string, id: number) {
  return request<Employee>(`/api/pegawai/${id}`, {}, token);
}

export function createEmployee(
  token: string,
  employee: { nip: string; nama: string; role: 1 | 2; ct_terpakai: number },
) {
  return request<Employee>("/api/pegawai", {
    method: "POST",
    body: JSON.stringify(employee),
  }, token);
}

export function updateEmployee(
  token: string,
  id: number,
  employee: { nip: string; nama: string; role: 1 | 2; ct_terpakai: number },
) {
  return request<Employee>(`/api/pegawai/${id}`, {
    method: "PUT",
    body: JSON.stringify(employee),
  }, token);
}

export function deleteEmployee(token: string, id: number) {
  return request<null>(`/api/pegawai/${id}`, { method: "DELETE" }, token);
}

export function getLeaveApplications(
  token: string,
  filters: {
    page?: number;
    limit?: number;
    status?: number;
    kode_jenis?: string;
    tanggal_dari?: string;
    tanggal_sampai?: string;
    pegawai_id?: number;
  } = {},
) {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(filters)) {
    if (value !== undefined && value !== "") params.set(key, String(value));
  }
  const query = params.size ? `?${params.toString()}` : "";
  return request<PageResult<LeaveApplication>>(`/api/cuti${query}`, {}, token);
}

export function submitLeave(token: string, form: FormData) {
  return request<LeaveApplication>(
    "/api/cuti",
    { method: "POST", body: form },
    token,
  );
}

export function updateLeave(token: string, id: number, form: FormData) {
  return request<LeaveApplication>(
    `/api/cuti/${id}`,
    { method: "PUT", body: form },
    token,
  );
}

export function verifyLeave(token: string, id: number, status: 2 | 3) {
  return request<LeaveApplication>(
    `/api/cuti/${id}/verifikasi`,
    { method: "PATCH", body: JSON.stringify({ status }) },
    token,
  );
}

export function deleteLeave(token: string, id: number) {
  return request<null>(`/api/cuti/${id}`, { method: "DELETE" }, token);
}

export async function downloadAttachment(token: string, id: number) {
  const response = await fetch(`${API_BASE_URL}/api/cuti/${id}/lampiran?download=1`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
  });
  if (!response.ok) {
    let message = "Lampiran gagal diunduh.";
    try {
      const body = (await response.json()) as ApiEnvelope<null>;
      message = body.message || message;
    } catch {
      // Keep the readable fallback when the attachment endpoint returns no JSON.
    }
    throw new ApiError(message, response.status);
  }
  return response.blob();
}
