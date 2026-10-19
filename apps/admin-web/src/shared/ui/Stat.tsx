import type { ReactNode } from "react";

const ICONS: Record<string, ReactNode> = {
  blue: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M4 10.5 12 4l8 6.5V20a1 1 0 0 1-1 1h-5v-6H10v6H5a1 1 0 0 1-1-1v-9.5Z" strokeLinejoin="round" />
    </svg>
  ),
  green: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M20 7 10 17l-6-6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  ),
  orange: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <circle cx="12" cy="12" r="8" />
      <path d="M12 8v5l3 2" strokeLinecap="round" />
    </svg>
  ),
  purple: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M8 4h8l1 4H7l1-4Z" strokeLinejoin="round" />
      <path d="M7 8h10v12H7V8Z" />
    </svg>
  ),
  pink: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <circle cx="12" cy="12" r="8" />
      <path d="M12 8v4" strokeLinecap="round" />
      <circle cx="12" cy="16" r=".8" fill="currentColor" />
    </svg>
  ),
  teal: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M4 17V7h4l2 3h10v7H4Z" strokeLinejoin="round" />
    </svg>
  ),
};

export function Stat({
  value,
  label,
  tone = "blue",
}: {
  value: string | number;
  label: string;
  tone?: "blue" | "green" | "orange" | "purple" | "pink" | "teal";
}) {
  return (
    <div className={`card stat stat-${tone}`}>
      <div className="stat-icon">{ICONS[tone]}</div>
      <div>
        <div className="l">{label}</div>
        <div className="n">{value}</div>
      </div>
    </div>
  );
}
