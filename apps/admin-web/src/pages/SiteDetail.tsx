import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { api } from "../shared/api";
import { currentUser } from "../shared/auth/session";
import type { Employee, RateTemplate, Site, StatusHistory, TeamMember } from "../shared/api/types";
import { inr } from "../shared/lib/money";
import { Alert, Badge, Button, Card, Field, Input, Modal, PageHeader, Select, Spinner, Table } from "../shared/ui";

export default function SiteDetailPage() {
  const { id } = useParams();
  const [site, setSite] = useState<Site | null>(null);
  const [team, setTeam] = useState<TeamMember[]>([]);
  const [history, setHistory] = useState<StatusHistory[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [employeesLoading, setEmployeesLoading] = useState(true);
  const [templates, setTemplates] = useState<RateTemplate[]>([]);
  const [installerIds, setInstallerIds] = useState<string[]>([]);
  const [installerEarningOverrides, setInstallerEarningOverrides] = useState<string[]>([]);
  const [helperIds, setHelperIds] = useState<string[]>([]);
  const [helperEarningOverrides, setHelperEarningOverrides] = useState<string[]>([]);
  const [templateVersionId, setTemplateVersionId] = useState("");
  const [assignmentOpen, setAssignmentOpen] = useState(false);
  const [completionDate, setCompletionDate] = useState("");
  const [reason, setReason] = useState("");
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [saving, setSaving] = useState(false);
  async function load() {
    if (!id) return;
    const data = await api.getSite(id);
    setSite(data.site);
    setCompletionDate(data.site.completionDate ?? "");
    const currentTeam = data.team ?? [];
    setTeam(currentTeam);
    const assignedInstallers = currentTeam.filter((member) => member.role.toUpperCase() === "INSTALLER").map((member) => member.employeeId);
    setInstallerIds(assignedInstallers);
    setInstallerEarningOverrides(
      currentTeam.filter((member) => member.role.toUpperCase() === "INSTALLER").map((member) => paiseToInput(member.earningPaise)),
    );
    setHelperIds(currentTeam.filter((member) => member.role.toUpperCase() === "HELPER").map((member) => member.employeeId));
    setHelperEarningOverrides(
      currentTeam.filter((member) => member.role.toUpperCase() === "HELPER").map((member) => paiseToInput(member.earningPaise)),
    );
    if (currentTeam[0]?.templateVersionId) setTemplateVersionId(currentTeam[0].templateVersionId);
    setHistory(data.history ?? []);
  }

  useEffect(() => {
    load().catch((e: Error) => setErr(e.message));
    api.listEmployees()
      .then(setEmployees)
      .catch((e: Error) => setErr(e.message))
      .finally(() => setEmployeesLoading(false));
    api.listTemplates().then((t) => {
      setTemplates(t);
      if (t[0]) setTemplateVersionId((current) => current || t[0].currentVersionId);
    }).catch((e: Error) => setErr(e.message));
  }, [id]);

  async function assign() {
    if (!id) return;
    setErr("");
    setMsg("");
    setSaving(true);
    try {
      await api.assignSite(id, {
        templateVersionId,
        installerId: installerIds.find(Boolean) ?? "",
        installerIds: installerIds.filter(Boolean),
        installerEarningsPaise: installerWages,
        helperIds: helperIds.filter(Boolean),
        helperEarningsPaise: helperWages,
      });
      setMsg("Team assigned with rate snapshot");
      setAssignmentOpen(false);
      await load();
    } finally {
      setSaving(false);
    }
  }

  function openAssignment() {
    const assignedInstallers = team.filter((member) => member.role.toUpperCase() === "INSTALLER").map((member) => member.employeeId);
    setInstallerIds(assignedInstallers);
    setInstallerEarningOverrides(
      team.filter((member) => member.role.toUpperCase() === "INSTALLER").map((member) => paiseToInput(member.earningPaise)),
    );
    setHelperIds(team.filter((member) => member.role.toUpperCase() === "HELPER").map((member) => member.employeeId));
    setHelperEarningOverrides(
      team.filter((member) => member.role.toUpperCase() === "HELPER").map((member) => paiseToInput(member.earningPaise)),
    );
    if (team[0]?.templateVersionId) setTemplateVersionId(team[0].templateVersionId);
    setErr("");
    setAssignmentOpen(true);
  }

  async function act(action: "approve" | "reject" | "block" | "resume" | "start" | "complete", body?: object) {
    if (!id) return;
    setErr("");
    await api.siteAction(id, action, body);
    setMsg(`${action} saved`);
    await load();
  }

  if (!site) return <Spinner />;
  const pool = team[0];
  const canAssign = ["UNASSIGNED", "ASSIGNED", "CANCELLED", "COMPLETED"].includes(site.status);
  const activeEmployees = employees.filter((employee) => employee.isActive);
  const selectedInstallerIds = installerIds.filter(Boolean);
  const user = currentUser();
  const isAssignedInstaller = user?.role === "installer" && team.some(
    (member) => member.employeeId === user.employeeId && member.role.toUpperCase() === "INSTALLER",
  );
  const canManageWork = user?.role === "admin" || user?.role === "owner" || user?.role === "coordinator" || isAssignedInstaller;
  const selectedTemplate = templates.find((template) => template.currentVersionId === templateVersionId);
  const rateRule = selectedTemplate?.rules?.find((rule) => rule.capacity === site.pumpCapacity);
  const helperWages = helperIds.map((_, index) => {
    const override = helperEarningOverrides[index]?.trim();
    return override ? Math.round(Number(override) * 100) : rateRule?.helperSharePaise ?? 0;
  });
  const helperTotalPaise = helperWages.reduce((total, earning) => total + earning, 0);
  const installerBudgetPaise = (rateRule?.sitePoolPaise ?? 0) - helperTotalPaise;
  const defaultInstallerWages = splitEarning(installerBudgetPaise, selectedInstallerIds.length);
  const installerWages = installerIds.map((_, index) => {
    const override = installerEarningOverrides[index]?.trim();
    return override ? Math.round(Number(override) * 100) : defaultInstallerWages[index] ?? 0;
  });
  const validInstallerWages =
    Boolean(rateRule) &&
    installerWages.every((earning) => Number.isSafeInteger(earning) && earning >= 0) &&
    helperWages.every((earning) => Number.isSafeInteger(earning) && earning >= 0) &&
    installerWages.reduce((total, earning) => total + earning, 0) + helperTotalPaise <= (rateRule?.sitePoolPaise ?? 0);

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
              <tr key={`${t.employeeId}-${t.role}`}>
                <td>{t.role}</td>
                <td>{t.fullName}</td>
                <td>{inr(t.earningPaise)}</td>
              </tr>
            ))}
          </Table>
        </Card>
        <Card title="Actions">
          {canAssign && (
            <Button className="site-assign-action" variant="accent" type="button" disabled={employeesLoading} onClick={openAssignment}>
              {team.length ? "Edit site team" : "Assign team"}
            </Button>
          )}
          {site.status === "ASSIGNED" && canManageWork && (
            <Button onClick={() => act("start").catch((e: Error) => setErr(e.message))}>
              Start work
            </Button>
          )}
          {site.status === "IN_PROGRESS" && canManageWork && (
            <>
              <Field label="Completion date">
                <Input type="date" value={completionDate} onChange={(e) => setCompletionDate(e.target.value)} />
              </Field>
              <Button
                variant="ok"
                disabled={!completionDate}
                onClick={() => act("complete", { completionDate }).catch((e: Error) => setErr(e.message))}
              >
                Mark completed
              </Button>
            </>
          )}
          {["ASSIGNED", "IN_PROGRESS"].includes(site.status) && !canManageWork && (
            <p className="muted">
              {site.status === "ASSIGNED"
                ? "Only the assigned lead installer, owner, or coordinator can start this site."
                : "Only the assigned lead installer, owner, or coordinator can complete this site."}
            </p>
          )}
          {!canAssign && ["APPROVED", "IN_PROGRESS", "BLOCKED"].includes(site.status) && (
            <p className="muted">Team changes are locked while a site is {site.status.toLowerCase()}.</p>
          )}
          {site.status === "COMPLETED" && (
            <>
              <Button className="site-approve-action" variant="ok" onClick={() => act("approve").catch((e: Error) => setErr(e.message))}>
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
      {assignmentOpen && (
        <Modal title={team.length ? "Edit site team" : "Assign site team"} onClose={() => setAssignmentOpen(false)}>
          <div className="form-grid">
            <Field label="Rate template">
              <Select
                value={templateVersionId}
                onChange={(e) => {
                  setTemplateVersionId(e.target.value);
                  setInstallerEarningOverrides(installerIds.map(() => ""));
                  setHelperEarningOverrides(helperIds.map(() => ""));
                }}
              >
                {templates.map((template) => (
                  <option key={template.currentVersionId} value={template.currentVersionId}>
                    {template.name} v{template.version}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
          <section className="assignment-role-list" aria-labelledby="lead-installers-heading">
            <div className="assignment-role-heading">
              <div>
                <h4 id="lead-installers-heading">Lead installers</h4>
                <p className="muted">The installer portion is split evenly between selected leads.</p>
              </div>
              <Button
                type="button"
                variant="ghost"
                disabled={employeesLoading || !activeEmployees.length}
                onClick={() => {
                  setInstallerIds((current) => [...current, ""]);
                  setInstallerEarningOverrides((current) => Array.from({ length: current.length + 1 }, () => ""));
                }}
              >
                + Add lead
              </Button>
            </div>
            {installerIds.map((employeeId, index) => (
              <div className="assignment-worker-row" key={`installer-${index}`}>
                <Select
                  aria-label={`Lead installer ${index + 1}`}
                  required
                  value={employeeId}
                  onChange={(e) =>
                    setInstallerIds((current) => current.map((value, row) => (row === index ? e.target.value : value)))
                  }
                >
                  <option value="">Select employee</option>
                  {activeEmployees.map((employee) => (
                    <option
                      key={employee.id}
                      value={employee.id}
                      disabled={selectedInstallerIds.includes(employee.id) && employee.id !== employeeId}
                    >
                      {employee.fullName} · {employee.workerRole}
                    </option>
                  ))}
                </Select>
                <Field label={`Lead ${index + 1} wage (₹)`}>
                  <Input
                    type="number"
                    min="0"
                    step="0.01"
                    value={installerEarningOverrides[index] || paiseToInput(defaultInstallerWages[index] ?? 0)}
                    onChange={(event) =>
                      setInstallerEarningOverrides((current) =>
                        current.map((value, row) => (row === index ? event.target.value : value)),
                      )
                    }
                    aria-label={`Lead installer ${index + 1} wage override in rupees`}
                  />
                </Field>
                {installerIds.length > 1 && (
                  <Button
                    type="button"
                    variant="ghost"
                    aria-label={`Remove lead installer ${index + 1}`}
                    onClick={() => {
                      setInstallerIds((current) => current.filter((_, row) => row !== index));
                      setInstallerEarningOverrides((current) => current.filter((_, row) => row !== index).map(() => ""));
                    }}
                  >
                    Remove
                  </Button>
                )}
              </div>
            ))}
          </section>
          <section className="assignment-role-list" aria-labelledby="helpers-heading">
            <div className="assignment-role-heading">
              <div>
                <h4 id="helpers-heading">Helpers</h4>
                <p className="muted">Employees can be assigned as a lead, helper, or both.</p>
              </div>
              <Button
                type="button"
                variant="ghost"
                disabled={employeesLoading || !activeEmployees.length}
                onClick={() => {
                  setHelperIds((current) => [...current, ""]);
                  setHelperEarningOverrides((current) => [...current, ""]);
                  setInstallerEarningOverrides(installerIds.map(() => ""));
                }}
              >
                + Add helper
              </Button>
            </div>
            {helperIds.map((employeeId, index) => (
              <div className="assignment-worker-row" key={`helper-${index}`}>
                <Select
                  aria-label={`Helper ${index + 1}`}
                  value={employeeId}
                  onChange={(e) => {
                    setHelperIds((current) => current.map((value, row) => (row === index ? e.target.value : value)));
                    setInstallerEarningOverrides(installerIds.map(() => ""));
                  }}
                >
                  <option value="">Select employee</option>
                  {activeEmployees.map((employee) => (
                    <option
                      key={employee.id}
                      value={employee.id}
                      disabled={helperIds.includes(employee.id) && employee.id !== employeeId}
                    >
                      {employee.fullName} · {employee.workerRole}
                    </option>
                  ))}
                </Select>
                <Field label={`Helper ${index + 1} wage (₹)`}>
                  <Input
                    type="number"
                    min="0"
                    step="0.01"
                    value={helperEarningOverrides[index] || paiseToInput(rateRule?.helperSharePaise ?? 0)}
                    onChange={(event) =>
                      setHelperEarningOverrides((current) =>
                        current.map((value, row) => (row === index ? event.target.value : value)),
                      )
                    }
                    aria-label={`Helper ${index + 1} wage override in rupees`}
                  />
                </Field>
                <Button
                  type="button"
                  variant="ghost"
                  aria-label={`Remove helper ${index + 1}`}
                  onClick={() => {
                    setHelperIds((current) => current.filter((_, row) => row !== index));
                    setHelperEarningOverrides((current) => current.filter((_, row) => row !== index));
                    setInstallerEarningOverrides(installerIds.map(() => ""));
                  }}
                >
                  Remove
                </Button>
              </div>
            ))}
            {helperIds.length === 0 && <p className="muted">No helpers added. Helpers are optional.</p>}
          </section>
          {site.status === "COMPLETED" && (
            <p className="muted">Updating this team returns the site to Assigned. It must be completed again before approval.</p>
          )}
          {rateRule && (
            <p className="assignment-preview">
              Site pool {inr(rateRule.sitePoolPaise)} · lead wages{" "}
              {inr(installerWages.reduce((total, earning) => total + earning, 0))} · helper wages {inr(helperTotalPaise)}
            </p>
          )}
          <Alert>{err}</Alert>
          {!activeEmployees.length && !employeesLoading && <Alert>No active employees are available for assignment.</Alert>}
          {!templates.length && <Alert>No rate templates are available for assignment.</Alert>}
          {!rateRule && <Alert>No rate rule found for this site’s pump capacity.</Alert>}
          {!validInstallerWages && rateRule && (
            <Alert>Lead wage overrides exceed the available installer share or contain an invalid amount.</Alert>
          )}
          <div className="modal-actions">
            <Button
              type="button"
              variant="accent"
              disabled={
                saving ||
                employeesLoading ||
                !templateVersionId ||
                !selectedInstallerIds.length ||
                installerIds.some((id) => !id) ||
                helperIds.some((id) => !id) ||
                selectedInstallerIds.some((id) => !activeEmployees.some((e) => e.id === id)) ||
                helperIds.some((id) => id !== "" && !activeEmployees.some((e) => e.id === id)) ||
                !validInstallerWages
              }
              onClick={() => assign().catch((e: Error) => setErr(e.message))}
            >
              {saving ? "Saving…" : team.length ? "Save team" : "Assign team"}
            </Button>
            <Button className="modal-close-button" type="button" variant="ghost" disabled={saving} onClick={() => setAssignmentOpen(false)}>
              Close
            </Button>
          </div>
        </Modal>
      )}
    </>
  );
}

function splitEarning(totalPaise: number, count: number) {
  if (count < 1 || totalPaise < 0) return [];
  const base = Math.floor(totalPaise / count);
  const remainder = totalPaise % count;
  return Array.from({ length: count }, (_, index) => base + (index < remainder ? 1 : 0));
}

function paiseToInput(paise: number) {
  return (paise / 100).toFixed(2);
}
