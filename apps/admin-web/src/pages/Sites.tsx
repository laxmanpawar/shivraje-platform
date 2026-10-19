import { useState, type ChangeEvent, type FormEvent } from "react";
import { api } from "../shared/api";
import type { Site } from "../shared/api/types";
import { ActionIcon, Alert, Badge, Button, Field, IconButton, Input, Modal, PageHeader, Select, ServerTable, type ServerColumn } from "../shared/ui";

const CAPACITIES = ["3HP", "5HP", "7.5HP", "10HP"];

function formatDate(value?: string | null) {
  if (!value) return "—";
  const date = new Date(`${value}T00:00:00`);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString();
}
const STATUSES = ["", "UNASSIGNED", "ASSIGNED", "IN_PROGRESS", "BLOCKED", "COMPLETED", "APPROVED", "CANCELLED"];

type SiteForm = {
  projectNo: string;
  beneficiaryId: string;
  beneficiaryName: string;
  contactNo: string;
  city: string;
  tehsil: string;
  address: string;
  completionDate: string;
  aging: string;
  pumpCapacity: string;
};

const emptyForm = (): SiteForm => ({
  projectNo: "",
  beneficiaryId: "",
  beneficiaryName: "",
  contactNo: "",
  city: "",
  tehsil: "",
  address: "",
  completionDate: "",
  aging: "",
  pumpCapacity: "3HP",
});

function fromSite(site: Site): SiteForm {
  return {
    projectNo: site.projectNo ?? "",
    beneficiaryId: site.beneficiaryId,
    beneficiaryName: site.beneficiaryName,
    contactNo: site.contactNo ?? "",
    city: site.city ?? "",
    tehsil: site.tehsil ?? "",
    address: site.address ?? "",
    completionDate: site.completionDate ?? "",
    aging: site.aging == null ? "" : String(site.aging),
    pumpCapacity: site.pumpCapacity || "3HP",
  };
}

function payload(form: SiteForm) {
  return {
    ...form,
    aging: form.aging === "" ? null : Number(form.aging),
  };
}

