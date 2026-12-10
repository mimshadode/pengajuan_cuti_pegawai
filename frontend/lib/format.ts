import type { DayCountMode, LeaveStatus } from "@/lib/types";

export function leaveStatusLabel(status: LeaveStatus) {
  if (status === 1) return "Menunggu";
  if (status === 2) return "Disetujui";
  return "Ditolak";
}

export function leaveStatusClass(status: LeaveStatus) {
  if (status === 1) return "bg-amber-50 text-amber-700 ring-amber-200";
  if (status === 2) return "bg-emerald-50 text-emerald-700 ring-emerald-200";
  return "bg-rose-50 text-rose-700 ring-rose-200";
}

export function formatDate(value: string) {
  const [year, month, day] = value.slice(0, 10).split("-").map(Number);
  if (!year || !month || !day) return value;
  return new Intl.DateTimeFormat("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(year, month - 1, day)));
}

export function countLeaveDays(start: string, end: string, mode: DayCountMode) {
  if (!start || !end || end < start) return 0;
  const [startYear, startMonth, startDay] = start.split("-").map(Number);
  const [endYear, endMonth, endDay] = end.split("-").map(Number);
  let date = Date.UTC(startYear, startMonth - 1, startDay);
  const lastDate = Date.UTC(endYear, endMonth - 1, endDay);
  let total = 0;
  while (date <= lastDate) {
    const weekday = new Date(date).getUTCDay();
    if (mode === "KALENDER" || (weekday !== 0 && weekday !== 6)) total += 1;
    date += 24 * 60 * 60 * 1000;
  }
  return total;
}

export function formatQuota(value: number | null | undefined) {
  return value == null ? "Tanpa batas" : `${value} hari`;
}
