import { useEffect, useMemo, useState } from "react";
import { api } from "../shared/api";
import type { EarningsRow, TablePage, TableQuery } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Card, PageHeader, ServerTable, Stat, type ServerColumn } from "../shared/ui";

type EarningsTableRow = EarningsRow & { id: string };

export default function ReportsPage() {
  const [rows, setRows] = useState<EarningsTableRow[]>([]);
  const [err, setErr] = useState("");
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    api.reportEarnings()
      .then((data) => setRows(data.map((row) => ({ ...row, id: row.employeeCode }))))
      .catch((e: Error) => setErr(e.message))
      .finally(() => setLoading(false));
  }, []);
  const columns: Array<ServerColumn<EarningsTableRow>> = [
    {
      data: "fullName",
      name: "fullName",
      title: "Employee",
      slot: (row) => <>{row.fullName} <span className="muted">{row.employeeCode}</span></>,
    },
    { data: "earnedPaise", name: "earnedPaise", title: "Earned", slot: (row) => <>{inr(row.earnedPaise)}</> },
    { data: "paidPaise", name: "paidPaise", title: "Paid", slot: (row) => <>{inr(Math.abs(row.paidPaise))}</> },
    { data: "balancePaise", name: "balancePaise", title: "Balance", slot: (row) => <>{inr(row.balancePaise)}</> },
  ];
  const fetchPage = useMemo(() => (query: TableQuery) => Promise.resolve(pageEarnings(rows, query)), [rows]);

  return (
    <>
      <PageHeader title="Reports" subtitle="Approved earnings against payments, by employee. Search and filter from the table headers." />
      <Alert>{err}</Alert>
      <div className="grid kpis">
        <Stat tone="blue" value={rows.length} label="Employees" />
        <Stat tone="green" value={inr(rows.reduce((n, r) => n + r.earnedPaise, 0))} label="Earned" />
        <Stat tone="orange" value={inr(rows.reduce((n, r) => n + Math.abs(r.paidPaise), 0))} label="Paid" />
        <Stat tone="purple" value={inr(rows.reduce((n, r) => n + r.balancePaise, 0))} label="Outstanding" />
      </div>
      <Card title="Earnings">
        {loading ? (
          <div className="empty">Loading earnings…</div>
        ) : (
          <ServerTable
            columns={columns}
            selectable={false}
            defaultOrder={{ name: "fullName", dir: "asc" }}
            fetchPage={fetchPage}
            onError={setErr}
          />
        )}
      </Card>
    </>
  );
}

function pageEarnings(rows: EarningsTableRow[], query: TableQuery): TablePage<EarningsTableRow> {
  const normalized = (value: unknown) => String(value ?? "").trim().toLocaleLowerCase();
  const matches = rows.filter((row) => {
    const employee = `${row.fullName} ${row.employeeCode}`.toLocaleLowerCase();
    if (query.q && !employee.includes(normalized(query.q))) return false;
    return Object.entries(query.columns ?? {}).every(([column, value]) => {
      const cell = row[column as keyof EarningsRow];
      return normalized(cell).includes(normalized(value));
    });
  });

  const sort = query.sort;
  const sorted = [...matches];
  if (sort) {
    const direction = query.order === "desc" ? -1 : 1;
    sorted.sort((left, right) => {
      const a = left[sort as keyof EarningsRow];
      const b = right[sort as keyof EarningsRow];
      if (typeof a === "number" && typeof b === "number") return (a - b) * direction;
      return String(a ?? "").localeCompare(String(b ?? ""), undefined, { sensitivity: "base" }) * direction;
    });
  }

  const start = (query.page - 1) * query.pageSize;
  return {
    rows: sorted.slice(start, start + query.pageSize),
    total: sorted.length,
    totalAll: rows.length,
  };
}
