import type { CheckResult } from "../types/checkResult";

// Порог, после которого успешный ответ считается медленным.
export const SLOW_RESPONSE_MS = 1000;

export type SiteStatus = "up" | "slow" | "down" | "unknown";

// Проверка успешна, если сайт ответил кодом 2xx/3xx без ошибки.
export function isSuccessful(result?: CheckResult | null): boolean {
  return Boolean(
    result &&
      result.status_code !== null &&
      result.status_code >= 200 &&
      result.status_code < 400 &&
      !result.error_message,
  );
}

export function getStatus(result?: CheckResult | null): SiteStatus {
  if (!result) return "unknown";
  if (!isSuccessful(result)) return "down";
  if (result.response_time_ms >= SLOW_RESPONSE_MS) return "slow";
  return "up";
}

// Группирует проверки по сайту. API отдаёт их по checked_at DESC,
// поэтому первая проверка в каждой группе — самая свежая.
export function groupBySite(results: CheckResult[]): Map<number, CheckResult[]> {
  const map = new Map<number, CheckResult[]>();

  for (const result of results) {
    const list = map.get(result.site_id);
    if (list) list.push(result);
    else map.set(result.site_id, [result]);
  }

  for (const list of map.values()) {
    list.sort(
      (a, b) =>
        new Date(b.checked_at).getTime() - new Date(a.checked_at).getTime(),
    );
  }

  return map;
}

// Процент успешных проверок или null, если проверок нет.
export function uptimePercent(results: CheckResult[]): number | null {
  if (results.length === 0) return null;
  const ok = results.filter(isSuccessful).length;
  return (ok / results.length) * 100;
}

export function formatPercent(value: number | null): string {
  if (value === null) return "—";
  return value === 100 ? "100%" : `${value.toFixed(2)}%`;
}

export function formatMs(ms: number): string {
  return `${ms.toLocaleString("ru-RU")} ms`;
}

export function formatDuration(ms: number): string {
  const minutes = Math.max(1, Math.round(ms / 60000));
  if (minutes < 60) return `${minutes} min`;
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (hours < 24) return rest ? `${hours}h ${rest}m` : `${hours}h`;
  const days = Math.floor(hours / 24);
  return `${days}d ${hours % 24}h`;
}

export function timeAgo(date: string): string {
  const seconds = Math.round((Date.now() - new Date(date).getTime()) / 1000);
  if (seconds < 60) return `${Math.max(seconds, 0)} s ago`;
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return `${minutes} min ago`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours} h ago`;
  const days = Math.round(hours / 24);
  return `${days} d ago`;
}

export function formatDateTime(date: string): string {
  return new Date(date).toLocaleString("ru-RU", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

export function hostname(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, "");
  } catch {
    return url;
  }
}

// Короткое объяснение ошибки проверки.
export function describeError(result: CheckResult): string {
  const message = (result.error_message ?? "").toLowerCase();

  if (message.includes("no such host") || message.includes("lookup")) {
    return "DNS resolution failed";
  }
  if (message.includes("timeout") || message.includes("deadline exceeded")) {
    return "Connection timeout";
  }
  if (message.includes("connection refused")) {
    return "Connection refused";
  }
  if (message.includes("certificate") || message.includes("tls")) {
    return "SSL / TLS error";
  }
  if (result.status_code !== null && result.status_code >= 400) {
    return `HTTP ${result.status_code}`;
  }
  return "Connection failed";
}

export interface Incident {
  key: string;
  siteId: number;
  siteName: string;
  siteUrl: string;
  start: string;
  end: string | null; // null — инцидент ещё идёт
  failedChecks: number;
  lastError: CheckResult;
}

// Инцидент — серия подряд идущих неудачных проверок одного сайта.
export function buildIncidents(results: CheckResult[]): Incident[] {
  const incidents: Incident[] = [];

  for (const [siteId, list] of groupBySite(results)) {
    const chronological = [...list].reverse();
    let current: Incident | null = null;

    for (const check of chronological) {
      if (!isSuccessful(check)) {
        if (!current) {
          current = {
            key: `${siteId}-${check.id}`,
            siteId,
            siteName: check.site_name,
            siteUrl: check.site_url,
            start: check.checked_at,
            end: null,
            failedChecks: 0,
            lastError: check,
          };
        }
        current.failedChecks += 1;
        current.lastError = check;
      } else if (current) {
        current.end = check.checked_at;
        incidents.push(current);
        current = null;
      }
    }

    if (current) incidents.push(current);
  }

  return incidents.sort(
    (a, b) => new Date(b.start).getTime() - new Date(a.start).getTime(),
  );
}

export function incidentDuration(incident: Incident): number {
  const end = incident.end ? new Date(incident.end).getTime() : Date.now();
  return end - new Date(incident.start).getTime();
}

export function downloadCsv(filename: string, rows: (string | number)[][]) {
  const csv = rows
    .map((row) =>
      row.map((cell) => `"${String(cell).replace(/"/g, '""')}"`).join(","),
    )
    .join("\n");

  const blob = new Blob(["﻿" + csv], { type: "text/csv;charset=utf-8" });
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = filename;
  link.click();
  URL.revokeObjectURL(link.href);
}
