import { apiRequest } from "./api";
import type {
  Site,
  CreateSiteRequest,
  UpdateSiteRequest,
} from "../types/site";

export const siteService = {
  getAll(): Promise<Site[]> {
    return apiRequest<Site[]>("/sites");
  },

  getById(id: number): Promise<Site> {
    return apiRequest<Site>(`/sites/${id}`);
  },

  create(data: CreateSiteRequest): Promise<Site> {
    return apiRequest<Site>("/sites", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  update(id: number, data: UpdateSiteRequest): Promise<Site> {
    return apiRequest<Site>(`/sites/${id}`, {
      method: "PATCH",
      body: JSON.stringify(data),
    });
  },

  // Ручная проверка сайта: сохраняет новый результат проверки.
  check(id: number): Promise<unknown> {
    return apiRequest<unknown>(`/sites/${id}/check`, { method: "POST" });
  },

  // Проверка доступности URL перед добавлением (без сохранения).
  probe(url: string): Promise<{ status: number; duration_ms: number }> {
    return apiRequest(`/check?url=${encodeURIComponent(url)}`);
  },

  delete(id: number): Promise<void> {
    return apiRequest<void>(`/sites/${id}`, {
      method: "DELETE",
    });
  },
};