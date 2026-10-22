import { useEffect, useState } from "react";
import { api } from "../shared/api";
import type { Dashboard, EarningsRow } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Card, PageHeader, Select, Spinner, Stat } from "../shared/ui";

const SEGMENTS = [
  { key: "unassigned", label: "Unassigned", color: "#9aa8bd" },
  { key: "assigned", label: "Assigned", color: "#1f9d57" },
  { key: "inProgress", label: "In progress", color: "#f08a1f" },
  { key: "blocked", label: "Blocked", color: "#e25b86" },
  { key: "completed", label: "Pending approval", color: "#7b61c9" },
  { key: "approved", label: "Approved", color: "#2f6bff" },
] as const;

export default function DashboardPage() {
  const [d, setD] = useState<Dashboard | null>(null);
  const [earnings, setEarnings] = useState<EarningsRow[]>([]);
  const [err, setErr] = useState("");
  useEffect(() => {
    Promise.all([api.dashboard(), api.reportEarnings()])
      .then(([dashboard, rows]) => {
        setD(dashboard);
        setEarnings(rows);
      })
      .catch((e: Error) => setErr(e.message));
  }, []);
  if (err) return <Alert>{err}</Alert>;
  if (!d) return <Spinner />;

  const parts = SEGMENTS.map((s) => ({ ...s, value: d[s.key] ?? 0 })).filter((s) => s.value > 0);
  const shown = parts.length ? parts : SEGMENTS.map((s) => ({ ...s, value: 0 }));

  return (
    <>
      <PageHeader title="Dashboard" subtitle="Site pipeline, employee earnings, and payment summary" />
      <div className="grid kpis">
        <Stat tone="blue" value={d.totalSites} label="Total sites" />
        <Stat tone="green" value={d.assigned ?? 0} label="Assigned" />
        <Stat tone="orange" value={d.inProgress ?? 0} label="In progress" />
        <Stat tone="purple" value={d.completed ?? 0} label="Pending approval" />
        <Stat tone="pink" value={d.blocked ?? 0} label="Blocked" />
      </div>
      <div className="grid dash-split">
        <Card title="Site status" className="dashboard-chart-card">
          <Donut total={d.totalSites} className="dashboard-donut" parts={shown} />
        </Card>
        <PaymentSummary earnings={earnings} />
        <EmployeePerformance earnings={earnings} />
      </div>
      {(d.delayed ?? 0) > 0 && (
        <div className="callout">{d.delayed} site{d.delayed === 1 ? "" : "s"} delayed — aging is 3 or more and not yet approved.</div>
      )}
    </>
  );
}

function EmployeePerformance({ earnings }: { earnings: EarningsRow[] }) {
  const [selectedCode, setSelectedCode] = useState(earnings[0]?.employeeCode ?? "");
  const employee = earnings.find((worker) => worker.employeeCode === selectedCode) ?? earnings[0];

  if (!employee) {
    return (
      <Card title="Employee earnings" className="dashboard-chart-card">
        <div className="chart-empty">No employee earnings yet.</div>
      </Card>
    );
  }

  return (
    <Card title="Employee earnings" className="employee-performance dashboard-chart-card">
      <label className="field employee-picker">
        Employee
        <Select value={employee.employeeCode} onChange={(event) => setSelectedCode(event.target.value)}>
          {earnings.map((worker) => (
            <option key={worker.employeeCode} value={worker.employeeCode}>{worker.fullName}</option>
          ))}
        </Select>
      </label>
      <PaymentComparison
        earned={employee.earnedPaise}
        paid={Math.abs(employee.paidPaise)}
        label={`${employee.fullName} earnings compared with payments`}
      />
    </Card>
  );
}

