import type {
  Dashboard,
  EarningsRow,
  Employee,
  Ledger,
  PaymentRow,
  RateTemplate,
  Site,
  StatusHistory,
  TablePage,
  TableQuery,
  TeamMember,
  User,
  WagePreview,
} from "./types";
import type { HttpGateway } from "./http";

export interface IShivrajeApi {
  login(identifier: string, password: string): Promise<{ accessToken: string; refreshToken: string; user: User }>;
  dashboard(): Promise<Dashboard>;
  listSites(query: TableQuery): Promise<TablePage<Site>>;
  createSite(body: object): Promise<void>;
  updateSite(id: string, body: object): Promise<void>;
  deleteSite(id: string): Promise<void>;
  deleteSites(ids: string[]): Promise<{ deleted: number; errors: Array<{ id: string; error: string }> }>;
  downloadSiteTemplate(): Promise<void>;
  getSite(id: string): Promise<{ site: Site; team: TeamMember[]; history: StatusHistory[] }>;
  importSites(file: File): Promise<{ upserted: number; errors: number }>;
  importHistory(file: File): Promise<{
    employeesCreated: number;
    employeesUpdated: number;
    sitesCreated: number;
    sitesMatched: number;
    assignments: number;
    assignmentsUpdated: number;
    payments: number;
    skipped: number;
  }>;
  assignSite(
    id: string,
    body: {
      templateVersionId: string;
      installerId: string;
      installerIds: string[];
      installerEarningsPaise?: number[];
      helperIds: string[];
      helperEarningsPaise?: number[];
    },
  ): Promise<void>;
  wagePreview(body: { templateVersionId: string; capacity: string; installerCount: number; helperIds: string[] }): Promise<WagePreview>;
  siteAction(id: string, action: "approve" | "reject" | "block" | "resume" | "start" | "complete", body?: object): Promise<void>;
  listEmployees(): Promise<Employee[]>;
  listEmployeesPage(query: TableQuery): Promise<TablePage<Employee>>;
  createEmployee(body: object): Promise<void>;
  updateEmployee(id: string, body: object): Promise<void>;
  deleteEmployee(id: string): Promise<void>;
  deleteEmployees(ids: string[]): Promise<{ deleted: number; errors: Array<{ id: string; error: string }> }>;
  listTemplates(): Promise<RateTemplate[]>;
  listTemplatesPage(query: TableQuery): Promise<TablePage<RateTemplate>>;
  createTemplate(body: object): Promise<void>;
  updateTemplate(id: string, body: object): Promise<void>;
  deleteTemplate(id: string): Promise<void>;
  listPayments(query: TableQuery): Promise<TablePage<PaymentRow>>;
  getLedger(employeeId: string): Promise<Ledger>;
  createPayment(body: object): Promise<void>;
  updatePayment(id: string, body: object): Promise<void>;
  deletePayment(id: string): Promise<void>;
  reportEarnings(): Promise<EarningsRow[]>;
}

export class ShivrajeApi implements IShivrajeApi {
  private readonly http: HttpGateway;
  constructor(http: HttpGateway) {
    this.http = http;
  }

