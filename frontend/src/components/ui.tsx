import { useEffect, type ReactNode } from "react";
import { CheckCircle2, X, XCircle } from "lucide-react";
import type { CheckResult } from "../types/checkResult";
import { getStatus, type SiteStatus } from "../utils/monitoring";

const STATUS_LABEL: Record<SiteStatus, string> = {
  up: "Operational",
  slow: "Degraded",
  down: "Down",
  unknown: "No data",
};

export function StatusDot({ status }: { status: SiteStatus }) {
  return <span className={`dot dot-${status}`} />;
}

export function StatusBadge({
  status,
  label,
}: {
  status: SiteStatus;
  label?: string;
}) {
  return (
    <span className={`badge badge-${status}`}>
      <StatusDot status={status} />
      {label ?? STATUS_LABEL[status]}
    </span>
  );
}

// Полоска последних проверок: старые слева, свежие справа.
export function UptimeBar({
  checks,
  slots = 36,
  compact = false,
}: {
  checks: CheckResult[];
  slots?: number;
  compact?: boolean;
}) {
  const recent = checks.slice(0, slots).reverse();
  const empty = slots - recent.length;

  return (
    <div className={`uptime-bar ${compact ? "compact" : ""}`}>
      {Array.from({ length: empty }, (_, i) => (
        <i key={`e${i}`} className="bar-empty" />
      ))}
      {recent.map((check) => (
        <i
          key={check.id}
          className={`bar-${getStatus(check)}`}
          title={`${new Date(check.checked_at).toLocaleString("ru-RU")} · ${
            check.status_code ?? "error"
          } · ${check.response_time_ms} ms`}
        />
      ))}
    </div>
  );
}

export function Modal({
  title,
  description,
  onClose,
  children,
  footer,
  width = 520,
}: {
  title: string;
  description?: string;
  onClose: () => void;
  children: ReactNode;
  footer?: ReactNode;
  width?: number;
}) {
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <div className="overlay" onMouseDown={onClose}>
      <div
        className="modal"
        style={{ width }}
        role="dialog"
        aria-modal="true"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <div className="modal-header">
          <div>
            <h3>{title}</h3>
            {description && <p>{description}</p>}
          </div>
          <button className="icon-button" onClick={onClose} title="Close">
            <X size={18} />
          </button>
        </div>
        <div className="modal-body">{children}</div>
        {footer && <div className="modal-footer">{footer}</div>}
      </div>
    </div>
  );
}

export interface ToastData {
  type: "success" | "error";
  title: string;
  description?: string;
}

export function Toast({
  toast,
  onClose,
}: {
  toast: ToastData | null;
  onClose: () => void;
}) {
  useEffect(() => {
    if (!toast) return;
    const timer = window.setTimeout(onClose, 4000);
    return () => window.clearTimeout(timer);
  }, [toast, onClose]);

  if (!toast) return null;

  const Icon = toast.type === "success" ? CheckCircle2 : XCircle;

  return (
    <div className={`toast toast-${toast.type}`} role="status">
      <div className={`icon-tile ${toast.type === "success" ? "green" : "red"}`}>
        <Icon size={18} />
      </div>
      <div>
        <div className="toast-title">{toast.title}</div>
        {toast.description && (
          <div className="toast-description">{toast.description}</div>
        )}
      </div>
      <button className="icon-button" onClick={onClose} title="Close">
        <X size={16} />
      </button>
    </div>
  );
}

export function EmptyState({
  icon,
  title,
  description,
  action,
}: {
  icon: ReactNode;
  title: string;
  description: string;
  action?: ReactNode;
}) {
  return (
    <div className="empty-state">
      <div className="empty-icon">{icon}</div>
      <h3>{title}</h3>
      <p>{description}</p>
      {action}
    </div>
  );
}

export function ErrorBanner({ message }: { message: string }) {
  return <div className="error-banner">{message}</div>;
}

export function SkeletonRows({ rows = 5 }: { rows?: number }) {
  return (
    <div className="skeleton-list">
      {Array.from({ length: rows }, (_, i) => (
        <div className="skeleton-row" key={i}>
          <span className="skeleton" style={{ width: 34, height: 34 }} />
          <span className="skeleton" style={{ width: "22%" }} />
          <span className="skeleton" style={{ width: "14%" }} />
          <span className="skeleton" style={{ width: "30%" }} />
        </div>
      ))}
    </div>
  );
}

export function SiteAvatar({ name }: { name: string }) {
  return <div className="site-avatar">{name.trim().charAt(0).toUpperCase()}</div>;
}
