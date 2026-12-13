import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { CheckResult } from "../types/checkResult";
import {
  buildIncidents,
  describeError,
  formatDuration,
  formatPercent,
  getStatus,
  groupBySite,
  incidentDuration,
  isSuccessful,
  uptimePercent,
} from "./monitoring";

let nextId = 1;

function check(overrides: Partial<CheckResult> = {}): CheckResult {
  return {
    id: nextId++,
    site_id: 1,
    status_code: 200,
    response_time_ms: 200,
    error_message: null,
    checked_at: "2026-12-13T10:00:00Z",
    site_name: "Example",
    site_url: "https://example.com",
    ...overrides,
  };
}

const at = (minute: number) =>
  new Date(Date.UTC(2026, 11, 13, 10, minute)).toISOString();

describe("isSuccessful / getStatus", () => {
  it("treats 2xx and 3xx without error as success", () => {
    expect(isSuccessful(check({ status_code: 200 }))).toBe(true);
    expect(isSuccessful(check({ status_code: 301 }))).toBe(true);
  });

  it("treats 4xx, 5xx, no status or an error message as failure", () => {
    expect(isSuccessful(check({ status_code: 404 }))).toBe(false);
    expect(isSuccessful(check({ status_code: 503 }))).toBe(false);
    expect(isSuccessful(check({ status_code: null }))).toBe(false);
    expect(isSuccessful(check({ error_message: "timeout" }))).toBe(false);
    expect(isSuccessful(undefined)).toBe(false);
  });

  it("marks slow successful responses as degraded", () => {
    expect(getStatus(check({ response_time_ms: 999 }))).toBe("up");
    expect(getStatus(check({ response_time_ms: 1000 }))).toBe("slow");
    expect(getStatus(check({ status_code: 500, response_time_ms: 5000 }))).toBe("down");
    expect(getStatus(undefined)).toBe("unknown");
  });
});

describe("groupBySite", () => {
  it("groups by site and sorts newest first", () => {
    const old = check({ site_id: 1, checked_at: at(0) });
    const fresh = check({ site_id: 1, checked_at: at(30) });
    const other = check({ site_id: 2, checked_at: at(10) });

    const groups = groupBySite([old, other, fresh]);

    expect(groups.get(1)?.map((c) => c.id)).toEqual([fresh.id, old.id]);
    expect(groups.get(2)?.map((c) => c.id)).toEqual([other.id]);
  });
});

describe("uptimePercent / formatPercent", () => {
  it("returns null without checks", () => {
    expect(uptimePercent([])).toBeNull();
    expect(formatPercent(null)).toBe("—");
  });

  it("counts the share of successful checks", () => {
    const checks = [check(), check(), check(), check({ status_code: 500 })];
    expect(uptimePercent(checks)).toBe(75);
    expect(formatPercent(75)).toBe("75.00%");
    expect(formatPercent(100)).toBe("100%");
  });
});

describe("buildIncidents", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date(at(60)));
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("joins consecutive failures into one resolved incident", () => {
    const results = [
      check({ checked_at: at(0) }),
      check({ checked_at: at(5), status_code: 503 }),
      check({ checked_at: at(10), status_code: 503 }),
      check({ checked_at: at(15) }),
    ];

    const incidents = buildIncidents(results);

    expect(incidents).toHaveLength(1);
    expect(incidents[0].start).toBe(at(5));
    expect(incidents[0].end).toBe(at(15));
    expect(incidents[0].failedChecks).toBe(2);
    expect(incidentDuration(incidents[0])).toBe(10 * 60 * 1000);
  });

  it("keeps an incident open while the latest check fails", () => {
    const results = [
      check({ checked_at: at(0) }),
      check({ checked_at: at(20), status_code: null, error_message: "timeout" }),
    ];

    const [incident] = buildIncidents(results);

    expect(incident.end).toBeNull();
    expect(incidentDuration(incident)).toBe(40 * 60 * 1000);
  });

  it("separates incidents per site and sorts newest first", () => {
    const results = [
      check({ site_id: 1, checked_at: at(0), status_code: 500 }),
      check({ site_id: 1, checked_at: at(5) }),
      check({ site_id: 2, checked_at: at(30), status_code: 500 }),
    ];

    const incidents = buildIncidents(results);

    expect(incidents.map((i) => i.siteId)).toEqual([2, 1]);
  });

  it("works with checks in any order", () => {
    const results = [
      check({ checked_at: at(15) }),
      check({ checked_at: at(5), status_code: 503 }),
      check({ checked_at: at(0) }),
    ];

    expect(buildIncidents(results)[0].end).toBe(at(15));
  });
});

describe("describeError / formatDuration", () => {
  it("explains common failures", () => {
    expect(describeError(check({ status_code: null, error_message: "dial tcp: lookup x: no such host" }))).toBe(
      "DNS resolution failed",
    );
    expect(describeError(check({ status_code: null, error_message: "context deadline exceeded" }))).toBe(
      "Connection timeout",
    );
    expect(describeError(check({ status_code: 503 }))).toBe("HTTP 503");
  });

  it("formats durations", () => {
    expect(formatDuration(30 * 1000)).toBe("1 min");
    expect(formatDuration(45 * 60 * 1000)).toBe("45 min");
    expect(formatDuration(90 * 60 * 1000)).toBe("1h 30m");
    expect(formatDuration(26 * 60 * 60 * 1000)).toBe("1d 2h");
  });
});
