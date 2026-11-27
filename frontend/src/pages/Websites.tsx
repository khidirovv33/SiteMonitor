
import { useEffect, useState } from "react";
import { Globe, Plus, Trash2, Pencil } from "lucide-react";
import { siteService } from "../services/siteService";
import type { Site } from "../types/site";


function Websites() {
  const [sites, setSites] = useState<Site[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [showForm, setShowForm] = useState(false);
  const [editingSiteId, setEditingSiteId] = useState<number | null>(null);

  const [name, setName] = useState("");
  const [url, setUrl] = useState("");
  const [error, setError] = useState("");

  async function loadSites() {
    try {
      const data = await siteService.getAll();
      setSites(data);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Не удалось загрузить сайты",
      );
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void loadSites();
  }, []);

function handleEdit(site: Site) {
  setEditingSiteId(site.id);
  setName(site.name);
  setUrl(site.url);
  setShowForm(true);
  setError("");
}

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSaving(true);

    try {
     if (editingSiteId !== null) {
  await siteService.update(editingSiteId, { name, url });
} else {
  await siteService.create({ name, url });
}

      setName("");
      setUrl("");
      setShowForm(false);

      setEditingSiteId(null);

      await loadSites();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Не удалось добавить сайт",
      );
    } finally {
      setSaving(false);
    }
  }
  async function handleDelete(id: number) {
  const confirmed = window.confirm(
    "Are you sure you want to delete this website?",
  );

  if (!confirmed) return;

  try {
    await siteService.delete(id);
    setSites((currentSites) =>
      currentSites.filter((site) => site.id !== id),
    );
  } catch (err) {
    setError(
      err instanceof Error ? err.message : "Не удалось удалить сайт",
    );
  }
}

  return (
    <div className="dashboard">
      <div className="page-header">
        <div>
          <h1>My Websites</h1>
          <p>Manage and monitor all your websites.</p>
        </div>

        <button
          className="add-site-button"
          onClick={() => setShowForm(!showForm)}
        >
          <Plus size={16} />
          Add Website
        </button>
      </div>

      {showForm && (
        <form className="auth-form" onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="site-name">Website name</label>
            <input
              id="site-name"
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="Google"
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="site-url">Website URL</label>
            <input
              id="site-url"
              type="url"
              value={url}
              onChange={(event) => setUrl(event.target.value)}
              placeholder="https://google.com"
              required
            />
          </div>

          <button className="auth-submit" type="submit" disabled={saving}>
            {saving
               ? "Saving..."
               : editingSiteId !== null
                 ? "Update Website"
                 : "Save Website"}
          </button>
        </form>
      )}

      {error && <div className="auth-error">{error}</div>}

      {loading && <p>Loading websites...</p>}

      {!loading && !error && sites.length === 0 && (
        <div className="empty-state">
          <Globe size={42} />
          <h3>Your websites will appear here</h3>
          <p>Add your first website to start monitoring.</p>
        </div>
      )}

      {!loading && sites.length > 0 && (
        <div className="websites-list">
          {sites.map((site) => (
            <div className="website-row" key={site.id}>
              <div className="website-info">
  <Globe size={20} />
  <div>
    <strong>{site.name}</strong>
    <p>{site.url}</p>
  </div>
</div>

<div className="website-actions">
  <button
    className="logout-button"
    onClick={() => handleEdit(site)}
    title="Edit website"
  >
    <Pencil size={18} />
  </button>

  <button
    className="logout-button"
    onClick={() => handleDelete(site.id)}
    title="Delete website"
  >
    <Trash2 size={18} />
  </button>
</div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default Websites;
