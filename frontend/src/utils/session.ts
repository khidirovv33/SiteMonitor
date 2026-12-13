import { useEffect, useState } from "react";

const EMAIL_KEY = "user_email";
const THEME_KEY = "theme";

export type Theme = "light" | "dark";

export function saveSession(token: string, email: string) {
  localStorage.setItem("token", token);
  localStorage.setItem(EMAIL_KEY, email);
}

export function clearSession() {
  localStorage.removeItem("token");
  localStorage.removeItem(EMAIL_KEY);
}

// Время истечения JWT (в мс) из поля exp, или null, если его нет.
export function tokenExpiresAt(token: string): number | null {
  try {
    const payload = token.split(".")[1];
    const json = atob(payload.replace(/-/g, "+").replace(/_/g, "/"));
    const exp = JSON.parse(json).exp;
    return typeof exp === "number" ? exp * 1000 : null;
  } catch {
    return null;
  }
}

export type SessionState = "valid" | "missing" | "expired";

// Проверка без запроса к серверу. Токен без exp считаем действующим:
// если он недействителен, сервер ответит 401 и API-клиент разлогинит.
export function getSessionState(now: number): SessionState {
  const token = localStorage.getItem("token");
  if (!token) return "missing";
  const expiresAt = tokenExpiresAt(token);
  if (expiresAt !== null && expiresAt <= now) return "expired";
  return "valid";
}

export function getUserEmail(): string {
  return localStorage.getItem(EMAIL_KEY) ?? "";
}

// Имя для приветствия: часть email до «@», с заглавной буквы.
export function getDisplayName(): string {
  const local = getUserEmail().split("@")[0];
  if (!local) return "";
  return local.charAt(0).toUpperCase() + local.slice(1);
}

export function getStoredTheme(): Theme {
  const stored = localStorage.getItem(THEME_KEY);
  if (stored === "light" || stored === "dark") return stored;
  return window.matchMedia("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme;
}

const THEME_EVENT = "sitemonitor:theme";

function setStoredTheme(theme: Theme) {
  localStorage.setItem(THEME_KEY, theme);
  applyTheme(theme);
  window.dispatchEvent(new Event(THEME_EVENT));
}

// Тема общая для всего приложения: все компоненты, использующие хук,
// узнают о смене через событие.
export function useTheme() {
  const [theme, setTheme] = useState<Theme>(getStoredTheme);

  useEffect(() => {
    const sync = () => setTheme(getStoredTheme());
    window.addEventListener(THEME_EVENT, sync);
    return () => window.removeEventListener(THEME_EVENT, sync);
  }, []);

  return {
    theme,
    setTheme: setStoredTheme,
    toggle: () => setStoredTheme(theme === "dark" ? "light" : "dark"),
  };
}
