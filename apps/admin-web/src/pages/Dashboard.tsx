import { useEffect, useState } from "react";
import { api } from "../shared/api";
import type { Dashboard } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Card, PageHeader, Spinner, Stat, Table } from "../shared/ui";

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
  const [err, setErr] = useState("");
  useEffect(() => {
    api.dashboard().then(setD).catch((e: Error) => setErr(e.message));
  }, []);
  if (err) return <Alert>{err}</Alert>;
  if (!d) return <Spinner />;

  const parts = SEGMENTS.map((s) => ({ ...s, value: d[s.key] ?? 0 })).filter((s) => s.value > 0);
  const shown = parts.length ? parts : SEGMENTS.map((s) => ({ ...s, value: 0 }));

  return (
    <>
      <PageHeader title="Dashboard" subtitle="Site pipeline and workforce balances" />
      <div className="grid kpis">
        <Stat tone="blue" value={d.totalSites} label="Total sites" />
        <Stat tone="green" value={d.assigned ?? 0} label="Assigned" />
        <Stat tone="orange" value={d.inProgress ?? 0} label="In progress" />
        <Stat tone="purple" value={d.completed ?? 0} label="Pending approval" />
        <Stat tone="pink" value={d.blocked ?? 0} label="Blocked" />
      </div>
      <div className="grid dash-split">
        <Card title="Site status">
          <Donut total={d.totalSites} parts={shown} />
        </Card>
        <Card title="Employee performance">
          <Table headers={["Employee", "Assigned", "Approved", "Paid", "Balance"]} empty="No workforce activity yet.">
            {(d.workforce ?? []).map((w) => (
              <tr key={w.id}>
                <td>{w.fullName}</td>
                <td className="num">{w.assigned}</td>
                <td className="num">{w.completed}</td>
                <td className="num">{inr(Math.abs(w.paidPaise))}</td>
                <td className="num">{inr(w.balancePaise)}</td>
              </tr>
            ))}
          </Table>
        </Card>
      </div>
      {(d.delayed ?? 0) > 0 && (
        <div className="callout">{d.delayed} site{d.delayed === 1 ? "" : "s"} delayed — aging is 3 or more and not yet approved.</div>
      )}
    </>
  );
}

function Donut({ total, parts }: { total: number; parts: Array<{ label: string; value: number; color: string }> }) {
  const sum = parts.reduce((n, p) => n + p.value, 0) || 1;
  const r = 42;
  const c = 2 * Math.PI * r;
  let acc = 0;
  return (
    <div className="donut-wrap">
      <svg className="donut-svg" viewBox="0 0 120 120" role="img" aria-label="Site status">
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
        <text x="60" y="58" textAnchor="middle" className="donut-n">
          {total}
        </text>
        <text x="60" y="74" textAnchor="middle" className="donut-l">
          sites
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
