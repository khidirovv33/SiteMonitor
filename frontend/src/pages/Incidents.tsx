import { useEffect, useState } from "react";
import {
    AlertTriangle,
    Globe,
    Clock,
    ChevronDown,
    ChevronUp,
} from "lucide-react";
import { checkResultService } from "../services/checkResultService";
import type { CheckResult } from "../types/checkResult";

// Получаем последнюю проверку каждого сайта
function getLatestChecks(results: CheckResult[]) {
    const latestChecks = new Map<number, CheckResult>();

    for (const result of results) {
        const current = latestChecks.get(result.site_id);

        if (
            !current ||
            new Date(result.checked_at) > new Date(current.checked_at)
        ) {
            latestChecks.set(result.site_id, result);
        }
    }

    return Array.from(latestChecks.values());
}

// Определяем тип ошибки
function getErrorType(message: string | null) {
    if (!message) return "Connection failed";

    const lowerMessage = message.toLowerCase();

    if (
        lowerMessage.includes("no such host") ||
        lowerMessage.includes("lookup")
    ) {
        return "DNS resolution failed";
    }

    if (
        lowerMessage.includes("timeout") ||
        lowerMessage.includes("deadline exceeded")
    ) {
        return "Connection timeout";
    }

    if (
        lowerMessage.includes("connection refused")
    ) {
        return "Connection refused";
    }

    return "Connection failed";
}

// Понятное описание ошибки
function getErrorDescription(errorType: string) {
    switch (errorType) {
        case "DNS resolution failed":
            return "The domain name could not be resolved.";

        case "Connection timeout":
            return "The server did not respond within the allowed time.";

        case "Connection refused":
            return "The server refused the connection.";

        default:
            return "The website could not be reached.";
    }
}

function Incidents() {
    const [results, setResults] = useState<CheckResult[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [expandedIncident, setExpandedIncident] = useState<number | null>(
        null
    );

    // Загружаем историю проверок
    useEffect(() => {
        async function loadIncidents() {
            try {
                const data = await checkResultService.getAll();
                setResults(data);
            } catch (err) {
                setError(
                    err instanceof Error
                        ? err.message
                        : "Не удалось загрузить инциденты"
                );
            } finally {
                setLoading(false);
            }
        }

        void loadIncidents();
    }, []);

    // Получаем последние проверки каждого сайта
    const latestChecks = getLatestChecks(results);

    // Оставляем только сайты с ошибками
    const incidents = latestChecks.filter(
        (result) =>
            result.status_code === null ||
            result.status_code < 200 ||
            result.status_code >= 400 ||
            Boolean(result.error_message)
    );

    return (
        <div className="dashboard">
            <div className="page-header">
                <div>
                    <h1>Incidents</h1>
                    <p>Monitor and manage website incidents.</p>
                </div>
            </div>

            {loading && <p>Loading incidents...</p>}

            {error && <div className="auth-error">{error}</div>}

            {!loading && !error && incidents.length === 0 && (
                <div className="empty-state">
                    <AlertTriangle size={42} />
                    <h3>No active incidents</h3>
                    <p>All monitored websites are operational.</p>
                </div>
            )}

            {!loading && !error && incidents.length > 0 && (
                <div className="websites-list">
                    {incidents.map((incident) => {
                        const errorType = getErrorType(
                            incident.error_message
                        );

                        const isExpanded =
                            expandedIncident === incident.id;

                        return (
                            <div
                                className="website-row incident-card"
                                key={incident.id}
                            >
                                <div className="website-info">
                                    <div className="incident-title">
                                        <AlertTriangle
                                            size={20}
                                            color="#ef4444"
                                        />
                                        <strong>{incident.site_name}</strong>
                                    </div>

                                    <p className="incident-url">
                                        <Globe size={14} />
                                        <a
                                            href={incident.site_url}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                        >
                                            {incident.site_url}
                                        </a>
                                    </p>

                                    <div className="incident-details">
                                        <span>
                                            <Clock size={14} />
                                            Detected:{" "}
                                            {new Date(
                                                incident.checked_at
                                            ).toLocaleString("ru-RU")}
                                        </span>

                                        <span>
                                            Response:{" "}
                                            {incident.response_time_ms} ms
                                        </span>
                                    </div>

                                    <div className="incident-error">
                                        <strong>{errorType}</strong>
                                        <p>
                                            {getErrorDescription(errorType)}
                                        </p>
                                    </div>

                                    <button
                                        className="incident-expand"
                                        onClick={() =>
                                            setExpandedIncident(
                                                isExpanded
                                                    ? null
                                                    : incident.id
                                            )
                                        }
                                    >
                                        {isExpanded ? (
                                            <>
                                                Hide technical details
                                                <ChevronUp size={16} />
                                            </>
                                        ) : (
                                            <>
                                                Show technical details
                                                <ChevronDown size={16} />
                                            </>
                                        )}
                                    </button>

                                    {isExpanded && (
                                        <div className="incident-technical">
                                            {incident.error_message ||
                                                "No additional error details."}
                                        </div>
                                    )}
                                </div>

                                <div className="website-status">
                                    <span className="status-badge down">
                                        DOWN
                                    </span>
                                </div>
                            </div>
                        );
                    })}
                </div>
            )}
        </div>
    );
}

export default Incidents;