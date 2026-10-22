import { useState, type FormEvent } from "react";
import { api } from "../shared/api";
import type { Employee } from "../shared/api/types";
import { Alert, Badge, Button, Field, IconButton, Input, Modal, PageHeader, Select, ServerTable, type ServerColumn } from "../shared/ui";

type EmployeeForm = { employeeCode: string; fullName: string; mobile: string; workerRole: string };

const emptyForm = (): EmployeeForm => ({ employeeCode: "", fullName: "", mobile: "", workerRole: "helper" });

export default function EmployeesPage() {
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [reloadToken, setReloadToken] = useState(0);
  const [editing, setEditing] = useState<Employee | null | "new">(null);
  const [form, setForm] = useState<EmployeeForm>(emptyForm());

  const columns: Array<ServerColumn<Employee>> = [
    { data: "employeeCode", name: "employeeCode", title: "Code" },
    { data: "fullName", name: "fullName", title: "Name" },
    { data: "mobile", name: "mobile", title: "Mobile" },
    { data: "workerRole", name: "workerRole", title: "Role", slot: (row) => <Badge status={row.workerRole} /> },
    {
      data: "id",
      name: "ledger",
      title: "Ledger",
      orderable: false,
      searchable: false,
      slot: (row) => <a href={`/payments?employeeId=${row.id}`}>Open</a>,
    },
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
    </>
  );
}
