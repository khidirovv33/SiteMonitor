import { apiRequest } from "./api";
import type { CheckResult } from "../types/checkResult";

export const checkResultService = {
  getAll(): Promise<CheckResult[]> {
    return apiRequest<CheckResult[]>("/check-results");
  },
};