import type { CheckResult } from "./checkResult";
import type { Site } from "./site";

// Сайт и его последние проверки, новые первыми (GET /stats/sites).
export interface SiteWithChecks {
  site: Site;
  recent: CheckResult[];
}

export type ChartRange = "24h" | "7d" | "30d";

// Сводка для Dashboard (GET /stats/overview).
export interface Overview {
  uptime: { current: number | null; previous: number | null };
  response: { current: number | null; previous: number | null };
  bucket_seconds: number;
  chart: { time: string; avg_response_ms: number | null }[];
}

// Инцидент в ответе API (GET /incidents).
export interface IncidentResponse {
  id: number;
  site_id: number;
  site_name: string;
  site_url: string;
  started_at: string;
  ended_at: string | null;
  failed_checks: number;
  last_error: CheckResult;
}
