import { apiDownload, apiRequest } from "./api";
import type { CheckResult, CheckResultPage, HistoryQuery } from "../types/checkResult";

// Параметры фильтров истории для /check-results/search и /export.
export function historyParams(query: HistoryQuery): URLSearchParams {
  const params = new URLSearchParams();
  if (query.siteId) params.set("site_id", String(query.siteId));
  if (query.result && query.result !== "all") params.set("result", query.result);
  if (query.search?.trim()) params.set("q", query.search.trim());
  if (query.from) params.set("from", query.from);
  if (query.page) params.set("page", String(query.page));
  if (query.pageSize) params.set("page_size", String(query.pageSize));
  return params;
}

function withParams(path: string, params: URLSearchParams) {
  const qs = params.toString();
  return qs ? `${path}?${qs}` : path;
}

export const checkResultService = {
  getAll(): Promise<CheckResult[]> {
    return apiRequest<CheckResult[]>("/check-results");
  },

  // Страница истории: фильтрация и пагинация на сервере.
  search(query: HistoryQuery): Promise<CheckResultPage> {
    return apiRequest<CheckResultPage>(withParams("/check-results/search", historyParams(query)));
  },

  // CSV со всеми проверками по тем же фильтрам (без пагинации).
  exportCsv(query: HistoryQuery): Promise<Blob> {
    return apiDownload(
      withParams("/check-results/export", historyParams({ ...query, page: undefined, pageSize: undefined })),
    );
  },
};
