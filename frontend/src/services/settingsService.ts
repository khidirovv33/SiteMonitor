import { apiRequest } from "./api";

export interface UserSettings {
  check_interval_minutes: number;
  request_timeout_seconds: number;
  notifications_enabled: boolean;
}

export const settingsService = {
  get(): Promise<UserSettings> {
    return apiRequest<UserSettings>("/settings");
  },

  update(data: UserSettings): Promise<UserSettings> {
    return apiRequest<UserSettings>("/settings", {
      method: "PATCH",
      body: JSON.stringify(data),
    });
  },
};