import { useCallback, useEffect, useRef, useState } from "react";
import { Download, History as HistoryIcon, Search } from "lucide-react";

import { checkResultService } from "../services/checkResultService";
import { siteService } from "../services/siteService";
import type {
  CheckResultPage,
  HistoryQuery,
  HistoryResultFilter,
} from "../types/checkResult";
import type { Site } from "../types/site";
import {
  EmptyState,
  ErrorBanner,
  SiteAvatar,
  SkeletonRows,
  StatusBadge,
  StatusDot,
} from "../components/ui";
import {
  describeError,
  formatDateTime,
  formatMs,
  getStatus,
  saveFile,
} from "../utils/monitoring";
import { usePolling } from "../utils/usePolling";

const PAGE_SIZE = 20;
const SEARCH_DELAY_MS = 350;

type Period = "24h" | "7d" | "30d" | "all";

const PERIOD_MS: Record<Exclude<Period, "all">, number> = {
  "24h": 24 * 60 * 60 * 1000,
  "7d": 7 * 24 * 60 * 60 * 1000,
  "30d": 30 * 24 * 60 * 60 * 1000,
};

// Фильтрация и пагинация выполняются на сервере (/check-results/search),
// поэтому страница загружает только 20 строк, сколько бы проверок ни было.
function History() {
  const [sites, setSites] = useState<Site[]>([]);
  const [data, setData] = useState<CheckResultPage | null>(null);
  const [loadedKey, setLoadedKey] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [exporting, setExporting] = useState(false);

  const [query, setQuery] = useState("");
  const [search, setSearch] = useState("");
  const [siteId, setSiteId] = useState("all");
  const [period, setPeriod] = useState<Period>("all");
  const [resultFilter, setResultFilter] = useState<HistoryResultFilter>("all");
  const [page, setPage] = useState(1);

  // Любая смена фильтра возвращает на первую страницу.
  function withReset<T>(setter: (value: T) => void) {
    return (value: T) => {
      setter(value);
      setPage(1);
    };
  }
  const changeQuery = withReset(setQuery);
  const changeSite = withReset(setSiteId);
  const changePeriod = withReset(setPeriod);
  const changeResult = withReset(setResultFilter);

  // Поиск отправляем, когда пользователь перестал печатать.
  useEffect(() => {
    const timer = window.setTimeout(() => setSearch(query.trim()), SEARCH_DELAY_MS);
    return () => window.clearTimeout(timer);
  }, [query]);

  useEffect(() => {
    siteService
      .getAll()
      .then((list) =>
        setSites([...(list ?? [])].sort((a, b) => a.name.localeCompare(b.name))),
      )
      .catch(() => setSites([]));
  }, []);

  const filters = useCallback(
    (): HistoryQuery => ({
      siteId: siteId === "all" ? undefined : Number(siteId),
      result: resultFilter,
      search,
      from:
        period === "all"
          ? undefined
          : new Date(Date.now() - PERIOD_MS[period]).toISOString(),
    }),
    [siteId, resultFilter, search, period],
  );

  const requestKey = JSON.stringify([siteId, resultFilter, search, period, page]);
  const lastRequest = useRef(0);

  const load = useCallback(() => {
    // Ответ на устаревший запрос (фильтр уже сменился) игнорируем.
    const requestId = ++lastRequest.current;
    const isLatest = () => requestId === lastRequest.current;

    return checkResultService
      .search({ ...filters(), page, pageSize: PAGE_SIZE })
      .then((result) => {
        if (!isLatest()) return;
        setData(result);
        setError("");

        // Строк стало меньше (например, сайт удалён) — переходим на последнюю страницу.
        const lastPage = Math.max(1, Math.ceil(result.total / PAGE_SIZE));
        if (page > lastPage) setPage(lastPage);
      })
      .catch((err) => {
        if (isLatest()) {
          setError(err instanceof Error ? err.message : "Could not load history.");
        }
      })
      .finally(() => {
        if (isLatest()) setLoadedKey(requestKey);
      });
  }, [filters, page, requestKey]);

  useEffect(() => {
    load();
  }, [load]);

  usePolling(load);

  function exportCsv() {
    setExporting(true);
    checkResultService
      .exportCsv(filters())
      .then((blob) => saveFile("sitemonitor-history.csv", blob))
      .catch((err) =>
        setError(err instanceof Error ? err.message : "Could not export history."),
      )
      .finally(() => setExporting(false));
  }

  const loading = data === null && !error;
  const fetching = data !== null && loadedKey !== requestKey;
  const filtersActive =
    query.trim() !== "" || siteId !== "all" || period !== "all" || resultFilter !== "all";

  const rows = data?.items ?? [];
  const total = data?.total ?? 0;
  const counts = data?.counts ?? { all: 0, success: 0, failed: 0 };
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE));
  const current = Math.min(data?.page ?? page, pageCount);
  const firstRow = (current - 1) * PAGE_SIZE + 1;

  // Номера страниц: первая, последняя и соседние с текущей.
  const pages: (number | "gap")[] = [];
  for (let p = 1; p <= pageCount; p++) {
    if (p === 1 || p === pageCount || Math.abs(p - current) <= 1) pages.push(p);
    else if (pages[pages.length - 1] !== "gap") pages.push("gap");
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>Monitoring History</h1>
          <p>View all website monitoring checks.</p>
        </div>

        <button
          className="btn btn-secondary"
          onClick={exportCsv}
          disabled={total === 0 || exporting}
        >
          <Download size={16} className={exporting ? "spin" : ""} />
          {exporting ? "Exporting..." : "Export CSV"}
        </button>
      </div>

      {error && <ErrorBanner message={error} />}

      {/* Если данные не загрузились, показываем только ошибку. */}
      {!(error && data === null) && (
        <div className="card">
          {loading ? (
            <SkeletonRows rows={8} />
          ) : counts.all === 0 && !filtersActive ? (
            <EmptyState
              icon={<HistoryIcon size={26} />}
              title="No monitoring history yet"
              description="Your website checks will appear here as soon as the first check runs."
            />
          ) : (
            <>
              <div className="toolbar">
                <label className="search-input">
                  <Search size={16} />
                  <input
                    value={query}
                    onChange={(event) => changeQuery(event.target.value)}
                    placeholder="Search..."
                  />
                </label>

                <select
                  className="select"
                  value={siteId}
                  onChange={(event) => changeSite(event.target.value)}
                >
                  <option value="all">All websites</option>
                  {sites.map((site) => (
                    <option key={site.id} value={site.id}>
                      {site.name}
                    </option>
                  ))}
                </select>

                <select
                  className="select"
                  value={period}
                  onChange={(event) => changePeriod(event.target.value as Period)}
                >
                  <option value="24h">Last 24 hours</option>
                  <option value="7d">Last 7 days</option>
                  <option value="30d">Last 30 days</option>
                  <option value="all">All time</option>
                </select>

                <div className="toolbar-end">
                  <button
                    className={`chip ${resultFilter === "all" ? "active" : ""}`}
                    onClick={() => changeResult("all")}
                  >
                    All · {counts.all.toLocaleString("ru-RU")}
                  </button>
                  <button
                    className={`chip ${resultFilter === "success" ? "active" : ""}`}
                    onClick={() => changeResult("success")}
                  >
                    <StatusDot status="up" /> Success · {counts.success.toLocaleString("ru-RU")}
                  </button>
                  <button
                    className={`chip ${resultFilter === "failed" ? "active" : ""}`}
                    onClick={() => changeResult("failed")}
                  >
                    <StatusDot status="down" /> Failed · {counts.failed.toLocaleString("ru-RU")}
                  </button>
                </div>
              </div>

              {total === 0 ? (
                <EmptyState
                  icon={<Search size={26} />}
                  title="No checks found"
                  description="Try another website, period or result filter."
                />
              ) : (
                <>
                  <div className={`table-wrap ${fetching ? "is-fetching" : ""}`}>
                    <table className="data-table">
                      <thead>
                        <tr>
                          <th>Website</th>
                          <th>Result</th>
                          <th>HTTP code</th>
                          <th>Response time</th>
                          <th>Checked at</th>
                        </tr>
                      </thead>
                      <tbody>
                        {rows.map((r) => {
                          const status = getStatus(r);

                          return (
                            <tr key={r.id}>
                              <td>
                                <div className="site-cell">
                                  <SiteAvatar name={r.site_name} />
                                  <div style={{ minWidth: 0 }}>
                                    <div className="site-name">{r.site_name}</div>
                                    <span className="site-url">{r.site_url}</span>
                                  </div>
                                </div>
                              </td>
                              <td>
                                <StatusBadge
                                  status={status}
                                  label={
                                    status === "down"
                                      ? "Failed"
                                      : status === "slow"
                                        ? "Slow"
                                        : "Success"
                                  }
                                />
                                {status === "down" && (
                                  <div className="uptime-label">{describeError(r)}</div>
                                )}
                              </td>
                              <td>
                                <span
                                  className={`badge code ${status === "down" ? "badge-down" : "badge-neutral"}`}
                                >
                                  {r.status_code ?? "—"}
                                </span>
                              </td>
                              <td>
                                <b>
                                  {status === "down" && r.status_code === null
                                    ? "—"
                                    : formatMs(r.response_time_ms)}
                                </b>
                              </td>
                              <td className="muted">{formatDateTime(r.checked_at)}</td>
                            </tr>
                          );
                        })}
                      </tbody>
                    </table>
                  </div>

                  <div className="pagination">
                    <span>
                      Showing {firstRow}–{Math.min(firstRow + rows.length - 1, total)} of{" "}
                      {total.toLocaleString("ru-RU")} checks
                    </span>

                    {pageCount > 1 && (
                      <div className="pages">
                        <button disabled={current === 1} onClick={() => setPage(current - 1)}>
                          ‹
                        </button>
                        {pages.map((p, i) =>
                          p === "gap" ? (
                            <span key={`gap${i}`}>…</span>
                          ) : (
                            <button
                              key={p}
                              className={p === current ? "active" : ""}
                              onClick={() => setPage(p)}
                            >
                              {p}
                            </button>
                          ),
                        )}
                        <button
                          disabled={current === pageCount}
                          onClick={() => setPage(current + 1)}
                        >
                          ›
                        </button>
                      </div>
                    )}
                  </div>
                </>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
}

export default History;
