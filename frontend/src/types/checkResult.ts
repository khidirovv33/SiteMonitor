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