function PaymentSummary({ earnings }: { earnings: EarningsRow[] }) {
  if (!earnings.length) {
    return (
      <Card title="Payments summary" className="dashboard-chart-card">
        <div className="chart-empty">No payment activity yet.</div>
      </Card>
    );
  }

  const totals = earnings.reduce(
    (summary, employee) => ({
      earned: summary.earned + employee.earnedPaise,
      paid: summary.paid + Math.abs(employee.paidPaise),
    }),
    { earned: 0, paid: 0 },
  );

  return (
    <Card title="Payments summary" className="dashboard-chart-card">
      <PaymentComparison
        earned={totals.earned}
        paid={totals.paid}
        label="All employees: earnings compared with payments"
      />
    </Card>
  );
}

function PaymentComparison({
  earned,
  paid,
  label,
}: {
  earned: number;
  paid: number;
  label: string;
}) {
  const scale = Math.max(earned, paid, 1);
  const difference = paid - earned;
  const hasAdvance = difference > 0;
  const differenceLabel = hasAdvance ? "Advance paid" : difference < 0 ? "Amount due" : "Balanced";
  const differenceValue = Math.abs(difference);
  const description = difference === 0
    ? `Earned ${inr(earned)} and paid ${inr(paid)}; balanced.`
    : `Earned ${inr(earned)} and paid ${inr(paid)}; ${differenceLabel.toLowerCase()} ${inr(differenceValue)}.`;

  return (
    <div className="payment-comparison" role="img" aria-label={`${label}. ${description}`}>
      <div className="payment-bars">
        <PaymentBar label="Earned" value={earned} scale={scale} color="earned" />
        <PaymentBar label="Paid" value={paid} scale={scale} color="paid" />
      </div>
      <div className={`payment-difference ${difference > 0 ? "is-advance" : difference < 0 ? "is-due" : "is-balanced"}`}>
        <span>{differenceLabel}</span>
        <strong>{inr(differenceValue)}</strong>
      </div>
      <p className="payment-note">Advance paid means payments exceed earnings; amount due means earnings exceed payments.</p>
    </div>
  );
}

function PaymentBar({
  label,
  value,
  scale,
  color,
}: {
  label: string;
  value: number;
  scale: number;
  color: "earned" | "paid";
}) {
  return (
    <div className="payment-bar-row">
      <div className="payment-bar-heading">
        <span>{label}</span>
        <strong>{inr(value)}</strong>
      </div>
      <div className="payment-bar-track">
        <div className={`payment-bar-fill ${color}`} style={{ width: `${(value / scale) * 100}%` }} />
      </div>
    </div>
  );
}

function Donut({
  total,
  centerLabel = "sites",
  ariaLabel = "Site status",
  className = "",
  parts,
}: {
  total: number;
  centerLabel?: string;
  ariaLabel?: string;
  className?: string;
  parts: Array<{ label: string; value: number; color: string }>;
}) {
  const sum = parts.reduce((n, p) => n + p.value, 0) || 1;
  const r = 42;
  const c = 2 * Math.PI * r;
  let acc = 0;
  return (
    <div className={`donut-wrap ${className}`}>
      <svg className="donut-svg" viewBox="0 0 120 120" role="img" aria-label={ariaLabel}>
        <circle cx="60" cy="60" r={r} fill="none" stroke="#e8eef6" strokeWidth="14" />
        {parts.map((p) => {
          const len = (p.value / sum) * c;
          const rot = (acc / sum) * 360 - 90;
          acc += p.value;
          if (p.value === 0) return null;
          return (
            <circle
              key={p.label}
              cx="60"
              cy="60"
              r={r}
              fill="none"
              stroke={p.color}
              strokeWidth="14"
              strokeDasharray={`${len} ${c - len}`}
              strokeLinecap="butt"
              transform={`rotate(${rot} 60 60)`}
            />
          );
        })}
        <text
          x="60"
          y="58"
          textAnchor="middle"
          className="donut-n"
        >
          {total}
        </text>
        <text x="60" y="74" textAnchor="middle" className="donut-l">
          {centerLabel}
        </text>
      </svg>
      <ul className="legend">
        {parts.map((p) => (
          <li key={p.label}>
            <span>
              <i style={{ background: p.color }} />
              {p.label}
            </span>
            <b>{p.value}</b>
          </li>
        ))}
      </ul>
    </div>
  );
}
