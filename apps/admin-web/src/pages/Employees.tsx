import { useState, type FormEvent } from "react";
import { inr } from "../shared/lib/money";
import { api } from "../shared/api";
import type { Employee, Ledger } from "../shared/api/types";
import { Alert, Badge, Button, Field, IconButton, Input, Modal, PageHeader, Select, ServerTable, Table, type ServerColumn } from "../shared/ui";

type EmployeeForm = { employeeCode: string; fullName: string; mobile: string; workerRole: string };

const emptyForm = (): EmployeeForm => ({ employeeCode: "", fullName: "", mobile: "", workerRole: "helper" });

export default function EmployeesPage() {
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [reloadToken, setReloadToken] = useState(0);
  const [editing, setEditing] = useState<Employee | null | "new">(null);
  const [form, setForm] = useState<EmployeeForm>(emptyForm());
  const [ledgerEmployee, setLedgerEmployee] = useState<Employee | null>(null);
  const [ledger, setLedger] = useState<Ledger | null>(null);
  const [ledgerLoading, setLedgerLoading] = useState(false);

  const columns: Array<ServerColumn<Employee>> = [
    {
      data: "employeeCode",
      name: "employeeCode",
      title: "Code",
      className: "dt-left-col",
      slot: (row) => (
        <button type="button" className="employee-code-link" onClick={() => openLedger(row)}>
          {row.employeeCode}
        </button>
      ),
    },
    { data: "fullName", name: "fullName", title: "Name" },
    { data: "mobile", name: "mobile", title: "Mobile", className: "dt-left-col" },
    { data: "workerRole", name: "workerRole", title: "Role", slot: (row) => <Badge status={row.workerRole} /> },
    {
      data: "id",
      name: "actions",
      title: "Actions",
      orderable: false,
      searchable: false,
      slot: (row) => (
        <div className="row-actions">
          <IconButton icon="edit" label="Edit employee" onClick={() => openEdit(row)} />
          <IconButton icon="delete" label="Delete employee" variant="danger" onClick={() => removeOne(row)} />
        </div>
      ),
    },
  ];

  async function openLedger(employee: Employee) {
    setLedgerEmployee(employee);
    setLedger(null);
    setLedgerLoading(true);
    setErr("");
    try {
      setLedger(await api.getLedger(employee.id));
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "Unable to load employee ledger");
    } finally {
      setLedgerLoading(false);
    }
  }

  function closeLedger() {
    setLedgerEmployee(null);
    setLedger(null);
  }

  function openCreate() {
    setForm(emptyForm());
    setEditing("new");
    setErr("");
  }

  function openEdit(employee: Employee) {
    setForm({
      employeeCode: employee.employeeCode,
      fullName: employee.fullName,
      mobile: employee.mobile,
      workerRole: employee.workerRole,
    });
    setEditing(employee);
    setErr("");
  }

  async function save(e: FormEvent) {
    e.preventDefault();
    setErr("");
    if (editing === "new") await api.createEmployee(form);
    else if (editing) await api.updateEmployee(editing.id, form);
    setMsg(editing === "new" ? "Employee created. Initial password is ChangeMe@123." : "Employee updated");
    setEditing(null);
    setReloadToken((n) => n + 1);
  }

  async function removeOne(employee: Employee) {
    if (!window.confirm(`Delete ${employee.fullName}?`)) return;
    setErr("");
    try {
      await api.deleteEmployee(employee.id);
      setMsg("Employee deleted");
      setReloadToken((n) => n + 1);
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "delete failed");
    }
  }

  async function removeSelected(ids: string[], clear: () => void) {
    if (!window.confirm(`Delete ${ids.length} selected employee${ids.length === 1 ? "" : "s"}?`)) return;
    setErr("");
    const res = await api.deleteEmployees(ids);
    if (res.errors?.length) setErr(res.errors.map((item) => item.error).join("; "));
    setMsg(`Deleted ${res.deleted}`);
    clear();
    setReloadToken((n) => n + 1);
  }

  return (
    <>
      <PageHeader title="Employees" subtitle="New accounts start with password ChangeMe@123. Sort and filter from each column header." />
      <Alert tone="ok">{msg}</Alert>
      <Alert>{err}</Alert>
      <div className="card">
        <div className="card-body">
          <ServerTable
            columns={columns}
            reloadToken={reloadToken}
            fetchPage={(query) => api.listEmployeesPage(query)}
            onError={setErr}
            toolbar={({ selected, clear }) => (
              <>
                <Button type="button" onClick={openCreate}>
                  Add employee
                </Button>
                <Button type="button" variant="danger" disabled={selected.length === 0} onClick={() => removeSelected(selected, clear).catch((ex: Error) => setErr(ex.message))}>
                  Delete selected{selected.length ? ` (${selected.length})` : ""}
                </Button>
              </>
            )}
          />
        </div>
      </div>
      {editing && (
        <Modal title={editing === "new" ? "Add employee" : "Edit employee"} onClose={() => setEditing(null)}>
          <form onSubmit={(e) => save(e).catch((ex: Error) => setErr(ex.message))}>
            <Alert>{err}</Alert>
            <div className="form-grid">
              <Field label="Code">
                <Input value={form.employeeCode} onChange={(e) => setForm({ ...form, employeeCode: e.target.value })} required />
              </Field>
              <Field label="Name">
                <Input value={form.fullName} onChange={(e) => setForm({ ...form, fullName: e.target.value })} required />
              </Field>
              <Field label="Mobile">
                <Input value={form.mobile} onChange={(e) => setForm({ ...form, mobile: e.target.value })} required />
              </Field>
              <Field label="Role">
                <Select value={form.workerRole} onChange={(e) => setForm({ ...form, workerRole: e.target.value })}>
                  <option value="installer">installer</option>
                  <option value="helper">helper</option>
                  <option value="office">office</option>
                </Select>
              </Field>
            </div>
            <div className="modal-actions">
              <Button type="submit">{editing === "new" ? "Create employee" : "Save changes"}</Button>
              <Button className="modal-close-button" type="button" variant="ghost" onClick={() => setEditing(null)}>Close</Button>
            </div>
          </form>
        </Modal>
      )}
      {ledgerEmployee && (
        <Modal title={`Ledger — ${ledgerEmployee.fullName}`} onClose={closeLedger}>
          <p className="muted">Employee code: {ledgerEmployee.employeeCode}</p>
          <Alert>{err}</Alert>
          {ledgerLoading ? (
            <div className="empty">Loading ledger…</div>
          ) : ledger ? (
            <>
              <div className="balance-pill">
                <span>Current balance</span>
                <strong>{inr(ledger.balancePaise)}</strong>
              </div>
              <Table headers={["Date", "Entry", "Description", "Amount", "Balance"]} empty="No ledger entries yet.">
                {ledger.entries.map((entry, index) => (
                  <tr key={entry.id ?? `${entry.type}-${entry.occurredAt ?? index}`}>
                    <td>{entry.occurredAt ? new Date(entry.occurredAt).toLocaleDateString() : "—"}</td>
                    <td>{entry.type}</td>
                    <td>{entry.description}</td>
                    <td className="num">{inr(entry.amountPaise)}</td>
                    <td className="num">{inr(entry.balancePaise)}</td>
                  </tr>
                ))}
              </Table>
            </>
          ) : null}
          <div className="modal-actions">
            <Button className="modal-close-button" type="button" variant="ghost" onClick={closeLedger}>Close</Button>
          </div>
        </Modal>
      )}
    </>
  );
}
