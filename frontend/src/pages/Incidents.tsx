import { useCallback, useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  Check,
  ChevronDown,
  ChevronUp,
  Clock,
  ExternalLink,
  RefreshCw,
  ShieldCheck,
  Zap,
} from "lucide-react";

import { checkResultService } from "../services/checkResultService";
import { siteService } from "../services/siteService";
import type { CheckResult } from "../types/checkResult";
import {
  EmptyState,
  ErrorBanner,
  SkeletonRows,
  Toast,
  type ToastData,
} from "../components/ui";
import {
  buildIncidents,
  describeError,
  formatDuration,
  incidentDuration,
  type Incident,
} from "../utils/monitoring";
import { usePolling } from "../utils/usePolling";

type Tab = "active" | "resolved" | "all";

const DAY = 24 * 60 * 60 * 1000;

function formatWhen(date: string) {
  const d = new Date(date);
  const today = new Date();
  const yesterday = new Date(Date.now() - DAY);
  const time = d.toLocaleTimeString("ru-RU", { hour: "2-digit", minute: "2-digit" });

  if (d.toDateString() === today.toDateString()) return `Today ${time}`;
  if (d.toDateString() === yesterday.toDateString()) return `Yesterday ${time}`;
  return `${d.toLocaleDateString("ru-RU", { day: "2-digit", month: "2-digit" })}, ${time}`;
}

