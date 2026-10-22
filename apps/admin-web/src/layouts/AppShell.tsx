import { useEffect, useRef, useState, type ReactNode } from "react";
import { NavLink, useLocation, useNavigate } from "react-router-dom";
import { Button } from "../shared/ui";
import { currentUser, logout } from "../shared/auth/session";

const LINKS: Array<{ to: string; label: string; end?: boolean; icon: ReactNode }> = [
  { to: "/", label: "Dashboard", end: true, icon: <Ico d="M4 10.5 12 4l8 6.5V20a1 1 0 0 1-1 1h-5v-6H10v6H5a1 1 0 0 1-1-1z" /> },
  { to: "/sites", label: "Sites", icon: <Ico d="M4 7h16M4 12h16M4 17h10" /> },
  { to: "/employees", label: "Employees", icon: <Ico d="M16 19v-1a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4v1M9.5 11a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM20 19v-1a3.5 3.5 0 0 0-2.5-3.35M16.5 5.1a3 3 0 0 1 0 5.8" /> },
  { to: "/templates", label: "Rate cards", icon: <Ico d="M6 4h12v16H6zM9 8h6M9 12h6M9 16h3" /> },
  { to: "/payments", label: "Payments", icon: <Ico d="M3 7h18v10H3zM3 11h18" /> },
  { to: "/reports", label: "Reports", icon: <Ico d="M5 19V9M12 19V5M19 19v-7" /> },
  { to: "/settings", label: "Settings", icon: <Ico d="M12 8.5a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7ZM19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06-1.7 2.94-.09-.02a1.7 1.7 0 0 0-1.83.39l-.07.07h-3.4l-.07-.07a1.7 1.7 0 0 0-1.83-.39l-.09.02-1.7-2.94.06-.06A1.7 1.7 0 0 0 9.4 15l-.09-.05v-3.9L9.4 11a1.7 1.7 0 0 0-.34-1.88L9 9.06l1.7-2.94.09.02a1.7 1.7 0 0 0 1.83-.39l.07-.07h3.4l.07.07a1.7 1.7 0 0 0 1.83.39l.09-.02 1.7 2.94-.06.06A1.7 1.7 0 0 0 19.4 11l.09.05v3.9l-.09.05Z" /> },
];

function Ico({ d }: { d: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <path d={d} />
    </svg>
  );
}

function Sun() {
  return (
    <svg width="26" height="26" viewBox="0 0 32 32" aria-hidden>
      <circle cx="16" cy="16" r="6" fill="#f5b400" />
      <g stroke="#f5b400" strokeWidth="2" strokeLinecap="round">
        <path d="M16 3v3M16 26v3M3 16h3M26 16h3M6.5 6.5l2.2 2.2M23.3 23.3l2.2 2.2M25.5 6.5l-2.2 2.2M8.7 23.3l-2.2 2.2" />
      </g>
    </svg>
  );
}

