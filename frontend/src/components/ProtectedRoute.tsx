import { Navigate, Outlet } from "react-router-dom";
import { getSessionState } from "../utils/session";

function ProtectedRoute() {
  const state = getSessionState(new Date().getTime());

  if (state === "missing") {
    return <Navigate to="/login" replace />;
  }

  // Истёкший токен остаётся в хранилище до следующего входа:
  // очищать его во время рендера нельзя (двойной рендер в StrictMode).
  if (state === "expired") {
    return <Navigate to="/login?expired=1" replace />;
  }

  return <Outlet />;
}

export default ProtectedRoute;
