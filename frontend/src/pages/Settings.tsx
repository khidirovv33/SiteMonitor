import { useCallback, useEffect, useState } from "react";
import { Activity, BellRing, Check, Moon, Palette, Sun } from "lucide-react";

import { settingsService, type UserSettings } from "../services/settingsService";
import {
  ErrorBanner,
  SkeletonRows,
  Toast,
  type ToastData,
} from "../components/ui";
import { useTheme } from "../utils/session";

type Section = "monitoring" | "appearance";

const INTERVALS = [
  { value: 1, label: "1 min", note: "Fastest" },
  { value: 5, label: "5 min", note: "Recommended" },
  { value: 15, label: "15 min" },
  { value: 30, label: "30 min" },
  { value: 60, label: "1 hour" },
];

function Settings() {
  const { theme, setTheme } = useTheme();

  const [section, setSection] = useState<Section>("monitoring");
  const [settings, setSettings] = useState<UserSettings | null>(null);
  const [saved, setSaved] = useState<UserSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [toast, setToast] = useState<ToastData | null>(null);
  const closeToast = useCallback(() => setToast(null), []);

  useEffect(() => {
    settingsService
      .get()
      .then((data) => {
        setSettings(data);
        setSaved(data);
      })
      .catch((err) =>
        setError(err instanceof Error ? err.message : "Не удалось загрузить настройки"),
      )
      .finally(() => setLoading(false));
  }, []);

  function change<K extends keyof UserSettings>(field: K, value: UserSettings[K]) {
    setSettings((current) => (current ? { ...current, [field]: value } : current));
  }

  const dirty = JSON.stringify(settings) !== JSON.stringify(saved);

  async function handleSave() {
    if (!settings) return;
    setError("");
    setSaving(true);

    try {
      const updated = await settingsService.update(settings);
      setSettings(updated);
      setSaved(updated);
      setToast({
        type: "success",
        title: "Settings saved",
        description: "New values apply to the next check.",
      });
    } catch (err) {
      setToast({
        type: "error",
        title: "Could not save settings",
        description: err instanceof Error ? err.message : undefined,
      });
    } finally {
      setSaving(false);
    }
  }

  // Если сохранённый интервал не входит в список — показываем и его.
  const intervals =
    settings && !INTERVALS.some((i) => i.value === settings.check_interval_minutes)
      ? [
          ...INTERVALS,
          { value: settings.check_interval_minutes, label: `${settings.check_interval_minutes} min`, note: "Current" },
        ].sort((a, b) => a.value - b.value)
      : INTERVALS;

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>Settings</h1>
          <p>Configure your monitoring preferences.</p>
        </div>
      </div>

      <div className="settings-layout">
        <nav className="settings-nav">
          <button
            className={section === "monitoring" ? "active" : ""}
            onClick={() => setSection("monitoring")}
          >
            <Activity size={18} />
            Monitoring
          </button>
          <button
            className={section === "appearance" ? "active" : ""}
            onClick={() => setSection("appearance")}
          >
            <Palette size={18} />
            Appearance
          </button>
        </nav>

        <div className="card">
          {section === "appearance" ? (
            <div className="settings-section" style={{ borderBottom: 0 }}>
              <h3>Theme</h3>
              <p>Choose how SiteMonitor looks on this device.</p>
              <div className="option-grid two">
                <button
                  className={`option option-with-icon ${theme === "light" ? "active" : ""}`}
                  onClick={() => setTheme("light")}
                >
                  <Sun size={16} /> Light
                </button>
                <button
                  className={`option option-with-icon ${theme === "dark" ? "active" : ""}`}
                  onClick={() => setTheme("dark")}
                >
                  <Moon size={16} /> Dark
                </button>
              </div>
            </div>
          ) : loading ? (
            <SkeletonRows rows={4} />
          ) : !settings ? (
            <div className="settings-section" style={{ borderBottom: 0 }}>
              <ErrorBanner message={error || "Settings are not available"} />
            </div>
          ) : (
            <>
              <div className="settings-section">
                <h3>Check interval</h3>
                <p>How often websites should be checked.</p>
                <div className="option-grid">
                  {intervals.map((option) => (
                    <button
                      key={option.value}
                      className={`option ${settings.check_interval_minutes === option.value ? "active" : ""}`}
                      onClick={() => change("check_interval_minutes", option.value)}
                    >
                      {option.label}
                      {option.note && <small>{option.note}</small>}
                    </button>
                  ))}
                </div>
              </div>

              <div className="settings-section">
                <h3>Request timeout</h3>
                <p>Maximum time to wait for a website response.</p>
                <div className="range-row">
                  <input
                    type="range"
                    min={1}
                    max={60}
                    value={settings.request_timeout_seconds}
                    onChange={(event) =>
                      change("request_timeout_seconds", Number(event.target.value))
                    }
                    aria-label="Request timeout in seconds"
                  />
                  <b>{settings.request_timeout_seconds} s</b>
                </div>
              </div>

              <div className="settings-section">
                <h3>Notifications</h3>
                <p>Alerts when a website goes down.</p>
                <label className="toggle-row">
                  <span className="toggle-label">
                    <span className="icon-tile blue">
                      <BellRing size={18} />
                    </span>
                    <span>
                      <b>Downtime notifications</b>
                      <small>Create a notification when a check fails</small>
                    </span>
                  </span>
                  <input
                    type="checkbox"
                    className="switch"
                    checked={settings.notifications_enabled}
                    onChange={(event) => change("notifications_enabled", event.target.checked)}
                  />
                </label>
              </div>

              <div className="settings-footer">
                <button
                  className="btn btn-secondary"
                  onClick={() => setSettings(saved)}
                  disabled={!dirty || saving}
                >
                  Cancel
                </button>
                <button
                  className="btn btn-primary"
                  onClick={handleSave}
                  disabled={!dirty || saving}
                >
                  <Check size={16} />
                  {saving ? "Saving..." : "Save settings"}
                </button>
              </div>
            </>
          )}
        </div>
      </div>

      <Toast toast={toast} onClose={closeToast} />
    </div>
  );
}

export default Settings;