  login(identifier: string, password: string) {
    return this.http.request<{ accessToken: string; refreshToken: string; user: User }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ identifier, password }),
    });
  }
  dashboard() {
    return this.http.request<Dashboard>("/dashboard");
  }
  async listSites(query: TableQuery) {
    const data = await this.http.request<{ sites: Site[]; total: number; totalAll: number }>(tablePath("/sites", query));
    return { rows: data.sites ?? [], total: data.total ?? 0, totalAll: data.totalAll ?? 0 };
  }
  async createSite(body: object) {
    await this.http.request("/sites", { method: "POST", body: JSON.stringify(body) });
  }
  async updateSite(id: string, body: object) {
    await this.http.request(`/sites/${id}`, { method: "PUT", body: JSON.stringify(body) });
  }
  async deleteSite(id: string) {
    await this.http.request(`/sites/${id}`, { method: "DELETE" });
  }
  deleteSites(ids: string[]) {
    return this.http.request<{ deleted: number; errors: Array<{ id: string; error: string }> }>("/sites/bulk-delete", {
      method: "POST",
      body: JSON.stringify({ ids }),
    });
  }
  async downloadSiteTemplate() {
    const blob = await this.http.requestBlob("/sites/import-template");
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "sites-import-template.xlsx";
    a.click();
    URL.revokeObjectURL(url);
  }
  getSite(id: string) {
    return this.http.request<{ site: Site; team: TeamMember[]; history: StatusHistory[] }>(`/sites/${id}`);
  }
  importSites(file: File) {
    const fd = new FormData();
    fd.append("file", file);
    return this.http.request<{ upserted: number; errors: number }>("/sites/imports", { method: "POST", body: fd });
  }
  importHistory(file: File) {
    const fd = new FormData();
    fd.append("file", file);
    return this.http.request<{
      employeesCreated: number;
      employeesUpdated: number;
      sitesCreated: number;
      sitesMatched: number;
      assignments: number;
      assignmentsUpdated: number;
      payments: number;
      skipped: number;
    }>("/history-import", { method: "POST", body: fd });
  }
  async assignSite(
    id: string,
    body: {
      templateVersionId: string;
      installerId: string;
      installerIds: string[];
      installerEarningsPaise?: number[];
      helperIds: string[];
      helperEarningsPaise?: number[];
    },
  ) {
    await this.http.request(`/sites/${id}/assign`, { method: "POST", body: JSON.stringify(body) });
  }
  wagePreview(body: { templateVersionId: string; capacity: string; installerCount: number; helperIds: string[] }) {
    return this.http.request<WagePreview>("/assignments/wage-preview", { method: "POST", body: JSON.stringify(body) });
  }
  async siteAction(id: string, action: "approve" | "reject" | "block" | "resume" | "start" | "complete", body?: object) {
    await this.http.request(`/sites/${id}/${action}`, { method: "POST", body: JSON.stringify(body ?? {}) });
  }
  async listEmployees() {
    const page = await this.listEmployeesPage({ page: 1, pageSize: 1000 });
    return page.rows;
  }
  async listEmployeesPage(query: TableQuery) {
    const data = await this.http.request<{ employees: Employee[]; total: number; totalAll: number }>(tablePath("/employees", query));
    return { rows: data.employees ?? [], total: data.total ?? 0, totalAll: data.totalAll ?? 0 };
  }
  async createEmployee(body: object) {
    await this.http.request("/employees", { method: "POST", body: JSON.stringify(body) });
  }
  async updateEmployee(id: string, body: object) {
    await this.http.request(`/employees/${id}`, { method: "PUT", body: JSON.stringify(body) });
  }
  async deleteEmployee(id: string) {
    await this.http.request(`/employees/${id}`, { method: "DELETE" });
  }
  deleteEmployees(ids: string[]) {
    return this.http.request<{ deleted: number; errors: Array<{ id: string; error: string }> }>("/employees/bulk-delete", {
      method: "POST",
      body: JSON.stringify({ ids }),
    });
  }
  async listTemplates() {
    const data = await this.http.request<{ templates: RateTemplate[] }>("/rate-templates");
    return data.templates ?? [];
  }
  async listTemplatesPage(query: TableQuery) {
    const data = await this.http.request<{ templates: RateTemplate[]; total: number; totalAll: number }>(tablePath("/rate-templates", query));
    return { rows: data.templates ?? [], total: data.total ?? 0, totalAll: data.totalAll ?? 0 };
  }
  async listPayments(query: TableQuery) {
    const data = await this.http.request<{ payments: PaymentRow[]; total: number; totalAll: number }>(tablePath("/payments", query));
    return { rows: data.payments ?? [], total: data.total ?? 0, totalAll: data.totalAll ?? 0 };
  }
  async createTemplate(body: object) {
    await this.http.request("/rate-templates", { method: "POST", body: JSON.stringify(body) });
  }
  async updateTemplate(id: string, body: object) {
    await this.http.request(`/rate-templates/${id}`, { method: "PUT", body: JSON.stringify(body) });
  }
  async deleteTemplate(id: string) {
    await this.http.request(`/rate-templates/${id}`, { method: "DELETE" });
  }
  getLedger(employeeId: string) {
    return this.http.request<Ledger>(`/employees/${employeeId}/ledger`);
  }
  async createPayment(body: object) {
    await this.http.request("/payments", {
      method: "POST",
      headers: { "Idempotency-Key": crypto.randomUUID() },
      body: JSON.stringify(body),
    });
  }
  async updatePayment(id: string, body: object) {
    await this.http.request(`/payments/${id}`, { method: "PUT", body: JSON.stringify(body) });
  }
  async deletePayment(id: string) {
    await this.http.request(`/payments/${id}`, { method: "DELETE" });
  }
  async reportEarnings() {
    const data = await this.http.request<{ rows: EarningsRow[] }>("/reports/earnings");
    return data.rows ?? [];
  }
}

function tablePath(path: string, query: TableQuery) {
  const qs = new URLSearchParams();
  qs.set("page", String(query.page));
  qs.set("pageSize", String(query.pageSize));
  if (query.q) qs.set("q", query.q);
  if (query.sort) qs.set("sort", query.sort);
  if (query.order) qs.set("order", query.order);
  if (query.status) qs.set("status", query.status);
  if (query.startDate) qs.set("startDate", query.startDate);
  if (query.endDate) qs.set("endDate", query.endDate);
  for (const [key, value] of Object.entries(query.columns ?? {})) {
    if (value) qs.set(`col.${key}`, value);
  }
  return `${path}?${qs}`;
}
