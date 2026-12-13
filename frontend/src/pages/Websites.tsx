import { useCallback, useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import {
  Globe,
  Plus,
  Trash2,
  Pencil,
  RefreshCw,
  Search,
  CheckCircle2,
  XCircle,
  Loader2,
} from "lucide-react";

import { siteService } from "../services/siteService";
import { checkResultService } from "../services/checkResultService";
import type { Site } from "../types/site";
import type { CheckResult } from "../types/checkResult";
import {
  EmptyState,
  ErrorBanner,
  Modal,
  SiteAvatar,
  SkeletonRows,
  StatusBadge,
  StatusDot,
  Toast,
  UptimeBar,
  type ToastData,
} from "../components/ui";
import {
  formatPercent,
  getStatus,
  groupBySite,
  timeAgo,
  uptimePercent,
  type SiteStatus,
} from "../utils/monitoring";
import { usePolling } from "../utils/usePolling";

type Filter = "all" | "up" | "slow" | "down";

type Probe =
  | { state: "idle" }
  | { state: "loading" }
  | { state: "ok"; status: number; ms: number }
  | { state: "error" };

type ProbeResult =
  | { url: string; ok: true; status: number; ms: number }
  | { url: string; ok: false };

function normalizeUrl(value: string) {
  const trimmed = value.trim();
  if (!trimmed) return "";
  return /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`;
}

function SiteFormModal({
  site,
  onClose,
  onSaved,
}: {
  site: Site | null;
  onClose: () => void;
  onSaved: (site: Site, isNew: boolean) => void;
}) {
  const [name, setName] = useState(site?.name ?? "");
  const [url, setUrl] = useState(site?.url ?? "");
  const [probeResult, setProbeResult] = useState<ProbeResult | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const target = normalizeUrl(url);
  const needsProbe = Boolean(target) && target !== site?.url;

  // Что показать под полем: результат относится только к текущему адресу.
  const probe: Probe = !needsProbe
    ? { state: "idle" }
    : probeResult?.url !== target
      ? { state: "loading" }
      : probeResult.ok
        ? { state: "ok", status: probeResult.status, ms: probeResult.ms }
        : { state: "error" };

  // Проверяем доступность URL, когда пользователь перестал печатать.
  useEffect(() => {
    if (!needsProbe) return;
    let cancelled = false;

    const timer = window.setTimeout(() => {
      siteService
        .probe(target)
        .then((r) => {
          if (!cancelled)
            setProbeResult({ url: target, ok: true, status: r.status, ms: r.duration_ms });
        })
        .catch(() => {
          if (!cancelled) setProbeResult({ url: target, ok: false });
        });
    }, 700);

    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [target, needsProbe]);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSaving(true);

    try {
      const payload = { name: name.trim(), url: normalizeUrl(url) };
      const saved = site
        ? await siteService.update(site.id, payload)
        : await siteService.create(payload);
      onSaved(saved, !site);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save the website.");
      setSaving(false);
    }
  }

  return (
    <Modal
      title={site ? "Edit website" : "Add website"}
      description={
        site ? "Update the name or address." : "We'll start checking it right away."
      }
      onClose={onClose}
      footer={
        <>
          <button className="btn btn-secondary" type="button" onClick={onClose}>
            Cancel
          </button>
          <button className="btn btn-primary" type="submit" form="site-form" disabled={saving}>
            {site ? <CheckCircle2 size={16} /> : <Plus size={16} />}
            {saving ? "Saving..." : site ? "Save changes" : "Add website"}
          </button>
        </>
      }
    >
      <form id="site-form" onSubmit={handleSubmit}>
        <div className="form-group">
          <label htmlFor="site-name">Name</label>
          <input
            id="site-name"
            className="input"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="My Portfolio"
            autoFocus
            required
          />
        </div>

        <div className="form-group">
          <label htmlFor="site-url">URL</label>
          <input
            id="site-url"
            className="input"
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            placeholder="https://example.com"
            required
          />

          {probe.state === "loading" && (
            <div className="hint">
              <Loader2 size={14} className="spin" /> Checking address...
            </div>
          )}
          {probe.state === "ok" && (
            <div className={`hint ${probe.status < 400 ? "hint-ok" : "hint-error"}`}>
              {probe.status < 400 ? <CheckCircle2 size={14} /> : <XCircle size={14} />}
              Site responded · {probe.status} · {probe.ms} ms
            </div>
          )}
          {probe.state === "error" && (
            <div className="hint hint-error">
              <XCircle size={14} /> Not reachable right now — you can still add it.
            </div>
          )}
          {probe.state === "idle" && (
            <div className="hint">https:// is added automatically if you leave it out.</div>
          )}
        </div>

        {error && <ErrorBanner message={error} />}
      </form>
    </Modal>
  );
}

function Websites() {
  const [searchParams, setSearchParams] = useSearchParams();

  const [sites, setSites] = useState<Site[]>([]);
  const [results, setResults] = useState<CheckResult[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<Filter>("all");

  const [editing, setEditing] = useState<Site | null>(null);
  const [formOpen, setFormOpen] = useState(searchParams.get("add") === "1");
  const [deleting, setDeleting] = useState<Site | null>(null);
  const [checkingId, setCheckingId] = useState<number | null>(null);

  const [toast, setToast] = useState<ToastData | null>(null);
  const closeToast = useCallback(() => setToast(null), []);

  // Состояние меняется только в колбэках промиса, после ответа API.
  const load = useCallback(
    () =>
      Promise.all([siteService.getAll(), checkResultService.getAll()])
        .then(([sitesData, resultsData]) => {
          setSites(sitesData ?? []);
          setResults(resultsData ?? []);
          setError("");
        })
        .catch((err) =>
          setError(err instanceof Error ? err.message : "Could not load websites."),
        )
        .finally(() => setLoading(false)),
    [],
  );

  useEffect(() => {
    load();
  }, [load]);

  // Данные обновляются раз в минуту, пока вкладка открыта.
  usePolling(load);

  const bySite = useMemo(() => groupBySite(results), [results]);

  const rows = sites.map((site) => {
    const checks = bySite.get(site.id) ?? [];
    return { site, checks, latest: checks[0], status: getStatus(checks[0]) };
  });

  const counts: Record<Filter, number> = {
    all: rows.length,
    up: rows.filter((r) => r.status === "up").length,
    slow: rows.filter((r) => r.status === "slow").length,
    down: rows.filter((r) => r.status === "down").length,
  };

  const q = query.trim().toLowerCase();
  const visible = rows.filter(
    (r) =>
      (filter === "all" || r.status === filter) &&
      (!q || r.site.name.toLowerCase().includes(q) || r.site.url.toLowerCase().includes(q)),
  );

  function openAdd() {
    setEditing(null);
    setFormOpen(true);
  }

  function closeForm() {
    setFormOpen(false);
    setEditing(null);
    if (searchParams.has("add")) setSearchParams({}, { replace: true });
  }

  async function handleSaved(site: Site, isNew: boolean) {
    closeForm();
    setToast({
      type: "success",
      title: isNew ? "Website added" : "Website updated",
      description: isNew ? `${site.name} will be checked shortly.` : site.name,
    });
    await load();
  }

  async function confirmDelete() {
    if (!deleting) return;
    const target = deleting;
    setDeleting(null);

    try {
      await siteService.delete(target.id);
      setSites((current) => current.filter((s) => s.id !== target.id));
      setToast({ type: "success", title: "Website deleted", description: target.name });
    } catch (err) {
      setToast({
        type: "error",
        title: "Could not delete website",
        description: err instanceof Error ? err.message : undefined,
      });
    }
  }

  async function checkNow(site: Site) {
    setCheckingId(site.id);
    try {
      await siteService.check(site.id);
      await load();
    } catch (err) {
      setToast({
        type: "error",
        title: "Check failed",
        description: err instanceof Error ? err.message : undefined,
      });
    } finally {
      setCheckingId(null);
    }
  }

  const filters: { key: Filter; label: string; status?: SiteStatus }[] = [
    { key: "all", label: "All" },
    { key: "up", label: "Operational", status: "up" },
    { key: "slow", label: "Degraded", status: "slow" },
    { key: "down", label: "Down", status: "down" },
  ];

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>My Websites</h1>
          <p>Manage and monitor all your websites.</p>
        </div>

        <div className="header-actions">
          <label className="search-input">
            <Search size={16} />
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Search websites..."
            />
          </label>
          <button className="btn btn-primary" onClick={openAdd}>
            <Plus size={16} />
            Add Website
          </button>
        </div>
      </div>

      {error && <ErrorBanner message={error} />}

      {/* Если данные не загрузились, показываем только ошибку. */}
      {!(error && sites.length === 0) && (
      <div className="card">
        {loading ? (
          <SkeletonRows rows={5} />
        ) : sites.length === 0 ? (
          <EmptyState
            icon={<Globe size={26} />}
            title="Your websites will appear here"
            description="Add your first website to start monitoring its uptime and response time."
            action={
              <button className="btn btn-primary" onClick={openAdd}>
                <Plus size={16} />
                Add your first website
              </button>
            }
          />
        ) : (
          <>
            <div className="toolbar">
              {filters.map((f) => (
                <button
                  key={f.key}
                  className={`chip ${filter === f.key ? "active" : ""}`}
                  onClick={() => setFilter(f.key)}
                >
                  {f.status && <StatusDot status={f.status} />}
                  {f.label} · {counts[f.key]}
                </button>
              ))}
            </div>

            {visible.length === 0 ? (
              <EmptyState
                icon={<Search size={26} />}
                title="Nothing found"
                description="No websites match the current search or filter."
              />
            ) : (
              <div className="table-wrap">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Website</th>
                      <th>Status</th>
                      <th>Uptime (last 36 checks)</th>
                      <th>Response</th>
                      <th>Last check</th>
                      <th className="align-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    {visible.map(({ site, checks, latest, status }) => (
                      <tr key={site.id}>
                        <td>
                          <div className="site-cell">
                            <SiteAvatar name={site.name} />
                            <div style={{ minWidth: 0 }}>
                              <div className="site-name">{site.name}</div>
                              <a
                                className="site-url"
                                href={site.url}
                                target="_blank"
                                rel="noopener noreferrer"
                              >
                                {site.url}
                              </a>
                            </div>
                          </div>
                        </td>
                        <td>
                          <StatusBadge status={status} />
                        </td>
                        <td>
                          <UptimeBar checks={checks} />
                          <div className="uptime-label">
                            {checks.length === 0
                              ? "No checks yet"
                              : `${formatPercent(uptimePercent(checks.slice(0, 36)))} uptime`}
                          </div>
                        </td>
                        <td>
                          <b className={status === "slow" ? "text-slow" : status === "down" ? "text-down" : ""}>
                            {!latest
                              ? "—"
                              : status === "down"
                                ? latest.status_code ?? "Error"
                                : `${latest.response_time_ms} ms`}
                          </b>
                        </td>
                        <td className="muted">
                          {latest ? timeAgo(latest.checked_at) : "Not checked yet"}
                        </td>
                        <td className="align-right">
                          <div className="row-actions">
                            <button
                              className={`icon-button ${checkingId === site.id ? "spinning" : ""}`}
                              title="Check now"
                              onClick={() => checkNow(site)}
                              disabled={checkingId !== null}
                            >
                              <RefreshCw size={16} />
                            </button>
                            <button
                              className="icon-button"
                              title="Edit website"
                              onClick={() => {
                                setEditing(site);
                                setFormOpen(true);
                              }}
                            >
                              <Pencil size={16} />
                            </button>
                            <button
                              className="icon-button danger"
                              title="Delete website"
                              onClick={() => setDeleting(site)}
                            >
                              <Trash2 size={16} />
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}
      </div>
      )}

      {formOpen && (
        <SiteFormModal
          key={editing?.id ?? "new"}
          site={editing}
          onClose={closeForm}
          onSaved={handleSaved}
        />
      )}

      {deleting && (
        <Modal
          title="Delete website?"
          description="The website will be removed from monitoring. This can't be undone."
          onClose={() => setDeleting(null)}
          width={440}
          footer={
            <>
              <button className="btn btn-secondary" onClick={() => setDeleting(null)}>
                Cancel
              </button>
              <button className="btn btn-danger" onClick={confirmDelete}>
                <Trash2 size={16} />
                Delete
              </button>
            </>
          }
        >
          <div className="site-cell">
            <SiteAvatar name={deleting.name} />
            <div>
              <div className="site-name">{deleting.name}</div>
              <span className="site-url">{deleting.url}</span>
            </div>
          </div>
        </Modal>
      )}

      <Toast toast={toast} onClose={closeToast} />
    </div>
  );
}

export default Websites;
