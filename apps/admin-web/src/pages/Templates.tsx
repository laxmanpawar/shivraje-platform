import { useEffect, useMemo, useState, type FormEvent } from "react";
import { api } from "../shared/api";
import type { RateRule, RateTemplate } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Button, Field, IconButton, Input, Modal, PageHeader } from "../shared/ui";

const CAPACITIES = ["3HP", "5HP", "7.5HP", "10HP"];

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
  const [templates, setTemplates] = useState<RateTemplate[]>([]);
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    api.listTemplates()
      .then(setTemplates)
      .catch((error: Error) => setErr(error.message))
      .finally(() => setLoading(false));
  }, [reloadToken]);

  const filteredTemplates = useMemo(() => {
    const query = search.trim().toLowerCase();
    if (!query) return templates;
    return templates.filter((template) => template.name.toLowerCase().includes(query));
  }, [search, templates]);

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
      <PageHeader title="Rate cards" subtitle="Compare default installer and helper wages by pump capacity. Edits create a new version; existing assignments keep their snapshot." />
      <Alert tone="ok">{msg}</Alert>
      <Alert>{err}</Alert>
      <div className="card">
        <div className="card-body">
          <div className="rate-card-toolbar">
            <Input
              aria-label="Search rate cards"
              placeholder="Search rate cards"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
            />
            <Button type="button" onClick={openCreate}>Add rate card</Button>
          </div>
          <div className="table-wrap">
            <table className="data-table rate-card-table">
              <thead>
                <tr>
                  <th rowSpan={2} scope="col">Rate card</th>
                  {CAPACITIES.map((capacity) => (
                    <th key={capacity} colSpan={2} scope="colgroup">{capacity} wages</th>
                  ))}
                  <th rowSpan={2} scope="col">Version</th>
                  <th rowSpan={2} scope="col">Actions</th>
                </tr>
                <tr>
                  {CAPACITIES.flatMap((capacity) => [
                    <th key={`${capacity}-installer`} scope="col">Installer</th>,
                    <th key={`${capacity}-helper`} scope="col">Helper</th>,
                  ])}
                </tr>
              </thead>
              <tbody>
                {loading ? (
                  <tr><td className="empty" colSpan={11}>Loading rate cards…</td></tr>
                ) : filteredTemplates.length === 0 ? (
                  <tr><td className="empty" colSpan={11}>{search ? "No rate cards match your search." : "No rate cards yet."}</td></tr>
                ) : filteredTemplates.map((template) => (
                  <tr key={template.id}>
                    <th scope="row">{template.name}</th>
                    {CAPACITIES.flatMap((capacity) => {
                      const rule = template.rules?.find((item) => item.capacity === capacity);
                      const defaultInstallerWage = rule ? rule.sitePoolPaise - rule.helperSharePaise : null;
                      return [
                        <td key={`${capacity}-installer`} className="num">
                          {defaultInstallerWage === null ? "—" : inr(defaultInstallerWage)}
                        </td>,
                        <td key={`${capacity}-helper`} className="num">
                          {rule ? inr(rule.helperSharePaise) : "—"}
                        </td>,
                      ];
                    })}
                    <td className="num">v{template.version}</td>
                    <td>
                      <div className="row-actions">
                        <IconButton icon="edit" label={`Edit ${template.name}`} onClick={() => openEdit(template)} />
                        <IconButton icon="delete" label={`Delete ${template.name}`} variant="danger" onClick={() => remove(template)} />
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="rate-card-note">
            Installer wages shown assume one installer and one helper. Actual installer earnings use the remaining site pool and may be divided among assigned installers; overrides can be set during assignment.
          </p>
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
              <Button className="modal-close-button" type="button" variant="ghost" onClick={() => setEditing(null)}>Close</Button>
            </div>
          </form>
        </Modal>
      )}
    </>
  );
}
