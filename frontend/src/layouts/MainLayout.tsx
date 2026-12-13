import { Suspense, useCallback, useEffect, useState } from "react";
import {
  LayoutDashboard,
  Globe,
  History,
  AlertTriangle,
  Settings,
  LogOut,
  Activity,
  Moon,
  Sun,
  Menu,
} from "lucide-react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";

import { checkResultService } from "../services/checkResultService";
import ErrorBoundary from "../components/ErrorBoundary";
import { SkeletonRows } from "../components/ui";
import { getStatus, groupBySite } from "../utils/monitoring";
import { usePolling } from "../utils/usePolling";
import {
  clearSession,
  getDisplayName,
  getUserEmail,
  useTheme,
} from "../utils/session";

const menuItems = [
  { title: "Dashboard", path: "/", icon: LayoutDashboard },
  { title: "My Websites", path: "/websites", icon: Globe },
  { title: "History", path: "/history", icon: History },
  { title: "Incidents", path: "/incidents", icon: AlertTriangle },
  { title: "Settings", path: "/settings", icon: Settings },
];

function MainLayout() {
  const navigate = useNavigate();
  const location = useLocation();
  const { theme, toggle } = useTheme();

  const [activeIncidents, setActiveIncidents] = useState(0);
  const [menuOpen, setMenuOpen] = useState(false);

  const email = getUserEmail();
  const name = getDisplayName() || "Account";

  // Счётчик активных инцидентов: при каждом переходе и раз в минуту.
  const loadIncidentCount = useCallback(
    () =>
      checkResultService
        .getAll()
        .then((results) => {
          let count = 0;
          for (const checks of groupBySite(results).values()) {
            if (getStatus(checks[0]) === "down") count += 1;
          }
          setActiveIncidents(count);
        })
        .catch(() => setActiveIncidents(0)),
    [],
  );

  useEffect(() => {
    loadIncidentCount();
  }, [location.pathname, loadIncidentCount]);

  usePolling(loadIncidentCount);

  function handleLogout() {
    clearSession();
    navigate("/login");
  }

  return (
    <div className={`app-layout ${menuOpen ? "menu-open" : ""}`}>
      <header className="mobile-topbar">
        <button
          className="icon-button"
          onClick={() => setMenuOpen(true)}
          title="Open menu"
        >
          <Menu size={20} />
        </button>
        <div className="logo">
          <div className="logo-mark">
            <Activity size={18} />
          </div>
          SiteMonitor
        </div>
      </header>

      <div className="sidebar-backdrop" onClick={() => setMenuOpen(false)} />

      <aside className="sidebar">
        <div className="logo">
          <div className="logo-mark">
            <Activity size={18} />
          </div>
          SiteMonitor
        </div>

        <nav className="sidebar-menu">
          <p className="menu-label">MENU</p>

          {menuItems.map((item) => {
            const Icon = item.icon;
            const showCount = item.path === "/incidents" && activeIncidents > 0;

            return (
              <NavLink
                key={item.path}
                to={item.path}
                end={item.path === "/"}
                onClick={() => setMenuOpen(false)}
                className={({ isActive }) =>
                  `menu-item ${isActive ? "active" : ""}`
                }
              >
                <Icon size={18} />
                <span>{item.title}</span>
                {showCount && <span className="menu-count">{activeIncidents}</span>}
              </NavLink>
            );
          })}
        </nav>

        <div className="sidebar-bottom">
          <button className="theme-switch" onClick={toggle}>
            {theme === "dark" ? <Sun size={16} /> : <Moon size={16} />}
            {theme === "dark" ? "Light mode" : "Dark mode"}
          </button>

          <div className="sidebar-footer">
            <div className="user-avatar">{name.charAt(0).toUpperCase()}</div>

            <div className="user-info">
              <strong>{name}</strong>
              <span title={email}>{email || "Signed in"}</span>
            </div>

            <button
              className="icon-button"
              onClick={handleLogout}
              title="Log out"
            >
              <LogOut size={18} />
            </button>
          </div>
        </div>
      </aside>

      <main className="main-content">
        <ErrorBoundary key={location.pathname}>
          <Suspense
            fallback={
              <div className="card">
                <SkeletonRows rows={6} />
              </div>
            }
          >
            <Outlet />
          </Suspense>
        </ErrorBoundary>
      </main>
    </div>
  );
}

export default MainLayout;
