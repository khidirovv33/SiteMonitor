import { useCallback, useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  Globe,
  CheckCircle2,
  Clock,
  AlertTriangle,
  Plus,
  RefreshCw,
} from "lucide-react";
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";

import { siteService } from "../services/siteService";
import { statsService } from "../services/statsService";
import type { ChartRange, Overview, SiteWithChecks } from "../types/stats";
import {
  EmptyState,
  ErrorBanner,
  SkeletonRows,
  StatusDot,
  Toast,
  UptimeBar,
  type ToastData,
} from "../components/ui";
import {
  formatDuration,
  formatPercent,
  getStatus,
  incidentDuration,
  uptimePercent,
  type Incident,
} from "../utils/monitoring";
import { usePolling } from "../utils/usePolling";
import { getDisplayName } from "../utils/session";

type Range = ChartRange;

const RANGE_LABELS: Range[] = ["24h", "7d", "30d"];

interface ChartPoint {
  time: number;
  response: number | null;
}

function ChartTooltip({
  active,
  payload,
  range,
}: {
  active?: boolean;
  payload?: { payload: ChartPoint }[];
  range: Range;
}) {
  if (!active || !payload?.length) return null;
  const point = payload[0].payload;
  if (point.response === null) return null;

  return (
    <div className="chart-tooltip">
      <span>{formatTick(point.time, range, true)}</span>
      <strong>{point.response} ms</strong>
    </div>
  );
}

function formatTick(time: number, range: Range, full = false) {
  const date = new Date(time);
  if (range === "24h") {
    return date.toLocaleTimeString("ru-RU", { hour: "2-digit", minute: "2-digit" });
  }
  return date.toLocaleString("ru-RU", {
    day: "2-digit",
    month: "2-digit",
    ...(full || range === "7d" ? { hour: "2-digit", minute: "2-digit" } : {}),
  });
}