export default function SitesPage() {
  const [status, setStatus] = useState("");
  const [reloadToken, setReloadToken] = useState(0);
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState<Site | null | "new">(null);
  const [form, setForm] = useState<SiteForm>(emptyForm());

  const columns: Array<ServerColumn<Site>> = [
    {
      data: "projectNo",
      name: "projectNo",
      title: "Project",
      slot: (row) => <a href={`/sites/${row.id}`}>{row.projectNo || "Open site"}</a>,
    },
    {
      data: "beneficiaryName",
      name: "beneficiaryName",
      title: "Beneficiary",
      slot: (row) => (
        <>
          <div>{row.beneficiaryName}</div>
          <div className="muted">{row.beneficiaryId}</div>
        </>
      ),
    },
    { data: "address", name: "address", title: "Address", slot: (row) => <>{row.address || "—"}</> },
    { data: "completionDate", name: "completionDate", title: "Completion date", slot: (row) => <>{formatDate(row.completionDate)}</> },
    { data: "pumpCapacity", name: "pumpCapacity", title: "Pump capacity" },
    { data: "status", name: "status", title: "Status", slot: (row) => <Badge status={row.status} /> },
    {
      data: "id",
      name: "actions",
      title: "Actions",
      orderable: false,
      searchable: false,
      slot: (row) => (
        <div className="row-actions">
          <a className="icon-action" href={`/sites/${row.id}`} aria-label="Assign team or view site" title="Assign team or view site">
            <ActionIcon name="team" />
          </a>
          <IconButton icon="edit" label="Edit site" onClick={() => openEdit(row)} />
          <IconButton icon="delete" label="Delete site" variant="danger" onClick={() => removeOne(row)} />
        </div>
      ),
    },
  ];

  function openCreate() {
    setForm(emptyForm());
    setEditing("new");
    setErr("");
  }

  function openEdit(site: Site) {
    setForm(fromSite(site));
    setEditing(site);
    setErr("");
  }

  async function onFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    setErr("");
    setMsg("");
    try {
      const res = await api.importSites(file);
      setMsg(`Imported: ${res.upserted} upserted, ${res.errors} errors`);
      setReloadToken((n) => n + 1);
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "import failed");
    }
  }

  async function importHistory(file: File) {
    setBusy(true);
    setErr("");
    setMsg("");
    try {
      const res = await api.importHistory(file);
      setMsg(
        `History import: ${res.employeesCreated} employees created, ${res.employeesUpdated} updated, ${res.sitesCreated} sites created, ${res.sitesMatched} matched, ${res.assignments} assignments, ${res.assignmentsUpdated} wages updated, ${res.payments} payments.`,
      );
      setReloadToken((n) => n + 1);
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "history import failed");
    } finally {
      setBusy(false);
    }
  }

  async function onHistoryFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    await importHistory(file);
  }

  async function downloadTemplate() {
    setBusy(true);
    setErr("");
    try {
      await api.downloadSiteTemplate();
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "template download failed");
    } finally {
      setBusy(false);
    }
  }

  async function save(e: FormEvent) {
    e.preventDefault();
    setErr("");
    const body = payload(form);
    if (editing === "new") await api.createSite(body);
    else if (editing) await api.updateSite(editing.id, body);
    setEditing(null);
    setMsg(editing === "new" ? "Site created" : "Site updated");
    setReloadToken((n) => n + 1);
  }

  async function removeOne(site: Site) {
    if (!window.confirm(`Delete ${site.beneficiaryName}?`)) return;
    setErr("");
    try {
      await api.deleteSite(site.id);
      setMsg("Site deleted");
      setReloadToken((n) => n + 1);
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "delete failed");
    }
  }

  async function removeSelected(ids: string[], clear: () => void) {
    if (!window.confirm(`Delete ${ids.length} selected site${ids.length === 1 ? "" : "s"}?`)) return;
    setErr("");
    const res = await api.deleteSites(ids);
    if (res.errors?.length) setErr(res.errors.map((item) => item.error).join("; "));
    setMsg(`Deleted ${res.deleted}`);
    clear();
    setReloadToken((n) => n + 1);
  }

  return (
    <>
      <PageHeader title="Sites" subtitle="Import matches rows by beneficiary id. Sort and filter from each column header." />
      <div className="toolbar">
        <Select value={status} onChange={(e) => setStatus(e.target.value)} aria-label="Status">
          {STATUSES.map((s) => (
            <option key={s || "all"} value={s}>
              {s || "All statuses"}
            </option>
          ))}
        </Select>
        <Button variant="ghost" type="button" disabled={busy} onClick={() => downloadTemplate()}>
          {busy ? "Preparing…" : "Download template"}
        </Button>
        <label className="btn btn-ghost" style={{ cursor: "pointer" }}>
          Import sheet
          <input type="file" accept=".csv,.xlsx" hidden onChange={onFile} />
        </label>
        <label className="btn btn-ghost" style={{ cursor: "pointer" }}>
          Import history
          <input type="file" accept=".xlsx" hidden onChange={onHistoryFile} />
        </label>
      </div>
      <Alert tone="ok">{msg}</Alert>
      <Alert>{err}</Alert>
      <div className="card">
        <div className="card-body">
          <ServerTable
            columns={columns}
            extra={{ status }}
            reloadToken={reloadToken}
            fetchPage={(query) => api.listSites(query)}
            onError={setErr}
            toolbar={({ selected, clear }) => (
              <>
                <Button type="button" onClick={openCreate}>
                  Add site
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
        <Modal title={editing === "new" ? "Add site" : "Edit site"} onClose={() => setEditing(null)}>
          <form onSubmit={(e) => save(e).catch((ex: Error) => setErr(ex.message))}>
            <Alert>{err}</Alert>
            <div className="form-grid">
              <Field label="Project no">
                <Input value={form.projectNo} onChange={(e) => setForm({ ...form, projectNo: e.target.value })} />
              </Field>
              <Field label="Beneficiary id">
                <Input value={form.beneficiaryId} onChange={(e) => setForm({ ...form, beneficiaryId: e.target.value })} required />
              </Field>
              <Field label="Beneficiary name">
                <Input value={form.beneficiaryName} onChange={(e) => setForm({ ...form, beneficiaryName: e.target.value })} required />
              </Field>
              <Field label="Contact">
                <Input value={form.contactNo} onChange={(e) => setForm({ ...form, contactNo: e.target.value })} />
              </Field>
              <Field label="Tehsil">
                <Input value={form.tehsil} onChange={(e) => setForm({ ...form, tehsil: e.target.value })} />
              </Field>
              <Field label="Address">
                <Input value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
              </Field>
              <Field label="Completion date">
                <Input type="date" value={form.completionDate} onChange={(e) => setForm({ ...form, completionDate: e.target.value })} />
              </Field>
              <Field label="Pump capacity">
                <Select value={form.pumpCapacity} onChange={(e) => setForm({ ...form, pumpCapacity: e.target.value })}>
                  {CAPACITIES.map((cap) => (
                    <option key={cap}>{cap}</option>
                  ))}
                </Select>
              </Field>
            </div>
            <div className="modal-actions">
              <Button type="submit">{editing === "new" ? "Create site" : "Save changes"}</Button>
            </div>
          </form>
        </Modal>
      )}
    </>
  );
}
