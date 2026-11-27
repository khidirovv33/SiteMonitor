
import {
  Globe,
  Activity,
  Clock,
  AlertTriangle,
} from "lucide-react";

import { useEffect, useState } from "react";

import { siteService } from "../services/siteService";
import { checkResultService } from "../services/checkResultService";

import type { Site } from "../types/site";
import type { CheckResult } from "../types/checkResult";

import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";

function Dashboard() {
  const [sites, setSites] = useState<Site[]>([]);
  const [checkResults, setCheckResults] = useState<CheckResult[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const loadDashboard = async () => {
      try {
        setLoading(true);
        setError("");

        const [sitesData, resultsData] = await Promise.all([
          siteService.getAll(),
          checkResultService.getAll(),
        ]);

        setSites(sitesData);
        setCheckResults(resultsData);
      } catch (err) {
        setError(
          err instanceof Error
            ? err.message
            : "Failed to load dashboard data"
        );
      } finally {
        setLoading(false);
      }
    };

    loadDashboard();
  }, []);

  // Получаем последнюю проверку каждого сайта.
  // API возвращает проверки в порядке checked_at DESC.
  const latestResults = sites.map((site) => {
    const latest = checkResults.find(
      (result) => result.site_id === site.id
    );

    return {
      ...site,
      latest,
    };
  });

  // Проверяем, успешна ли последняя проверка.
  const isSuccessful = (result?: CheckResult) => {
    return Boolean(
      result &&
      result.status_code !== null &&
      result.status_code >= 200 &&
      result.status_code < 400 &&
      !result.error_message
    );
  };

  // Количество работающих сайтов.
  const operationalCount = latestResults.filter(
    (site) => isSuccessful(site.latest)
  ).length;

  // Количество сайтов с ошибками.
  const incidentCount = latestResults.filter(
    (site) => site.latest && !isSuccessful(site.latest)
  ).length;

  // Среднее время ответа успешных проверок.
  const successfulResults = latestResults
    .filter((site) => isSuccessful(site.latest))
    .map((site) => site.latest!.response_time_ms);

  const averageResponseTime =
    successfulResults.length > 0
      ? Math.round(
          successfulResults.reduce((sum, time) => sum + time, 0) /
            successfulResults.length
        )
      : 0;

  // Показатели Dashboard.
  const stats = [
    {
      title: "Monitored Websites",
      value: sites.length.toString(),
      description: "Websites under monitoring",
      icon: Globe,
      color: "blue",
    },
    {
      title: "Operational Websites",
      value: operationalCount.toString(),
      description: "Last check successful",
      icon: Activity,
      color: "green",
    },
    {
      title: "Avg. Response Time",
      value: `${averageResponseTime} ms`,
      description: "Across successful checks",
      icon: Clock,
      color: "purple",
    },
    {
      title: "Active Incidents",
      value: incidentCount.toString(),
      description: "Websites needing attention",
      icon: AlertTriangle,
      color: "red",
    },
  ];

  // Последние 7 проверок для графика.
  const responseData = checkResults
    .slice(0, 7)
    .reverse()
    .map((result) => ({
      time: new Date(result.checked_at).toLocaleTimeString("ru-RU", {
        hour: "2-digit",
        minute: "2-digit",
      }),
      response: result.response_time_ms,
    }));

  // Форматируем дату последней проверки.
  const formatLastChecked = (date: string) => {
    return new Date(date).toLocaleString("ru-RU", {
      day: "2-digit",
      month: "short",
      hour: "2-digit",
      minute: "2-digit",
    });
  };

  return (
    <div className="dashboard">
      <div className="page-header">
        <div>
          <h1>Dashboard</h1>
          <p>
            Welcome back, Muhammad. Here's what's happening with your websites.
          </p>
        </div>

        <button className="add-site-button">
          + Add Website
        </button>
      </div>

      {loading && <p>Loading dashboard data...</p>}

      {error && <p>{error}</p>}

      {!loading && !error && (
        <>
          <div className="stats-grid">
            {stats.map((stat) => {
              const Icon = stat.icon;

              return (
                <div className="stat-card" key={stat.title}>
                  <div className={`stat-icon ${stat.color}`}>
                    <Icon size={22} />
                  </div>

                  <p className="stat-title">{stat.title}</p>
                  <h2>{stat.value}</h2>

                  <span className="stat-description">
                    {stat.description}
                  </span>
                </div>
              );
            })}
          </div>

          <div className="dashboard-grid">
            <section className="dashboard-panel chart-panel">
              <div className="panel-header">
                <div>
                  <h3>Response Time</h3>
                  <p>Latest 7 website checks</p>
                </div>

                <span className="chart-unit">Milliseconds</span>
              </div>

              <div className="chart-container">
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={responseData}>
                    <defs>
                      <linearGradient
                        id="responseGradient"
                        x1="0"
                        y1="0"
                        x2="0"
                        y2="1"
                      >
                        <stop
                          offset="0%"
                          stopColor="#2563eb"
                          stopOpacity={0.2}
                        />
                        <stop
                          offset="100%"
                          stopColor="#2563eb"
                          stopOpacity={0}
                        />
                      </linearGradient>
                    </defs>

                    <CartesianGrid
                      strokeDasharray="3 3"
                      vertical={false}
                      stroke="#e8edf3"
                    />

                    <XAxis
                      dataKey="time"
                      axisLine={false}
                      tickLine={false}
                      tick={{ fill: "#94a3b8", fontSize: 12 }}
                    />

                    <YAxis
                      axisLine={false}
                      tickLine={false}
                      tick={{ fill: "#94a3b8", fontSize: 12 }}
                    />

                    <Tooltip />

                    <Area
                      type="monotone"
                      dataKey="response"
                      stroke="#2563eb"
                      strokeWidth={2}
                      fill="url(#responseGradient)"
                    />
                  </AreaChart>
                </ResponsiveContainer>
              </div>
            </section>

            <section className="dashboard-panel websites-panel">
              <div className="panel-header">
                <div>
                  <h3>Monitored Websites</h3>
                  <p>Recent website activity</p>
                </div>
              </div>

              <div className="websites-list">
                {latestResults.length === 0 ? (
                  <p>No websites found.</p>
                ) : (
                  latestResults.map((website) => {
                    const isOperational = isSuccessful(website.latest);

                    const status = !website.latest
                      ? "No data"
                      : isOperational
                        ? "Operational"
                        : "Down";

                    const response = !website.latest
                      ? "No checks"
                      : website.latest.error_message
                        ? "Error"
                        : website.latest.status_code === null
                          ? "No response"
                          : `${website.latest.response_time_ms} ms`;

                    return (
                      <div className="website-row" key={website.id}>
                        <div className="website-info">
                          <strong>{website.name}</strong>

                          <a
                            href={website.url}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            {website.url}
                          </a>

                          <span className="last-checked">
                            {website.latest
                              ? `Last checked: ${formatLastChecked(
                                  website.latest.checked_at
                                )}`
                              : "Not checked yet"}
                          </span>
                        </div>

                        <div className="website-status">
                          <span
                            className={`status-badge ${
                              status === "Down"
                                ? "down"
                                : status === "Operational"
                                  ? "operational"
                                  : ""
                            }`}
                          >
                            {status}
                          </span>

                          <span className="response-time">
                            {response}
                          </span>
                        </div>
                      </div>
                    );
                  })
                )}
              </div>
            </section>
          </div>
        </>
      )}
    </div>
  );
}

export default Dashboard;
