import { clearSession } from "../utils/session";

// Адрес API задаётся при сборке: VITE_API_URL=https://api.example.com
export const API_URL = (
  import.meta.env.VITE_API_URL || "http://localhost:8080"
).replace(/\/$/, "");

// Ошибка запроса: понятный текст для интерфейса + ответ сервера для отладки.
export class ApiError extends Error {
  readonly status: number;
  readonly serverMessage: string;

  constructor(status: number, message: string, serverMessage = "") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.serverMessage = serverMessage;
  }
}

const AUTH_ENDPOINTS = ["/login", "/users"];

export function errorMessage(status: number, endpoint: string): string {
  if (status === 0) return "Can't reach the server. Check your connection and try again.";
  if (status === 401 && endpoint === "/login") return "Invalid email or password.";
  if (status === 401) return "Your session has expired. Please sign in again.";
  if (status === 409 && endpoint === "/users") return "A user with this email already exists.";
  if (status === 400) return "Please check the entered data and try again.";
  if (status === 403) return "You don't have access to this website.";
  if (status === 404) return "Not found. It may have been deleted.";
  if (status >= 500) return "Server error. Please try again in a moment.";
  return `Request failed (${status}).`;
}

// Токен истёк или недействителен — выходим и отправляем на экран входа.
function handleExpiredSession() {
  clearSession();
  if (window.location.pathname !== "/login") {
    window.location.assign("/login?expired=1");
  }
}

// Отправляет запрос с токеном и переводит ошибки в ApiError.
async function send(endpoint: string, options: RequestInit = {}): Promise<Response> {
  const token = localStorage.getItem("token");

  let response: Response;
  try {
    response = await fetch(`${API_URL}${endpoint}`, {
      ...options,
      headers: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...options.headers,
      },
    });
  } catch {
    throw new ApiError(0, errorMessage(0, endpoint));
  }

  if (!response.ok) {
    const serverMessage = (await response.text().catch(() => "")).trim();

    if (response.status === 401 && !AUTH_ENDPOINTS.includes(endpoint)) {
      handleExpiredSession();
    }

    throw new ApiError(
      response.status,
      errorMessage(response.status, endpoint),
      serverMessage,
    );
  }

  return response;
}

export async function apiRequest<T>(
  endpoint: string,
  options: RequestInit = {},
): Promise<T> {
  const response = await send(endpoint, options);

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json() as Promise<T>;
}

// Скачивает файл (например, CSV) с авторизацией.
export async function apiDownload(endpoint: string): Promise<Blob> {
  const response = await send(endpoint);
  return response.blob();
}
