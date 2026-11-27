import { useEffect, useState } from "react";
import { Save, Settings as SettingsIcon } from "lucide-react";
import {
  settingsService,
  type UserSettings,
} from "../services/settingsService";

function Settings() {
  const [settings, setSettings] = useState<UserSettings>({
    check_interval_minutes: 5,
    request_timeout_seconds: 10,
    notifications_enabled: true,
  });

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  useEffect(() => {
    async function loadSettings() {
      try {
        const data = await settingsService.get();
        setSettings(data);
      } catch (err) {
        setError(
          err instanceof Error
            ? err.message
            : "Не удалось загрузить настройки",
        );
      } finally {
        setLoading(false);
      }
    }

    void loadSettings();
  }, []);

  function handleChange<K extends keyof UserSettings>(
    field: K,
    value: UserSettings[K],
  ) {
    setSettings((current) => ({
      ...current,
      [field]: value,
    }));
  }

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess("");
    setSaving(true);

    try {
      const updated = await settingsService.update(settings);
      setSettings(updated);
      setSuccess("Настройки успешно сохранены");
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Не удалось сохранить настройки",
      );
    } finally {
      setSaving(false);
    }
  }

  if (loading) {
    return <div className="dashboard">Loading settings...</div>;
  }

  return (
    <div className="dashboard">
      <div className="page-header">
        <div>
          <h1>Settings</h1>
          <p>Configure your monitoring preferences.</p>
        </div>
      </div>

      <form className="settings-form" onSubmit={handleSubmit}>
        <div className="dashboard-panel">
          <div className="panel-header">
            <h3>
              <SettingsIcon size={18} /> Monitoring settings
            </h3>
          </div>

          <div className="form-group">
            <label htmlFor="interval">
              Check interval (minutes)
            </label>
            <input
              id="interval"
              type="number"
              min="1"
              max="60"
              value={settings.check_interval_minutes}
              onChange={(event) =>
                handleChange(
                  "check_interval_minutes",
                  Number(event.target.value),
                )
              }
              required
            />
            <span className="settings-hint">
              How often websites should be checked.
            </span>
          </div>

          <div className="form-group">
            <label htmlFor="timeout">
              Request timeout (seconds)
            </label>
            <input
              id="timeout"
              type="number"
              min="1"
              max="60"
              value={settings.request_timeout_seconds}
              onChange={(event) =>
                handleChange(
                  "request_timeout_seconds",
                  Number(event.target.value),
                )
              }
              required
            />
            <span className="settings-hint">
              Maximum time to wait for a website response.
            </span>
          </div>

          <div className="settings-toggle">
            <div>
              <strong>Notifications</strong>
              <p>Enable or disable notifications.</p>
            </div>

            <input
              type="checkbox"
              checked={settings.notifications_enabled}
              onChange={(event) =>
                handleChange(
                  "notifications_enabled",
                  event.target.checked,
                )
              }
            />
          </div>

          <button
            className="add-site-button"
            type="submit"
            disabled={saving}
          >
            <Save size={16} />
            {saving ? "Saving..." : "Save settings"}
          </button>

          {error && <div className="auth-error">{error}</div>}
          {success && <div className="auth-success">{success}</div>}
        </div>
      </form>
    </div>
  );
}

export default Settings;