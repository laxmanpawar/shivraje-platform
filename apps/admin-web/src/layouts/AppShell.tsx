import { useEffect, useState, type ReactNode } from "react";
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
  const [open, setOpen] = useState(false);
  const currentLink = [...LINKS].reverse().find((link) =>
    link.end ? location.pathname === link.to : location.pathname.startsWith(link.to),
  );

  useEffect(() => {
    if (!open) return;
    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === "Escape") setOpen(false);
    }
    window.addEventListener("keydown", closeOnEscape);
    return () => window.removeEventListener("keydown", closeOnEscape);
  }, [open]);

  function signOut() {
    logout();
    nav("/login");
  }

  return (
    <div className="app-shell">
      <header className="app-topbar">
        <Button
          variant="ghost"
          type="button"
          aria-expanded={open}
          aria-controls="primary-navigation"
          onClick={() => setOpen(true)}
        >
          <span aria-hidden="true">☰</span>
          <span>Menu</span>
        </Button>
        <strong>{currentLink?.label ?? "Shivraje Enterprises"}</strong>
      </header>
      <div className={`overlay ${open ? "open" : ""}`} onClick={() => setOpen(false)} aria-hidden="true" />
      <aside className={`app-side ${open ? "open" : ""}`} id="primary-navigation" aria-label="Main navigation">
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
          onClick={() => setOpen(false)}
        >
          Close
        </Button>
        {LINKS.map((l) => (
          <NavLink key={l.to} to={l.to} end={l.end} className="nav-link" onClick={() => setOpen(false)}>
            {l.icon}
            {l.label}
          </NavLink>
        ))}
        <div className="side-foot">
          <div className="side-user">
            <strong>{user?.fullName ?? "Admin"}</strong>
            <span>{user?.role ?? "owner"}</span>
          </div>
          <Button className="btn-link" variant="ghost" onClick={signOut}>
            Logout
          </Button>
        </div>
      </aside>
      <main className="app-main">{children}</main>
    </div>
  );
}
