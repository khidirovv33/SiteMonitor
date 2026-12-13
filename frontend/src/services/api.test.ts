import { describe, expect, it } from "vitest";
import { errorMessage } from "./api";
import { historyParams } from "./checkResultService";
import { tokenExpiresAt } from "../utils/session";

function fakeJwt(payload: object) {
  const encode = (value: object) =>
    btoa(JSON.stringify(value)).replace(/=+$/, "").replace(/\+/g, "-").replace(/\//g, "_");
  return `${encode({ alg: "HS256" })}.${encode(payload)}.signature`;
}

describe("errorMessage", () => {
  it("explains wrong credentials only for the login endpoint", () => {
    expect(errorMessage(401, "/login")).toBe("Invalid email or password.");
    expect(errorMessage(401, "/sites")).toMatch(/session has expired/);
  });

  it("maps common statuses to readable text", () => {
    expect(errorMessage(0, "/sites")).toMatch(/Can't reach the server/);
    expect(errorMessage(409, "/users")).toMatch(/already exists/);
    expect(errorMessage(404, "/sites/1")).toMatch(/Not found/);
    expect(errorMessage(502, "/sites")).toMatch(/Server error/);
  });
});

describe("tokenExpiresAt", () => {
  it("reads exp from the JWT payload in milliseconds", () => {
    expect(tokenExpiresAt(fakeJwt({ user_id: 1, exp: 1_800_000_000 }))).toBe(1_800_000_000_000);
  });

  it("returns null for tokens without exp or broken tokens", () => {
    expect(tokenExpiresAt(fakeJwt({ user_id: 1 }))).toBeNull();
    expect(tokenExpiresAt("not-a-jwt")).toBeNull();
  });
});

describe("historyParams", () => {
  it("skips empty filters and the default result", () => {
    expect(historyParams({ result: "all", search: "  " }).toString()).toBe("");
  });

  it("encodes all filters for the API", () => {
    const params = historyParams({
      siteId: 3,
      result: "failed",
      search: " my shop ",
      from: "2026-12-06T10:00:00.000Z",
      page: 2,
      pageSize: 20,
    });

    expect(Object.fromEntries(params)).toEqual({
      site_id: "3",
      result: "failed",
      q: "my shop",
      from: "2026-12-06T10:00:00.000Z",
      page: "2",
      page_size: "20",
    });
  });
});