function Incidents() {
  const [results, setResults] = useState<CheckResult[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [tab, setTab] = useState<Tab>("active");
  const [expanded, setExpanded] = useState<string | null>(null);
  const [checkingSite, setCheckingSite] = useState<number | null>(null);
  const [toast, setToast] = useState<ToastData | null>(null);
  const closeToast = useCallback(() => setToast(null), []);

  const [now, setNow] = useState(() => Date.now());

  // Состояние меняется только в колбэках промиса, после ответа API.
  const load = useCallback(
    () =>
      checkResultService
        .getAll()
        .then((data) => {
          setResults(data ?? []);
          setNow(Date.now());
          setError("");
        })
        .catch((err) =>
          setError(err instanceof Error ? err.message : "Could not load incidents."),
        )
        .finally(() => setLoading(false)),
    [],
  );

  useEffect(() => {
    load();
  }, [load]);

  // Данные обновляются раз в минуту, пока вкладка открыта.
  usePolling(load);

  const incidents = useMemo(() => buildIncidents(results), [results]);
  const active = incidents.filter((i) => i.end === null);
  const resolved = incidents.filter((i) => i.end !== null);

  // Статистика за последние 30 дней.
  const last30 = incidents.filter((i) => new Date(i.start).getTime() >= now - 30 * DAY);
  const prev30 = incidents.filter((i) => {
    const t = new Date(i.start).getTime();
    return t >= now - 60 * DAY && t < now - 30 * DAY;
  });
  const resolved30 = last30.filter((i) => i.end !== null);
  const mttr =
    resolved30.length > 0
      ? resolved30.reduce((sum, i) => sum + incidentDuration(i), 0) / resolved30.length
      : null;
  const downtime = last30.reduce((sum, i) => sum + incidentDuration(i), 0);
  const diff = last30.length - prev30.length;

  const shown = tab === "active" ? active : tab === "resolved" ? resolved : incidents;

  async function recheck(incident: Incident) {
    setCheckingSite(incident.siteId);
    try {
      await siteService.check(incident.siteId);
      await load();
      setToast({ type: "success", title: "Check finished", description: incident.siteName });
    } catch (err) {
      setToast({
        type: "error",
        title: "Check failed",
        description: err instanceof Error ? err.message : undefined,
      });
    } finally {
      setCheckingSite(null);
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>Incidents</h1>
          <p>Monitor and manage website incidents.</p>
        </div>

        <div className="segmented">
          <button className={tab === "active" ? "active" : ""} onClick={() => setTab("active")}>
            Active · {active.length}
          </button>
          <button className={tab === "resolved" ? "active" : ""} onClick={() => setTab("resolved")}>
            Resolved · {resolved.length}
          </button>
          <button className={tab === "all" ? "active" : ""} onClick={() => setTab("all")}>
            All
          </button>
        </div>
      </div>

      {error && <ErrorBanner message={error} />}

      {/* Если данные не загрузились, показываем только ошибку. */}
      {!loading && !(error && results.length === 0) && (
        <div className="stats-grid three">
          <div className="card stat-card">
            <div className="stat-top">
              Incidents (30 days)
              <div className="icon-tile red">
                <AlertTriangle size={18} />
              </div>
            </div>
            <div className="stat-value">{last30.length}</div>
            <div className="stat-note">
              {diff === 0 ? (
                "Same as previous period"
              ) : (
                <>
                  <b className={diff < 0 ? "text-up" : "text-down"}>
                    {diff < 0 ? "▼" : "▲"} {Math.abs(diff)}
                  </b>{" "}
                  vs previous period
                </>
              )}
            </div>
          </div>

          <div className="card stat-card">
            <div className="stat-top">
              Mean time to recovery
              <div className="icon-tile purple">
                <Clock size={18} />
              </div>
            </div>
            <div className="stat-value">{mttr === null ? "—" : formatDuration(mttr)}</div>
            <div className="stat-note">Average downtime per resolved incident</div>
          </div>

          <div className="card stat-card">
            <div className="stat-top">
              Total downtime
              <div className="icon-tile blue">
                <Zap size={18} />
              </div>
            </div>
            <div className="stat-value">{downtime === 0 ? "0 min" : formatDuration(downtime)}</div>
            <div className="stat-note">Across all websites, last 30 days</div>
          </div>
        </div>
      )}

      {!(error && results.length === 0) && (
      <div className="card">
        <div className="card-header">
          <div>
            <h3>Timeline</h3>
            <p>Latest incidents first</p>
          </div>
        </div>

        {loading ? (
          <SkeletonRows rows={4} />
        ) : shown.length === 0 ? (
          <EmptyState
            icon={<ShieldCheck size={26} />}
            title={tab === "resolved" ? "No resolved incidents" : "No active incidents"}
            description={
              tab === "resolved"
                ? "Incidents that recover will be listed here."
                : "All monitored websites are operational."
            }
          />
        ) : (
          <div className="timeline">
            {shown.map((incident) => {
              const isActive = incident.end === null;
              const isOpen = expanded === incident.key;

              return (
                <div className="incident" key={incident.key}>
                  <div className="incident-rail">
                    <div className={`icon-tile ${isActive ? "red" : "green"}`}>
                      {isActive ? <AlertTriangle size={18} /> : <Check size={18} />}
                    </div>
                  </div>

                  <div className="incident-body">
                    <div className="incident-head">
                      <span className="incident-title">
                        {incident.siteName}: {describeError(incident.lastError)}
                      </span>

                      {isActive ? (
                        <span className="badge badge-down">
                          <span className="dot dot-down" />
                          Ongoing · {formatDuration(incidentDuration(incident))}
                        </span>
                      ) : (
                        <span className="badge badge-up">Resolved</span>
                      )}

                      {isActive && (
                        <div className="header-actions">
                          <a
                            className="btn btn-secondary btn-sm"
                            href={incident.siteUrl}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            <ExternalLink size={14} />
                            Open site
                          </a>
                          <button
                            className="btn btn-primary btn-sm"
                            onClick={() => recheck(incident)}
                            disabled={checkingSite !== null}
                          >
                            <RefreshCw
                              size={14}
                              className={checkingSite === incident.siteId ? "spin" : ""}
                            />
                            Check again
                          </button>
                        </div>
                      )}
                    </div>

                    <div className="incident-meta">
                      <span>{incident.siteUrl}</span>
                      <span>
                        {formatWhen(incident.start)}
                        {incident.end && ` → ${formatWhen(incident.end)}`}
                      </span>
                      {!isActive && (
                        <span>Duration {formatDuration(incidentDuration(incident))}</span>
                      )}
                      <span>
                        {incident.failedChecks} failed check
                        {incident.failedChecks === 1 ? "" : "s"}
                      </span>
                      <button
                        className="link-button"
                        onClick={() => setExpanded(isOpen ? null : incident.key)}
                      >
                        {isOpen ? "Hide details" : "Technical details"}
                        {isOpen ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
                      </button>
                    </div>

                    {isOpen && (
                      <div className="incident-error code">
                        {incident.lastError.status_code !== null &&
                          `HTTP ${incident.lastError.status_code} — `}
                        {incident.lastError.error_message || "No additional error details."}
                      </div>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
      )}

      <Toast toast={toast} onClose={closeToast} />
    </div>
  );
}

export default Incidents;
