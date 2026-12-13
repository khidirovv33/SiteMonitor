export interface CheckResult {
  id: number;
  site_id: number;
  status_code: number | null;
  response_time_ms: number;
  error_message: string | null;
  checked_at: string;
  site_name: string;
  site_url: string;
}

export type HistoryResultFilter = "all" | "success" | "failed";

export interface HistoryQuery {
  siteId?: number;
  result?: HistoryResultFilter;
  search?: string;
  from?: string; // ISO 8601
  page?: number;
  pageSize?: number;
}

export interface CheckResultPage {
  items: CheckResult[];
  total: number;
  page: number;
  page_size: number;
  counts: {
    all: number;
    success: number;
    failed: number;
  };
}
