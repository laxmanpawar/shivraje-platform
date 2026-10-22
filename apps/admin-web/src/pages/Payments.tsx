import { useEffect, useState, type FormEvent } from "react";
import { useSearchParams } from "react-router-dom";
import { api } from "../shared/api";
import type { Employee, PaymentRow } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Button, Field, IconButton, Input, Modal, PageHeader, Select, ServerTable, type ServerColumn } from "../shared/ui";

const METHODS = ["CASH", "UPI", "BANK_TRANSFER", "CHEQUE", "OTHER"];

export default function PaymentsPage() {
  const [params] = useSearchParams();
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [editing, setEditing] = useState<PaymentRow | "new" | null>(null);
  const [employeeId, setEmployeeId] = useState(params.get("employeeId") ?? "");
  const [amount, setAmount] = useState("");
  const [method, setMethod] = useState("CASH");
  const [description, setDescription] = useState("");
  const [reference, setReference] = useState("");
  const [occurredAt, setOccurredAt] = useState("");
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [reloadToken, setReloadToken] = useState(0);

  useEffect(() => {
    api.listEmployees().then((list) => {
      setEmployees(list);
      setEmployeeId((cur) => cur || params.get("employeeId") || list[0]?.id || "");
    });
  }, [params]);

  const columns: Array<ServerColumn<PaymentRow>> = [
    { data: "fullName", name: "fullName", title: "Employee" },
    {
      data: "occurredAt",
      name: "occurredAt",
      title: "Date",
      slot: (row) => <>{row.occurredAt ? new Date(row.occurredAt).toLocaleDateString() : ""}</>,
    },
    { data: "employeeCode", name: "employeeCode", title: "Code" },
    { data: "amountPaise", name: "amountPaise", title: "Amount", slot: (row) => <>{inr(row.amountPaise)}</> },
    { data: "method", name: "method", title: "Method" },
    { data: "description", name: "description", title: "Description" },
    { data: "reference", name: "reference", title: "Reference", slot: (row) => <>{row.reference || "—"}</> },
    {
      data: "id",
      name: "actions",
      title: "Actions",
      orderable: false,
      searchable: false,
      slot: (row) => (
        <div className="row-actions">
          <IconButton icon="edit" label="Edit payment" onClick={() => openEdit(row)} />
          <IconButton icon="delete" label="Delete payment" variant="danger" onClick={() => remove(row)} />
        </div>
      ),
    },
  ];

  function openCreate() {
    setEmployeeId(params.get("employeeId") ?? employees[0]?.id ?? "");
    setAmount("");
    setMethod("CASH");
    setDescription("");
    setReference("");
    setOccurredAt("");
    setEditing("new");
    setErr("");
  }

  function openEdit(payment: PaymentRow) {
    setEmployeeId(payment.employeeId);
    setAmount(String(payment.amountPaise / 100));
    setMethod(payment.method);
    setDescription(payment.description);
    setReference(payment.reference ?? "");
    setOccurredAt(payment.occurredAt.slice(0, 10));
    setEditing(payment);
    setErr("");
  }

  async function save(e: FormEvent) {
    e.preventDefault();
    setErr("");
    const body = {
      employeeId,
      amountPaise: Math.round(Number(amount) * 100),
      method,
      description,
      reference,
      occurredAt: occurredAt || undefined,
    };
    if (editing === "new") await api.createPayment(body);
    else if (editing) await api.updatePayment(editing.id, body);
    setDescription("");
    setReference("");
    setAmount("");
    setOccurredAt("");
    setEditing(null);
    setMsg(editing === "new" ? "Payment created" : "Payment updated");
    setReloadToken((n) => n + 1);
  }

  async function remove(payment: PaymentRow) {
    if (!window.confirm(`Delete the ${inr(payment.amountPaise)} payment for ${payment.fullName}?`)) return;
    setErr("");
    try {
      await api.deletePayment(payment.id);
      setMsg("Payment deleted");
      setReloadToken((n) => n + 1);
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "delete failed");
    }
  }

  return (
    <>
      <PageHeader title="Payments" subtitle="Every payment across the crew, newest first. Sort and filter from the column headers." />
      <Alert tone="ok">{msg}</Alert>
      <Alert>{err}</Alert>
      <div className="card">
        <div className="card-body">
          <ServerTable
            columns={columns}
            selectable={false}
            defaultOrder={{ name: "occurredAt", dir: "desc" }}
            reloadToken={reloadToken}
            fetchPage={(query) => api.listPayments(query)}
            onError={setErr}
            toolbar={() => (
              <Button type="button" onClick={openCreate}>
                Add payment
              </Button>
            )}
          />
        </div>
      </div>
      {editing && (
        <Modal title={editing === "new" ? "Add payment" : "Edit payment"} onClose={() => setEditing(null)}>
          <form onSubmit={(e) => save(e).catch((ex: Error) => setErr(ex.message))}>
            <Alert>{err}</Alert>
            <div className="form-grid">
              <Field label="Employee">
                <Select value={employeeId} onChange={(e) => setEmployeeId(e.target.value)} required>
                  {employees.map((person) => (
                    <option key={person.id} value={person.id}>
                      {person.fullName} ({person.employeeCode})
                    </option>
                  ))}
                </Select>
              </Field>
              <Field label="Amount (₹)">
                <Input type="number" min="1" step="1" value={amount} onChange={(e) => setAmount(e.target.value)} required />
              </Field>
              <Field label="Method">
                <Select value={method} onChange={(e) => setMethod(e.target.value)}>
                  {METHODS.map((item) => (
                    <option key={item}>{item}</option>
                  ))}
                </Select>
              </Field>
              <Field label="Date">
                <Input type="date" value={occurredAt} onChange={(e) => setOccurredAt(e.target.value)} />
              </Field>
              <Field label="Description">
                <Input value={description} onChange={(e) => setDescription(e.target.value)} required />
              </Field>
              <Field label="Reference">
                <Input value={reference} onChange={(e) => setReference(e.target.value)} />
              </Field>
            </div>
            <div className="modal-actions">
              <Button type="submit">{editing === "new" ? "Create payment" : "Save changes"}</Button>
              <Button className="modal-close-button" type="button" variant="ghost" onClick={() => setEditing(null)}>Close</Button>
            </div>
          </form>
        </Modal>
      )}
    </>
  );
}
