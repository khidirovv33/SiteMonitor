import { apiRequest } from "./api";
import type { Incident } from "../utils/monitoring";
import type { ChartRange, IncidentResponse, Overview, SiteWithChecks } from "../types/stats";

export function toIncident(item: IncidentResponse): Incident {
  return {
    key: `${item.site_id}-${item.id}`,
    siteId: item.site_id,
    siteName: item.site_name,
    siteUrl: item.site_url,
    start: item.started_at,
    end: item.ended_at,
    failedChecks: item.failed_checks,
    lastError: item.last_error,
  };
}

// Сводки считает сервер, поэтому страницы не загружают всю историю проверок.
export const statsService = {
  // Сайты и до `recent` последних проверок каждого.
  sites(recent: number): Promise<SiteWithChecks[]> {
    return apiRequest<SiteWithChecks[]>(`/stats/sites?recent=${recent}`);
  },

  overview(range: ChartRange): Promise<Overview> {
    return apiRequest<Overview>(`/stats/overview?range=${range}`);
  },

  // Инциденты, которые шли после `from`; activeOnly — только текущие.
  incidents(options: { from?: Date; activeOnly?: boolean } = {}): Promise<Incident[]> {
    const params = new URLSearchParams();
    if (options.from) params.set("from", options.from.toISOString());
    if (options.activeOnly) params.set("active", "true");
    const qs = params.toString();

    return apiRequest<IncidentResponse[]>(`/incidents${qs ? `?${qs}` : ""}`).then((list) =>
      (list ?? []).map(toIncident),
    );
  },
};
