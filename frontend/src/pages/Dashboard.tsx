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
import { checkResultService } from "../services/checkResultService";
import type { Site } from "../types/site";
import type { CheckResult } from "../types/checkResult";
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
  buildIncidents,
  formatDuration,
  formatPercent,
  getStatus,
  groupBySite,
  incidentDuration,
  isSuccessful,
  uptimePercent,
} from "../utils/monitoring";
import { usePolling } from "../utils/usePolling";
import { getDisplayName } from "../utils/session";

type Range = "24h" | "7d" | "30d";

const HOUR = 60 * 60 * 1000;
const DAY = 24 * HOUR;

const RANGES: Record<Range, { span: number; bucket: number }> = {
  "24h": { span: DAY, bucket: HOUR },
  "7d": { span: 7 * DAY, bucket: 6 * HOUR },
  "30d": { span: 30 * DAY, bucket: DAY },
};

function inWindow(results: CheckResult[], from: number, to: number) {
  return results.filter((r) => {
    const t = new Date(r.checked_at).getTime();
    return t >= from && t < to;
  });
}

function average(values: number[]): number | null {
  if (values.length === 0) return null;
  return Math.round(values.reduce((sum, v) => sum + v, 0) / values.length);
}

function avgResponse(results: CheckResult[]) {
  return average(results.filter(isSuccessful).map((r) => r.response_time_ms));
}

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

  const [sites, setSites] = useState<Site[]>([]);
  const [results, setResults] = useState<CheckResult[]>([]);
  const [loading, setLoading] = useState(true);
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState("");
  const [range, setRange] = useState<Range>("24h");
  const [toast, setToast] = useState<ToastData | null>(null);
  const [now, setNow] = useState(() => Date.now());
  const closeToast = useCallback(() => setToast(null), []);

  // Состояние меняется только в колбэках промиса, после ответа API.
  const load = useCallback(
    () =>
      Promise.all([siteService.getAll(), checkResultService.getAll()])
        .then(([sitesData, resultsData]) => {
          setSites(sitesData ?? []);
          setResults(resultsData ?? []);
          setNow(Date.now());
          setError("");
        })
        .catch((err) =>
          setError(err instanceof Error ? err.message : "Failed to load dashboard data"),
        )
        .finally(() => setLoading(false)),
    [],
  );

  useEffect(() => {
    load();
  }, [load]);

  // Данные обновляются раз в минуту, пока вкладка открыта.
  usePolling(load);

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

  const bySite = useMemo(() => groupBySite(results), [results]);

  const rows = sites.map((site) => {
    const checks = bySite.get(site.id) ?? [];
    return { site, checks, latest: checks[0], status: getStatus(checks[0]) };
  });

  const operational = rows.filter((r) => r.status === "up" || r.status === "slow").length;
  const down = rows.filter((r) => r.status === "down");

  // Аптайм за 30 дней и сравнение с предыдущими 30 днями.
  const uptimeNow = uptimePercent(inWindow(results, now - 30 * DAY, now + 1));
  const uptimePrev = uptimePercent(inWindow(results, now - 60 * DAY, now - 30 * DAY));

  // Среднее время ответа за 24 часа и сравнение с предыдущими сутками.
  const responseNow = avgResponse(inWindow(results, now - DAY, now + 1));
  const responsePrev = avgResponse(inWindow(results, now - 2 * DAY, now - DAY));

  const activeIncidents = buildIncidents(results).filter((i) => i.end === null);
  const longest = activeIncidents.sort((a, b) => incidentDuration(b) - incidentDuration(a))[0];

  // Точки графика: среднее время успешных проверок в каждом интервале.
  const chartData: ChartPoint[] = useMemo(() => {
    const { span, bucket } = RANGES[range];
    const start = Math.floor((now - span) / bucket) * bucket;
    const points: ChartPoint[] = [];

    for (let t = start; t <= now; t += bucket) {
      points.push({ time: t, response: avgResponse(inWindow(results, t, t + bucket)) });
    }
    return points;
  }, [results, range, now]);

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
                  {(Object.keys(RANGES) as Range[]).map((key) => (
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
