-- Register of local agreements: with Iraqi universities, ministries and institutions,
-- twinning agreements included. Agreements signed in a period also fill the
-- «الاتفاقيات المحلية» sheet of the FS 003 export.
-- Named local_agreements: an unused legacy «agreements» table from migration 000003 exists.
CREATE TABLE local_agreements (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    partner_name_ar VARCHAR(255) NOT NULL,
    partner_name_en VARCHAR(255),
    partner_kind    VARCHAR(20) NOT NULL DEFAULT 'other'
        CHECK (partner_kind IN ('university', 'government', 'private', 'ngo', 'other')),
    title_ar        VARCHAR(300) NOT NULL,
    title_en        VARCHAR(300),
    type            VARCHAR(20) NOT NULL
        CHECK (type IN ('mou', 'twinning', 'research', 'training', 'services', 'other')),
    status          VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'negotiation', 'expired')),
    scope_ar        TEXT,
    scope_en        TEXT,
    college_id      UUID REFERENCES colleges(id) ON DELETE SET NULL, -- NULL = the whole university
    signed_at       DATE,
    expires_at      DATE,
    file_id         UUID REFERENCES portal_files(id) ON DELETE SET NULL,
    created_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT local_agreements_dates CHECK (expires_at IS NULL OR signed_at IS NULL OR expires_at >= signed_at)
);
CREATE INDEX idx_local_agreements_college ON local_agreements(college_id);
CREATE INDEX idx_local_agreements_expires ON local_agreements(expires_at) WHERE status = 'active';
CREATE INDEX idx_local_agreements_signed ON local_agreements(signed_at DESC);
