CREATE TABLE IF NOT EXISTS operators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('field_agent', 'lab_analyst', 'reviewer', 'supervisor')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sampling_plans (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    status text NOT NULL CHECK (status IN ('draft', 'scheduled', 'collecting', 'closed')),
    timezone text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_by uuid NOT NULL REFERENCES operators(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS sampling_sites (
    id uuid PRIMARY KEY,
    plan_id uuid NOT NULL REFERENCES sampling_plans(id) ON DELETE CASCADE,
    code text NOT NULL,
    address text NOT NULL,
    required_samples integer NOT NULL CHECK (required_samples > 0),
    collected_samples integer NOT NULL DEFAULT 0 CHECK (collected_samples >= 0),
    UNIQUE (plan_id, code)
);

CREATE TABLE IF NOT EXISTS assignments (
    id uuid PRIMARY KEY,
    plan_id uuid NOT NULL REFERENCES sampling_plans(id) ON DELETE CASCADE,
    site_id uuid NOT NULL REFERENCES sampling_sites(id) ON DELETE CASCADE,
    operator_id uuid NOT NULL REFERENCES operators(id),
    status text NOT NULL CHECK (status IN ('planned','active','completed','cancelled')),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (site_id, starts_at),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS samples (
    id uuid PRIMARY KEY,
    plan_id uuid NOT NULL REFERENCES sampling_plans(id),
    site_id uuid NOT NULL REFERENCES sampling_sites(id),
    external_code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('planned', 'collected', 'in_transit', 'received', 'testing', 'approved', 'rejected', 'disposed')),
    collected_at timestamptz,
    received_at timestamptz,
    expires_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS custody_events (
    id uuid PRIMARY KEY,
    sample_id uuid NOT NULL REFERENCES samples(id) ON DELETE CASCADE,
    from_operator uuid REFERENCES operators(id),
    to_operator uuid NOT NULL REFERENCES operators(id),
    location text NOT NULL,
    recorded_at timestamptz NOT NULL,
    note text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS test_batches (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('planned', 'running', 'completed', 'cancelled')),
    method text NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    started_at timestamptz,
    completed_at timestamptz,
    version bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS test_batch_samples (
    batch_id uuid NOT NULL REFERENCES test_batches(id) ON DELETE CASCADE,
    sample_id uuid NOT NULL REFERENCES samples(id),
    PRIMARY KEY (batch_id, sample_id)
);

CREATE TABLE IF NOT EXISTS test_results (
    id uuid PRIMARY KEY,
    sample_id uuid NOT NULL REFERENCES samples(id),
    batch_id uuid NOT NULL REFERENCES test_batches(id),
    analyst_id uuid NOT NULL REFERENCES operators(id),
    status text NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    value numeric(18,6) NOT NULL,
    unit text NOT NULL,
    limit_value numeric(18,6) NOT NULL,
    measured_at timestamptz NOT NULL,
    reviewed_at timestamptz,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (sample_id, batch_id)
);

CREATE TABLE IF NOT EXISTS dispositions (
    id uuid PRIMARY KEY,
    sample_id uuid NOT NULL REFERENCES samples(id),
    kind text NOT NULL CHECK (kind IN ('resample', 'retest', 'remediation', 'destroy')),
    status text NOT NULL CHECK (status IN ('open', 'in_progress', 'closed')),
    reason text NOT NULL,
    due_at timestamptz NOT NULL,
    closed_at timestamptz,
    UNIQUE (sample_id, kind, status)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id uuid PRIMARY KEY,
    request_id text NOT NULL,
    operator_id uuid REFERENCES operators(id),
    object_type text NOT NULL,
    object_id uuid NOT NULL,
    action text NOT NULL,
    outcome text NOT NULL,
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS idempotency_keys (
    key text PRIMARY KEY,
    request_hash text NOT NULL,
    response_code integer NOT NULL,
    response_body jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS samples_plan_status_idx ON samples(plan_id, status);
CREATE INDEX IF NOT EXISTS samples_expiry_idx ON samples(status, expires_at);
CREATE INDEX IF NOT EXISTS custody_sample_time_idx ON custody_events(sample_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS results_status_idx ON test_results(status, measured_at);
CREATE INDEX IF NOT EXISTS dispositions_due_idx ON dispositions(status, due_at);
CREATE INDEX IF NOT EXISTS audit_object_idx ON audit_events(object_type, object_id, created_at DESC);
