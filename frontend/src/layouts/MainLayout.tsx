import {
  LayoutDashboard,
  Globe,
  History,
  AlertTriangle,
  Settings,
  LogOut,
} from "lucide-react";

import { NavLink, Outlet, useNavigate } from "react-router-dom";



function MainLayout() {
    const navigate = useNavigate();

function handleLogout() {
  localStorage.removeItem("token");
  navigate("/login");
}
  const menuItems = [
    { title: "Dashboard", path: "/", icon: LayoutDashboard },
    { title: "My Websites", path: "/websites", icon: Globe },
    { title: "History", path: "/history", icon: History },
    { title: "Incidents", path: "/incidents", icon: AlertTriangle },
    { title: "Settings", path: "/settings", icon: Settings },
  ];

  return (
    <div className="app-layout">
      <aside className="sidebar">
        <div className="logo">
          <Globe size={26} />
          <span>SiteMonitor</span>
        </div>

        <nav className="sidebar-menu">
          <p className="menu-label">MENU</p>

          {menuItems.map((item) => {
            const Icon = item.icon;

            return (
              <NavLink
                key={item.path}
                to={item.path}
                end={item.path === "/"}
                className={({ isActive }) =>
                  `menu-item ${isActive ? "active" : ""}`
                }
              >
                <Icon size={19} />
                <span>{item.title}</span>
              </NavLink>
            );
          })}
        </nav>

        <div className="sidebar-footer">
  <div className="user-avatar">M</div>

  <div className="user-info">
    <strong>Muhammad</strong>
    <span>Administrator</span>
  </div>

  <button
    className="logout-button"
    onClick={handleLogout}
    title="Logout"
  >
    <LogOut size={19} />
  </button>
</div>
      </aside>

      <main className="main-content">
        <Outlet />
      </main>
    </div>
  );
}

export default MainLayout;