export function AppShell({ children }: { children: ReactNode }) {
  const nav = useNavigate();
  const location = useLocation();
  const user = currentUser();
  const [navOpen, setNavOpen] = useState(false);
  const [navCollapsed, setNavCollapsed] = useState(false);
  const [mobileViewport, setMobileViewport] = useState(() => window.matchMedia("(max-width: 860px)").matches);
  const [profileOpen, setProfileOpen] = useState(false);
  const profileRef = useRef<HTMLDivElement>(null);
  const currentLink = [...LINKS].reverse().find((link) =>
    link.end ? location.pathname === link.to : location.pathname.startsWith(link.to),
  );

  useEffect(() => {
    const mediaQuery = window.matchMedia("(max-width: 860px)");
    function updateViewport(event: MediaQueryListEvent) {
      setMobileViewport(event.matches);
      if (!event.matches) setNavOpen(false);
    }
    mediaQuery.addEventListener("change", updateViewport);
    return () => mediaQuery.removeEventListener("change", updateViewport);
  }, []);

  useEffect(() => {
    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setNavOpen(false);
        setProfileOpen(false);
      }
    }
    window.addEventListener("keydown", closeOnEscape);
    return () => window.removeEventListener("keydown", closeOnEscape);
  }, []);

  useEffect(() => {
    if (!profileOpen) return;
    function closeOnOutsideClick(event: PointerEvent) {
      if (!profileRef.current?.contains(event.target as Node)) setProfileOpen(false);
    }
    document.addEventListener("pointerdown", closeOnOutsideClick);
    return () => document.removeEventListener("pointerdown", closeOnOutsideClick);
  }, [profileOpen]);

  function signOut() {
    setProfileOpen(false);
    logout();
    nav("/login");
  }

  const initials = (user?.fullName ?? "Admin")
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0].toUpperCase())
    .join("");
  const navigationExpanded = mobileViewport ? navOpen : !navCollapsed;
  const navigationLabel = mobileViewport
    ? navOpen ? "Close navigation" : "Open navigation"
    : navCollapsed ? "Expand navigation" : "Collapse navigation";

  return (
    <div className={`app-shell ${navCollapsed ? "sidebar-collapsed" : ""}`}>
      <header className="app-topbar">
        <Button
          className="navigation-trigger"
          variant="ghost"
          type="button"
          aria-label={navigationLabel}
          aria-expanded={navigationExpanded}
          aria-controls="primary-navigation"
          title={navigationLabel}
          onClick={() => {
            if (mobileViewport) setNavOpen((current) => !current);
            else setNavCollapsed((current) => !current);
          }}
        >
          <span className="mobile-nav-icon" aria-hidden="true">{mobileViewport && navOpen ? "×" : "☰"}</span>
          {mobileViewport && <span>{navOpen ? "Close" : "Menu"}</span>}
        </Button>
        <strong>{currentLink?.label ?? "Shivraje Enterprises"}</strong>
        <div className="profile-menu" ref={profileRef}>
          <Button
            className="profile-trigger"
            variant="ghost"
            type="button"
            aria-expanded={profileOpen}
            aria-haspopup="menu"
            aria-controls="profile-actions"
            onClick={() => setProfileOpen((current) => !current)}
          >
            <span className="profile-avatar" aria-hidden="true">{initials || "A"}</span>
            <span className="profile-trigger-copy">
              <strong>{user?.fullName ?? "Admin"}</strong>
              <small>{user?.role ?? "owner"}</small>
            </span>
            <span className="profile-chevron" aria-hidden="true">⌄</span>
          </Button>
          {profileOpen && (
            <div className="profile-dropdown" id="profile-actions" role="menu" aria-label="Profile actions">
              <NavLink
                to="/settings"
                role="menuitem"
                className="profile-menu-item"
                onClick={() => setProfileOpen(false)}
              >
                <Ico d="M12 8.5a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7ZM19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06-1.7 2.94-.09-.02a1.7 1.7 0 0 0-1.83.39l-.07.07h-3.4l-.07-.07a1.7 1.7 0 0 0-1.83-.39l-.09.02-1.7-2.94.06-.06A1.7 1.7 0 0 0 9.4 15l-.09-.05v-3.9L9.4 11a1.7 1.7 0 0 0-.34-1.88L9 9.06l1.7-2.94.09.02a1.7 1.7 0 0 0 1.83-.39l.07-.07h3.4l.07.07a1.7 1.7 0 0 0 1.83.39l.09-.02 1.7 2.94-.06.06A1.7 1.7 0 0 0 19.4 11l.09.05v3.9l-.09.05Z" />
                Settings
              </NavLink>
              <button type="button" className="profile-menu-item" role="menuitem" onClick={signOut}>
                <Ico d="M10 17l5-5-5-5M15 12H3m9-8h6a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-6" />
                Log out
              </button>
            </div>
          )}
        </div>
      </header>
      <div className={`overlay ${navOpen ? "open" : ""}`} onClick={() => setNavOpen(false)} aria-hidden="true" />
      <aside className={`app-side ${navOpen ? "open" : ""}`} id="primary-navigation" aria-label="Main navigation">
        <div className="brand">
          <div className="brand-mark">
            <Sun />
          </div>
          <div>
            <h1>Shivraje Enterprises</h1>
            <div className="brand-sub">Workforce &amp; payments</div>
          </div>
        </div>
        <Button
          className="mobile-nav-close"
          variant="ghost"
          type="button"
          aria-label="Close navigation menu"
          onClick={() => setNavOpen(false)}
        >
          Close
        </Button>
        {LINKS.filter((link) => link.to !== "/settings").map((l) => (
          <NavLink
            key={l.to}
            to={l.to}
            end={l.end}
            className="nav-link"
            title={navCollapsed ? l.label : undefined}
            aria-label={navCollapsed ? l.label : undefined}
            onClick={() => setNavOpen(false)}
          >
            {l.icon}
            <span className="nav-link-label">{l.label}</span>
          </NavLink>
        ))}
      </aside>
      <main className="app-main">{children}</main>
    </div>
  );
}
