CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_code TEXT NOT NULL UNIQUE,
    mobile TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'owner', 'coordinator', 'accountant', 'installer', 'helper')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE refresh_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE employees (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE REFERENCES users(id),
    employee_code TEXT NOT NULL UNIQUE,
    full_name TEXT NOT NULL,
    mobile TEXT NOT NULL,
    worker_role TEXT NOT NULL CHECK (worker_role IN ('installer', 'helper', 'office')),
    opening_balance_paise BIGINT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE capacity_mappings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    raw_value TEXT NOT NULL UNIQUE,
    canonical TEXT NOT NULL
);

CREATE TABLE rate_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE rate_template_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES rate_templates(id) ON DELETE CASCADE,
    version INT NOT NULL,
    is_current BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (template_id, version)
);

CREATE TABLE rate_template_capacity_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    version_id UUID NOT NULL REFERENCES rate_template_versions(id) ON DELETE CASCADE,
    capacity TEXT NOT NULL,
    site_pool_paise BIGINT NOT NULL CHECK (site_pool_paise >= 0),
    helper_share_paise BIGINT NOT NULL CHECK (helper_share_paise >= 0),
    UNIQUE (version_id, capacity)
);

CREATE TABLE sites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_no TEXT,
    beneficiary_id TEXT NOT NULL UNIQUE,
    beneficiary_name TEXT NOT NULL,
    contact_no TEXT,
    city TEXT,
    tehsil TEXT,
    address TEXT,
    completion_date DATE,
    aging INT,
    pump_capacity TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'UNASSIGNED'
        CHECK (status IN (
            'UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'BLOCKED',
            'COMPLETED', 'APPROVED', 'CANCELLED'
        )),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE site_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status TEXT NOT NULL,
    actor_user_id UUID REFERENCES users(id),
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id UUID NOT NULL REFERENCES sites(id),
    version INT NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'ACTIVE'
        CHECK (status IN ('ACTIVE', 'CANCELLED', 'COMPLETED', 'APPROVED')),
    rate_template_version_id UUID NOT NULL REFERENCES rate_template_versions(id),
    capacity TEXT NOT NULL,
    site_pool_paise BIGINT NOT NULL,
    helper_share_paise BIGINT NOT NULL,
    installer_earning_paise BIGINT NOT NULL CHECK (installer_earning_paise >= 0),
    helper_count INT NOT NULL DEFAULT 0,
    assigned_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (site_id, version)
);

CREATE UNIQUE INDEX assignments_one_active ON assignments (site_id) WHERE status = 'ACTIVE';

CREATE TABLE assignment_workers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID NOT NULL REFERENCES assignments(id) ON DELETE CASCADE,
    employee_id UUID NOT NULL REFERENCES employees(id),
    role TEXT NOT NULL CHECK (role IN ('INSTALLER', 'HELPER')),
    earning_paise BIGINT NOT NULL,
    UNIQUE (assignment_id, employee_id)
);

CREATE UNIQUE INDEX assignment_one_installer ON assignment_workers (assignment_id) WHERE role = 'INSTALLER';

CREATE TABLE installation_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id UUID NOT NULL REFERENCES sites(id),
    assignment_id UUID NOT NULL REFERENCES assignments(id),
    event_type TEXT NOT NULL,
    actor_user_id UUID REFERENCES users(id),
    notes TEXT,
    client_op_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (client_op_id)
);

CREATE TABLE approvals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID NOT NULL UNIQUE REFERENCES assignments(id),
    approved_by UUID NOT NULL REFERENCES users(id),
    idempotency_key TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE earning_batches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID NOT NULL UNIQUE REFERENCES assignments(id),
    site_id UUID NOT NULL REFERENCES sites(id),
    site_pool_paise BIGINT NOT NULL,
    posted_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE earning_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    batch_id UUID NOT NULL REFERENCES earning_batches(id) ON DELETE CASCADE,
    employee_id UUID NOT NULL REFERENCES employees(id),
    role TEXT NOT NULL,
    amount_paise BIGINT NOT NULL,
    UNIQUE (batch_id, employee_id)
);

CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES employees(id),
    entry_type TEXT NOT NULL CHECK (entry_type IN ('EARNING', 'PAYMENT', 'ADJUSTMENT', 'REVERSAL', 'OPENING')),
    amount_paise BIGINT NOT NULL,
    description TEXT NOT NULL,
    site_id UUID REFERENCES sites(id),
    assignment_id UUID REFERENCES assignments(id),
    payment_id UUID,
    created_by UUID REFERENCES users(id),
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES employees(id),
    amount_paise BIGINT NOT NULL CHECK (amount_paise > 0),
    method TEXT NOT NULL CHECK (method IN ('CASH', 'UPI', 'BANK_TRANSFER', 'CHEQUE', 'OTHER')),
    reference TEXT,
    description TEXT NOT NULL,
    idempotency_key TEXT UNIQUE,
    created_by UUID NOT NULL REFERENCES users(id),
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE import_batches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename TEXT,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    row_count INT NOT NULL DEFAULT 0,
    upsert_count INT NOT NULL DEFAULT 0,
    error_count INT NOT NULL DEFAULT 0
);

CREATE TABLE audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id UUID REFERENCES users(id),
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id TEXT,
    detail JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ledger_employee_occurred ON ledger_entries (employee_id, occurred_at);
CREATE INDEX sites_status ON sites (status);
CREATE INDEX sites_beneficiary ON sites (beneficiary_id);
