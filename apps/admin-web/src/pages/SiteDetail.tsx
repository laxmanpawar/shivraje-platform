import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { api } from "../shared/api";
import type { Employee, RateTemplate, Site, StatusHistory, TeamMember, WagePreview } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Badge, Button, Card, Field, Input, PageHeader, Select, Spinner, Table } from "../shared/ui";

export default function SiteDetailPage() {
  const { id } = useParams();
  const [site, setSite] = useState<Site | null>(null);
  const [team, setTeam] = useState<TeamMember[]>([]);
  const [history, setHistory] = useState<StatusHistory[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [templates, setTemplates] = useState<RateTemplate[]>([]);
  const [installerId, setInstallerId] = useState("");
  const [helperIds, setHelperIds] = useState<string[]>([]);
  const [templateVersionId, setTemplateVersionId] = useState("");
  const [preview, setPreview] = useState<WagePreview | null>(null);
  const [reason, setReason] = useState("");
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");

  async function load() {
    if (!id) return;
    const data = await api.getSite(id);
    setSite(data.site);
    setTeam(data.team ?? []);
    setHistory(data.history ?? []);
  }

  useEffect(() => {
    load().catch((e: Error) => setErr(e.message));
    api.listEmployees().then(setEmployees);
    api.listTemplates().then((t) => {
      setTemplates(t);
      if (t[0]) setTemplateVersionId(t[0].currentVersionId);
    });
  }, [id]);

  async function previewWage() {
    if (!site) return;
    setPreview(await api.wagePreview({ templateVersionId, capacity: site.pumpCapacity ?? "", helperIds }));
  }

  async function assign() {
    if (!id) return;
    setErr("");
    await api.assignSite(id, { templateVersionId, installerId, helperIds });
    setMsg("Team assigned with rate snapshot");
    await load();
  }

  async function act(action: "approve" | "reject" | "block" | "resume", body?: object) {
    if (!id) return;
    setErr("");
    await api.siteAction(id, action, body);
    setMsg(`${action} saved`);
    await load();
  }

  if (!site) return <Spinner />;
  const pool = team[0];
  const canAssign = ["UNASSIGNED", "ASSIGNED", "CANCELLED"].includes(site.status);

  return (
    <>
      <PageHeader
        title={site.beneficiaryName}
        subtitle={`Project ${site.projectNo ?? "—"} · ${site.beneficiaryId} · ${site.pumpCapacity ?? ""}`}
        actions={<Badge status={site.status} />}
      />
      <Alert>{err}</Alert>
      <Alert tone="ok">{msg}</Alert>
      <div className="grid cols-2">
        <Card title="Site">
          <div className="meta-grid">
            <div>
              <span>Contact</span>
              <strong>{site.contactNo ?? "—"}</strong>
            </div>
            <div>
              <span>Pump capacity</span>
              <strong>{site.pumpCapacity || "—"}</strong>
            </div>
            <div>
              <span>Location</span>
              <strong>{[site.city, site.tehsil].filter(Boolean).join(", ") || "—"}</strong>
            </div>
            <div>
              <span>Aging</span>
              <strong>{site.aging ?? "—"}</strong>
            </div>
          </div>
          <p className="muted">{site.address || "No address on file"} · completion {site.completionDate ?? "not set"}</p>
          {pool && (
            <p>
              Snapshot pool {inr(pool.sitePoolPaise)} · helper share {inr(pool.helperSharePaise)}
            </p>
          )}
          <h3 className="card-title">Team (estimated until approved)</h3>
          <Table headers={["Role", "Name", "Amount"]}>
            {team.map((t) => (
              <tr key={t.employeeId}>
                <td>{t.role}</td>
                <td>{t.fullName}</td>
                <td>{inr(t.earningPaise)}</td>
              </tr>
            ))}
          </Table>
        </Card>
        <Card title="Actions">
          {canAssign && (
            <>
              <Field label="Rate template">
                <Select value={templateVersionId} onChange={(e) => setTemplateVersionId(e.target.value)}>
                  {templates.map((t) => (
                    <option key={t.currentVersionId} value={t.currentVersionId}>
                      {t.name} v{t.version}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field label="Installer">
                <Select value={installerId} onChange={(e) => setInstallerId(e.target.value)}>
                  <option value="">Select</option>
                  {employees
                    .filter((e) => e.workerRole === "installer")
                    .map((e) => (
                      <option key={e.id} value={e.id}>
                        {e.fullName}
                      </option>
                    ))}
                </Select>
              </Field>
              <div className="field">
                Helpers
                <div className="checks">
                {employees
                  .filter((e) => e.workerRole === "helper")
                  .map((e) => (
                    <label key={e.id}>
                      <input
                        type="checkbox"
                        checked={helperIds.includes(e.id)}
                        onChange={() => setHelperIds((cur) => (cur.includes(e.id) ? cur.filter((x) => x !== e.id) : [...cur, e.id]))}
                      />{" "}
                      {e.fullName}
                    </label>
                    ))}
                </div>
              </div>
              <div className="actions">
                <Button variant="ghost" type="button" onClick={() => previewWage().catch((e: Error) => setErr(e.message))}>
                  Preview wages
                </Button>
                <Button variant="accent" type="button" onClick={() => assign().catch((e: Error) => setErr(e.message))}>
                  Assign
                </Button>
              </div>
              {preview && (
                <p>
                  Pool {inr(preview.sitePoolPaise)} · installer {inr(preview.installerEarningPaise)} · helpers {inr(preview.helperTotalPaise)}
                </p>
              )}
            </>
          )}
          {site.status === "COMPLETED" && (
            <>
              <Button variant="ok" onClick={() => act("approve").catch((e: Error) => setErr(e.message))}>
                Approve &amp; post earnings
              </Button>
              <Field label="Reject reason">
                <Input value={reason} onChange={(e) => setReason(e.target.value)} />
              </Field>
              <Button variant="danger" onClick={() => act("reject", { reason }).catch((e: Error) => setErr(e.message))}>
                Reject
              </Button>
            </>
          )}
          {site.status === "IN_PROGRESS" && (
            <>
              <Field label="Block reason">
                <Input value={reason} onChange={(e) => setReason(e.target.value)} />
              </Field>
              <Button variant="danger" onClick={() => act("block", { reason }).catch((e: Error) => setErr(e.message))}>
                Mark blocked
              </Button>
            </>
          )}
          {site.status === "BLOCKED" && (
            <Button onClick={() => act("resume", { reason: "resumed" }).catch((e: Error) => setErr(e.message))}>Resume</Button>
          )}
        </Card>
      </div>
      <div style={{ marginTop: 14 }}>
        <Card title="Status history">
          <Table headers={["Transition", "Reason", "When"]}>
            {history.map((h, i) => (
              <tr key={i}>
                <td>
                  {h.from || "—"} → {h.to}
                </td>
                <td>{h.reason}</td>
                <td>{h.at ? new Date(h.at).toLocaleString() : ""}</td>
              </tr>
            ))}
          </Table>
        </Card>
      </div>
    </>
  );
}
