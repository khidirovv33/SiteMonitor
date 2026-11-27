import { useEffect, useState } from "react";
import { History as HistoryIcon } from "lucide-react";
import { checkResultService } from "../services/checkResultService";
import type { CheckResult } from "../types/checkResult";

function History() {
    const [results, setResults] = useState<CheckResult[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");

    useEffect(() => {
        async function loadHistory() {
            try {
                const data = await checkResultService.getAll();
                setResults(data);
            } catch (err) {
                setError(
                    err instanceof Error ? err.message : "Не удалось загрузить историю",
                );
            } finally {
                setLoading(false);
            }
        }

        void loadHistory();
    }, []);

    return (
        <div className="dashboard">
            <div className="page-header">
                <div>
                    <h1>Monitoring History</h1>
                    <p>View all website monitoring checks.</p>
                </div>
            </div>

            {loading && <p>Loading history...</p>}

            {error && <div className="auth-error">{error}</div>}

            {!loading && !error && results.length === 0 && (
                <div className="empty-state">
                    <HistoryIcon size={42} />
                    <h3>No monitoring history yet</h3>
                    <p>Your website checks will appear here.</p>
                </div>
            )}

            {!loading && !error && results.length > 0 && (
                <div className="websites-list">
                    {results.map((result) => (
                        <div className="website-row" key={result.id}>
                            <div className="website-info">
                                <strong>{result.site_name}</strong>

                                <p>{result.site_url}</p>

                                <p>
                                    {result.checked_at
                                        ? new Date(result.checked_at).toLocaleString()
                                        : "Unknown date"}
                                </p>
                            </div>

                            <div className="website-status">
                                <span
                                    className={`status-badge ${result.status_code !== null &&
                                            result.status_code >= 200 &&
                                            result.status_code < 400
                                            ? "operational"
                                            : "down"
                                        }`}
                                >
                                    {result.status_code ?? "Error"}
                                </span>

                                <span className="response-time">
                                    {result.response_time_ms} ms
                                </span>
                            </div>
                        </div>
                    ))}
                </div>
            )}
        </div>
    );
}

export default History;