function Dashboard() {
  const navigate = useNavigate();

  const [statuses, setStatuses] = useState<SiteWithChecks[]>([]);
  const [overview, setOverview] = useState<Overview | null>(null);
  const [activeIncidents, setActiveIncidents] = useState<Incident[]>([]);
  const [loading, setLoading] = useState(true);
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState("");
  const [range, setRange] = useState<Range>("24h");
  const [toast, setToast] = useState<ToastData | null>(null);
  const closeToast = useCallback(() => setToast(null), []);

  // Сводки считает сервер: последние 26 проверок каждого сайта,
  // аптайм, средний ответ, точки графика и текущие инциденты.
  const load = useCallback(
    () =>
      Promise.all([
        statsService.sites(26),
        statsService.overview(range),
        statsService.incidents({ activeOnly: true }),
      ])
        .then(([sitesData, overviewData, incidentsData]) => {
          setStatuses(sitesData ?? []);
          setOverview(overviewData);
          setActiveIncidents(incidentsData);
          setError("");
        })
        .catch((err) =>
          setError(err instanceof Error ? err.message : "Failed to load dashboard data"),
        )
        .finally(() => setLoading(false)),
    [range],
  );

  useEffect(() => {
    load();
  }, [load]);

  // Данные обновляются раз в минуту, пока вкладка открыта.
  usePolling(load);

  const sites = statuses.map((s) => s.site);

  async function checkAll() {
    setChecking(true);
    const outcomes = await Promise.allSettled(sites.map((s) => siteService.check(s.id)));
    await load();
    setChecking(false);

    const failed = outcomes.filter((o) => o.status === "rejected").length;
    setToast(
      failed
        ? { type: "error", title: "Some checks failed to run", description: `${failed} of ${sites.length} requests returned an error.` }
        : { type: "success", title: "All websites checked", description: `${sites.length} fresh results saved.` },
    );
  }

  const rows = statuses.map(({ site, recent }) => ({
    site,
    checks: recent,
    latest: recent[0],
    status: getStatus(recent[0]),
  }));

  const operational = rows.filter((r) => r.status === "up" || r.status === "slow").length;
  const down = rows.filter((r) => r.status === "down");

  // Аптайм за 30 дней и средний ответ за сутки — со сравнением с прошлым периодом.
  const uptimeNow = overview?.uptime.current ?? null;
  const uptimePrev = overview?.uptime.previous ?? null;
  const responseNow = overview?.response.current ?? null;
  const responsePrev = overview?.response.previous ?? null;

  const longest = [...activeIncidents].sort(
    (a, b) => incidentDuration(b) - incidentDuration(a),
  )[0];

  const chartData: ChartPoint[] = useMemo(
    () =>
      (overview?.chart ?? []).map((p) => ({
        time: new Date(p.time).getTime(),
        response: p.avg_response_ms,
      })),
    [overview],
  );

  const hasChartData = chartData.some((p) => p.response !== null);
  const name = getDisplayName();

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>Dashboard</h1>
          <p>
            Welcome back{name ? `, ${name}` : ""}. Here's what's happening with
            your websites.
          </p>
        </div>

        <div className="header-actions">
          <button
            className="btn btn-secondary"
            onClick={checkAll}
            disabled={checking || sites.length === 0}
          >
            <RefreshCw size={16} className={checking ? "spin" : ""} />
            {checking ? "Checking..." : "Check now"}
          </button>
          <button className="btn btn-primary" onClick={() => navigate("/websites?add=1")}>
            <Plus size={16} />
            Add Website
          </button>
        </div>
      </div>

      {error && <ErrorBanner message={error} />}

      {loading ? (
        <div className="card">
          <SkeletonRows rows={6} />
        </div>
      ) : sites.length === 0 && error ? null : sites.length === 0 ? (
        <div className="card">
          <EmptyState
            icon={<Globe size={26} />}
            title="No websites yet"
            description="Add your first website and SiteMonitor will start checking it automatically."
            action={
              <button className="btn btn-primary" onClick={() => navigate("/websites?add=1")}>
                <Plus size={16} />
                Add your first website
              </button>
            }
          />
        </div>
      ) : (
        <>
          <div className="stats-grid">
            <div className="card stat-card">
              <div className="stat-top">
                Monitored Websites
                <div className="icon-tile blue">
                  <Globe size={18} />
                </div>
              </div>
              <div className="stat-value">{sites.length}</div>
              <div className="stat-note">
                <b className="text-up">{operational}</b> responding right now
              </div>
            </div>

            <div className="card stat-card">
              <div className="stat-top">
                Uptime (30 days)
                <div className="icon-tile green">
                  <CheckCircle2 size={18} />
                </div>
              </div>
              <div className="stat-value">{formatPercent(uptimeNow)}</div>
              <div className="stat-note">
                {uptimeNow !== null && uptimePrev !== null ? (
                  <>
                    <b className={uptimeNow >= uptimePrev ? "text-up" : "text-down"}>
                      {uptimeNow >= uptimePrev ? "▲" : "▼"}{" "}
                      {Math.abs(uptimeNow - uptimePrev).toFixed(2)}%
                    </b>{" "}
                    vs previous 30 days
                  </>
                ) : (
                  "Share of successful checks"
                )}
              </div>
            </div>

            <div className="card stat-card">
              <div className="stat-top">
                Avg. Response (24h)
                <div className="icon-tile purple">
                  <Clock size={18} />
                </div>
              </div>
              <div className="stat-value">
                {responseNow ?? "—"}
                {responseNow !== null && <small>ms</small>}
              </div>
              <div className="stat-note">
                {responseNow !== null && responsePrev !== null ? (
                  <>
                    <b className={responseNow <= responsePrev ? "text-up" : "text-down"}>
                      {responseNow <= responsePrev ? "▼" : "▲"}{" "}
                      {Math.abs(responseNow - responsePrev)} ms
                    </b>{" "}
                    vs previous 24h
                  </>
                ) : (
                  "Across successful checks"
                )}
              </div>
            </div>

            <div className="card stat-card">
              <div className="stat-top">
                Active Incidents
                <div className="icon-tile red">
                  <AlertTriangle size={18} />
                </div>
              </div>
              <div className="stat-value">{down.length}</div>
              <div className="stat-note">
                {longest ? (
                  <>
                    <b className="text-down">{longest.siteName}</b> down for{" "}
                    {formatDuration(incidentDuration(longest))}
                  </>
                ) : (
                  "All websites are responding"
                )}
              </div>
            </div>
          </div>

          <div className="dashboard-grid">
            <section className="card">
              <div className="card-header">
                <div>
                  <h3>Response Time</h3>
                  <p>Average across all websites, milliseconds</p>
                </div>
                <div className="segmented">
                  {RANGE_LABELS.map((key) => (
                    <button
                      key={key}
                      className={range === key ? "active" : ""}
                      onClick={() => setRange(key)}
                    >
                      {key}
                    </button>
                  ))}
                </div>
              </div>

              <div className="chart-body">
                {hasChartData ? (
                  <ResponsiveContainer width="100%" height="100%">
                    <AreaChart data={chartData}>
                      <defs>
                        <linearGradient id="responseGradient" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="0%" stopColor="#3b82f6" stopOpacity={0.25} />
                          <stop offset="100%" stopColor="#3b82f6" stopOpacity={0} />
                        </linearGradient>
                      </defs>
                      <CartesianGrid strokeDasharray="4 4" vertical={false} stroke="var(--border)" />
                      <XAxis
                        dataKey="time"
                        type="number"
                        scale="time"
                        domain={["dataMin", "dataMax"]}
                        tickFormatter={(t: number) => formatTick(t, range)}
                        axisLine={false}
                        tickLine={false}
                        minTickGap={32}
                        tick={{ fill: "var(--faint)", fontSize: 11 }}
                      />
                      <YAxis
                        axisLine={false}
                        tickLine={false}
                        width={48}
                        tick={{ fill: "var(--faint)", fontSize: 11 }}
                      />
                      <Tooltip
                        content={<ChartTooltip range={range} />}
                        cursor={{ stroke: "var(--faint)", strokeDasharray: "3 3" }}
                      />
                      <Area
                        type="monotone"
                        dataKey="response"
                        stroke="#3b82f6"
                        strokeWidth={2.5}
                        fill="url(#responseGradient)"
                        connectNulls
                        activeDot={{ r: 5, fill: "var(--surface)", stroke: "#3b82f6", strokeWidth: 2.5 }}
                      />
                    </AreaChart>
                  </ResponsiveContainer>
                ) : (
                  <div className="chart-empty">No successful checks in this period</div>
                )}
              </div>
            </section>

            <section className="card">
              <div className="card-header">
                <div>
                  <h3>Websites status</h3>
                  <p>Last 26 checks</p>
                </div>
                <Link to="/websites" className="link-button">
                  View all
                </Link>
              </div>

              <div className="status-list">
                {rows.map(({ site, checks, latest, status }) => (
                  <div className="status-row" key={site.id}>
                    <StatusDot status={status} />
                    <div style={{ minWidth: 0 }}>
                      <div className="site-name">{site.name}</div>
                      <UptimeBar checks={checks} slots={26} compact />
                    </div>
                    <div className="status-meta">
                      {!latest
                        ? "No checks"
                        : status === "down"
                          ? <span className="text-down">Down</span>
                          : `${latest.response_time_ms} ms`}
                      <small>{formatPercent(uptimePercent(checks))}</small>
                    </div>
                  </div>
                ))}
              </div>
            </section>
          </div>
        </>
      )}

      <Toast toast={toast} onClose={closeToast} />
    </div>
  );
}

export default Dashboard;
