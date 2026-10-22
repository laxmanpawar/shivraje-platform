/** Domain DTOs aligned with api/openapi.yaml components.schemas. Regenerated via `npm run generate:api`. */
export type User = {
  id: string;
  employeeCode: string;
  mobile: string;
  fullName: string;
  role: string;
  employeeId?: string;
};

export type Site = {
  id: string;
  projectNo?: string | null;
  beneficiaryId: string;
  beneficiaryName: string;
  contactNo?: string | null;
  city?: string | null;
  tehsil?: string | null;
  address?: string | null;
  completionDate?: string | null;
  aging?: number | null;
  pumpCapacity?: string | null;
  status: string;
};

export type TeamMember = {
  employeeId: string;
  fullName: string;
  employeeCode: string;
  role: string;
  earningPaise: number;
  assignmentId: string;
  templateVersionId?: string;
  sitePoolPaise: number;
  helperSharePaise: number;
  installerEarningPaise?: number;
  assignmentStatus?: string;
};

export type StatusHistory = { from?: string | null; to: string; reason?: string | null; at: string };

export type Employee = {
  id: string;
  employeeCode: string;
  fullName: string;
  mobile: string;
  workerRole: string;
  openingBalancePaise?: number;
  isActive?: boolean;
};

export type RateRule = { capacity: string; sitePoolPaise: number; helperSharePaise: number };

export type RateTemplate = {
  id: string;
  name: string;
  currentVersionId: string;
  version: number;
  rules?: RateRule[];
};

export type PaymentRow = {
  id: string;
  employeeId: string;
  employeeCode: string;
  fullName: string;
  amountPaise: number;
  method: string;
  reference?: string | null;
  description: string;
  occurredAt: string;
};

export type Dashboard = {
  totalSites: number;
  unassigned?: number;
  assigned?: number;
  inProgress?: number;
  blocked?: number;
  completed?: number;
  approved?: number;
  delayed?: number;
  workforce?: Array<{
    id: string;
    fullName: string;
    assigned: number;
    completed: number;
    earnedPaise: number;
    paidPaise: number;
    balancePaise: number;
  }>;
};

export type Ledger = {
  employeeId?: string;
  fullName?: string;
  employeeCode?: string;
  openingBalancePaise?: number;
  balancePaise: number;
  entries: Array<{
    id?: string;
    type: string;
    amountPaise: number;
    description: string;
    occurredAt?: string;
    balancePaise: number;
  }>;
};

export type EarningsRow = {
  fullName: string;
  employeeCode: string;
  earnedPaise: number;
  paidPaise: number;
  balancePaise: number;
};

export type TableQuery = {
  q?: string;
  page: number;
  pageSize: number;
  sort?: string;
  order?: "asc" | "desc";
  status?: string;
  startDate?: string;
  endDate?: string;
  columns?: Record<string, string>;
};

export type TablePage<T> = {
  rows: T[];
  total: number;
  totalAll: number;
};

export type WagePreview = {
  sitePoolPaise: number;
  helperSharePaise: number;
  helperCount: number;
  helperTotalPaise: number;
  installerEarningPaise: number;
  installerCount: number;
  installerSharePaise: number;
  installerShareRemainderPaise: number;
};
