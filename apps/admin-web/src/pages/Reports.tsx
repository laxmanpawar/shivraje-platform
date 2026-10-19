import { useEffect, useState } from "react";
import { api } from "../shared/api";
import type { EarningsRow } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Card, PageHeader, Stat, Table } from "../shared/ui";

export default function ReportsPage() {
  const [rows, setRows] = useState<EarningsRow[]>([]);
  const [err, setErr] = useState("");
  useEffect(() => {
    api.reportEarnings().then(setRows).catch((e: Error) => setErr(e.message));
  }, []);
  return (
    <>
      <PageHeader title="Reports" subtitle="Approved earnings against payments, by employee." />
      <Alert>{err}</Alert>
      <div className="grid kpis">
        <Stat tone="blue" value={rows.length} label="Employees" />
        <Stat tone="green" value={inr(rows.reduce((n, r) => n + r.earnedPaise, 0))} label="Earned" />
        <Stat tone="orange" value={inr(rows.reduce((n, r) => n + Math.abs(r.paidPaise), 0))} label="Paid" />
        <Stat tone="purple" value={inr(rows.reduce((n, r) => n + r.balancePaise, 0))} label="Outstanding" />
      </div>
      <Card title="Earnings">
        <Table headers={["Employee", "Earned", "Paid", "Balance"]} empty="No approved earnings yet.">
          {rows.map((r) => (
            <tr key={r.employeeCode}>
              <td>
                {r.fullName} <span className="muted">{r.employeeCode}</span>
              </td>
              <td>{inr(r.earnedPaise)}</td>
              <td>{inr(Math.abs(r.paidPaise))}</td>
              <td>{inr(r.balancePaise)}</td>
            </tr>
          ))}
        </Table>
      </Card>
    </>
  );
}
