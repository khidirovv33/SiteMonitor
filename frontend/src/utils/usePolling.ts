import { useEffect } from "react";

export const REFRESH_INTERVAL_MS = 60_000;

// Периодически вызывает callback, пока вкладка видима, и сразу обновляет
// данные, когда пользователь возвращается на вкладку.
// callback должен быть стабильным (useCallback).
export function usePolling(callback: () => unknown, intervalMs = REFRESH_INTERVAL_MS) {
  useEffect(() => {
    const isVisible = () => document.visibilityState === "visible";

    const timer = window.setInterval(() => {
      if (isVisible()) callback();
    }, intervalMs);

    const onVisibilityChange = () => {
      if (isVisible()) callback();
    };
    document.addEventListener("visibilitychange", onVisibilityChange);

    return () => {
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", onVisibilityChange);
    };
  }, [callback, intervalMs]);
}
