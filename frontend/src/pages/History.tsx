import { useEffect, useMemo, useState } from "react";
import { Download, History as HistoryIcon, Search } from "lucide-react";

import { checkResultService } from "../services/checkResultService";
import type { CheckResult } from "../types/checkResult";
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
  downloadCsv,
  formatDateTime,
  formatMs,
  getStatus,
} from "../utils/monitoring";

const PAGE_SIZE = 20;

type Period = "24h" | "7d" | "30d" | "all";
type ResultFilter = "all" | "success" | "failed";

const PERIOD_MS: Record<Exclude<Period, "all">, number> = {
  "24h": 24 * 60 * 60 * 1000,
  "7d": 7 * 24 * 60 * 60 * 1000,
  "30d": 30 * 24 * 60 * 60 * 1000,
};

function History() {
  const [results, setResults] = useState<CheckResult[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const [query, setQuery] = useState("");
  const [siteId, setSiteId] = useState("all");
  const [period, setPeriod] = useState<Period>("all");
  const [resultFilter, setResultFilter] = useState<ResultFilter>("all");
  const [page, setPage] = useState(1);
  const [loadedAt, setLoadedAt] = useState(() => Date.now());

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

  useEffect(() => {
    checkResultService
      .getAll()
      .then((data) => {
        setResults(data ?? []);
        setLoadedAt(Date.now());
      })
      .catch((err) =>
        setError(err instanceof Error ? err.message : "Не удалось загрузить историю"),
      )
      .finally(() => setLoading(false));
  }, []);

  // Список сайтов для фильтра берём из самой истории.
  const siteOptions = useMemo(() => {
    const map = new Map<number, string>();
    for (const r of results) map.set(r.site_id, r.site_name);
    return [...map.entries()].sort((a, b) => a[1].localeCompare(b[1]));
  }, [results]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    const from = period === "all" ? 0 : loadedAt - PERIOD_MS[period];

    return results.filter((r) => {
      const status = getStatus(r);
      if (siteId !== "all" && r.site_id !== Number(siteId)) return false;
      if (from && new Date(r.checked_at).getTime() < from) return false;
      if (resultFilter === "success" && status === "down") return false;
      if (resultFilter === "failed" && status !== "down") return false;
      if (q && !r.site_name.toLowerCase().includes(q) && !r.site_url.toLowerCase().includes(q))
        return false;
      return true;
    });
  }, [results, query, siteId, period, resultFilter, loadedAt]);

  const pageCount = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE));
  const current = Math.min(page, pageCount);
  const pageRows = filtered.slice((current - 1) * PAGE_SIZE, current * PAGE_SIZE);

  function exportCsv() {
    downloadCsv("sitemonitor-history.csv", [
      ["Website", "URL", "Result", "HTTP code", "Response time (ms)", "Error", "Checked at"],
      ...filtered.map((r) => [
        r.site_name,
        r.site_url,
        getStatus(r) === "down" ? "Failed" : "Success",
        r.status_code ?? "",
        r.response_time_ms,
        r.error_message ?? "",
        r.checked_at,
      ]),
    ]);
  }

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
          disabled={filtered.length === 0}
        >
          <Download size={16} />
          Export CSV
        </button>
      </div>

      {error && <ErrorBanner message={error} />}

      <div className="card">
        {loading ? (
          <SkeletonRows rows={8} />
        ) : results.length === 0 ? (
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
                {siteOptions.map(([id, name]) => (
                  <option key={id} value={id}>
                    {name}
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
                  All
                </button>
                <button
                  className={`chip ${resultFilter === "success" ? "active" : ""}`}
                  onClick={() => changeResult("success")}
                >
                  <StatusDot status="up" /> Success
                </button>
                <button
                  className={`chip ${resultFilter === "failed" ? "active" : ""}`}
                  onClick={() => changeResult("failed")}
                >
                  <StatusDot status="down" /> Failed
                </button>
              </div>
            </div>

            {filtered.length === 0 ? (
              <EmptyState
                icon={<Search size={26} />}
                title="No checks found"
                description="Try another website, period or result filter."
              />
            ) : (
              <>
                <div className="table-wrap">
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
                      {pageRows.map((r) => {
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
                                label={status === "down" ? "Failed" : status === "slow" ? "Slow" : "Success"}
                              />
                              {status === "down" && (
                                <div className="uptime-label">{describeError(r)}</div>
                              )}
                            </td>
                            <td>
                              <span className={`badge code ${status === "down" ? "badge-down" : "badge-neutral"}`}>
                                {r.status_code ?? "—"}
                              </span>
                            </td>
                            <td>
                              <b>{status === "down" && r.status_code === null ? "—" : formatMs(r.response_time_ms)}</b>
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
                    Showing {(current - 1) * PAGE_SIZE + 1}–
                    {Math.min(current * PAGE_SIZE, filtered.length)} of{" "}
                    {filtered.length.toLocaleString("ru-RU")} checks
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
    </div>
  );
}

export default History;
