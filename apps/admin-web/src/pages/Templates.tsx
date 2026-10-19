import { useState, type FormEvent } from "react";
import { api } from "../shared/api";
import type { RateRule, RateTemplate } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Button, Field, IconButton, Input, Modal, PageHeader, ServerTable, type ServerColumn } from "../shared/ui";

const emptyRules = (): RateRule[] => [
  { capacity: "3HP", sitePoolPaise: 230000, helperSharePaise: 50000 },
  { capacity: "5HP", sitePoolPaise: 280000, helperSharePaise: 65000 },
  { capacity: "7.5HP", sitePoolPaise: 330000, helperSharePaise: 80000 },
  { capacity: "10HP", sitePoolPaise: 380000, helperSharePaise: 95000 },
];

export default function TemplatesPage() {
  const [name, setName] = useState("");
  const [rules, setRules] = useState<RateRule[]>(emptyRules());
  const [editing, setEditing] = useState<RateTemplate | "new" | null>(null);
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [reloadToken, setReloadToken] = useState(0);

  const columns: Array<ServerColumn<RateTemplate>> = [
    { data: "name", name: "name", title: "Name" },
    { data: "version", name: "version", title: "Version" },
    {
      data: "id",
      name: "rules",
      title: "Rates",
      orderable: false,
      slot: (row) => (
        <div className="rate-lines">
          {(row.rules ?? []).map((rule) => (
            <span key={rule.capacity}>
              {rule.capacity} {inr(rule.sitePoolPaise)} pool / {inr(rule.helperSharePaise)} helper
            </span>
          ))}
        </div>
      ),
    },
    {
      data: "id",
      name: "actions",
      title: "Actions",
      orderable: false,
      searchable: false,
      slot: (row) => (
        <div className="row-actions">
          <IconButton icon="edit" label="Edit rate card" onClick={() => openEdit(row)} />
          <IconButton icon="delete" label="Delete rate card" variant="danger" onClick={() => remove(row)} />
        </div>
      ),
    },
  ];

  function openCreate() {
    setName("");
    setRules(emptyRules());
    setEditing("new");
    setErr("");
  }

  function openEdit(template: RateTemplate) {
    setName(template.name);
    setRules(template.rules?.length ? template.rules.map((rule) => ({ ...rule })) : emptyRules());
    setEditing(template);
    setErr("");
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setErr("");
    const body = { name, rules };
    if (editing === "new") await api.createTemplate(body);
    else if (editing) await api.updateTemplate(editing.id, body);
    setName("");
    setRules(emptyRules());
    setEditing(null);
    setMsg(editing === "new" ? "Rate card created" : "Rate card updated. Existing assignments retain their prior version.");
    setReloadToken((n) => n + 1);
  }

  async function remove(template: RateTemplate) {
    if (!window.confirm(`Delete rate card "${template.name}"? Rate cards with assignment history cannot be deleted.`)) return;
    setErr("");
    try {
      await api.deleteTemplate(template.id);
      setMsg("Rate card deleted");
      setReloadToken((n) => n + 1);
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : "delete failed");
    }
  }

  return (
    <>
      <PageHeader title="Rate cards" subtitle="Each capacity has a site pool and one helper share. Edits create a new version so existing assignments keep their snapshot." />
      <Alert tone="ok">{msg}</Alert>
      <Alert>{err}</Alert>
      <div className="card">
        <div className="card-body">
          <ServerTable
            columns={columns}
            selectable={false}
            defaultOrder={{ name: "name", dir: "asc" }}
            reloadToken={reloadToken}
            fetchPage={(query) => api.listTemplatesPage(query)}
            onError={setErr}
            toolbar={() => (
              <Button type="button" onClick={openCreate}>
                Add rate card
              </Button>
            )}
          />
        </div>
      </div>
      {editing && (
        <Modal title={editing === "new" ? "Add rate card" : "Edit rate card"} onClose={() => setEditing(null)}>
          <form onSubmit={(e) => onSubmit(e).catch((ex: Error) => setErr(ex.message))}>
            <Alert>{err}</Alert>
            <Field label="Name">
              <Input value={name} onChange={(e) => setName(e.target.value)} required />
            </Field>
            <div className="split-inputs split-head">
              <span>Capacity</span>
              <span>Site pool (₹)</span>
              <span>Helper share (₹)</span>
            </div>
            {rules.map((rule, i) => (
              <div key={rule.capacity} className="split-inputs">
                <strong>{rule.capacity}</strong>
                <Input
                  type="number"
                  value={rule.sitePoolPaise / 100}
                  onChange={(e) => {
                    const next = [...rules];
                    next[i] = { ...rule, sitePoolPaise: Number(e.target.value) * 100 };
                    setRules(next);
                  }}
                />
                <Input
                  type="number"
                  value={rule.helperSharePaise / 100}
                  onChange={(e) => {
                    const next = [...rules];
                    next[i] = { ...rule, helperSharePaise: Number(e.target.value) * 100 };
                    setRules(next);
                  }}
                />
              </div>
            ))}
            <div className="modal-actions">
              <Button type="submit">{editing === "new" ? "Create rate card" : "Save new version"}</Button>
            </div>
          </form>
        </Modal>
      )}
    </>
  );
}
