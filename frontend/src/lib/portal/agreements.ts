/** Local agreements register (twinning included): shapes and options, mirroring the backend. */

export const AGREEMENT_TYPES = ["mou", "twinning", "research", "training", "services", "other"] as const;
export const AGREEMENT_STATUSES = ["active", "negotiation", "expired"] as const;
export const PARTNER_KINDS = ["university", "government", "private", "ngo", "other"] as const;
/** List filter values: the statuses plus "ending within 90 days". */
export const AGREEMENT_STATUS_FILTERS = ["active", "expiring", "negotiation", "expired"] as const;

export type AgreementType = (typeof AGREEMENT_TYPES)[number];
export type AgreementStatus = (typeof AGREEMENT_STATUSES)[number];

export interface Agreement {
  id: string;
  partner_name_ar: string;
  partner_name_en: string | null;
  partner_kind: string;
  title_ar: string;
  title_en: string | null;
  type: AgreementType;
  status: AgreementStatus;
  effective_status: AgreementStatus;
  expiring_soon: boolean;
  scope_ar: string | null;
  scope_en: string | null;
  college_id: string | null;
  college_name: string | null;
  signed_at: string | null;
  expires_at: string | null;
  file_id: string | null;
  can_manage: boolean;
  updated_at: string;
}

export interface AgreementList {
  items: Agreement[];
  summary: { total: number; active: number; twinning: number; expiring: number; negotiation: number };
  can_create: boolean;
}

/** The editable fields, as the form holds them (dates YYYY-MM-DD or ""). */
export interface AgreementInput {
  partner_name_ar: string;
  partner_name_en: string;
  partner_kind: string;
  title_ar: string;
  title_en: string;
  type: string;
  status: string;
  scope_ar: string;
  scope_en: string;
  college_id: string;
  signed_at: string;
  expires_at: string;
}

export const EMPTY_AGREEMENT: AgreementInput = {
  partner_name_ar: "", partner_name_en: "", partner_kind: "university", title_ar: "", title_en: "",
  type: "mou", status: "active", scope_ar: "", scope_en: "", college_id: "", signed_at: "", expires_at: "",
};

/** The form's starting values for an existing agreement. */
export function toInput(a: Agreement): AgreementInput {
  return {
    partner_name_ar: a.partner_name_ar, partner_name_en: a.partner_name_en ?? "", partner_kind: a.partner_kind,
    title_ar: a.title_ar, title_en: a.title_en ?? "", type: a.type, status: a.status,
    scope_ar: a.scope_ar ?? "", scope_en: a.scope_en ?? "", college_id: a.college_id ?? "",
    signed_at: a.signed_at?.slice(0, 10) ?? "", expires_at: a.expires_at?.slice(0, 10) ?? "",
  };
}

export const AGREEMENTS_API = {
  list: "/api/v1/agreements",
  one: (id: string): string => `/api/v1/agreements/${encodeURIComponent(id)}`,
  file: (id: string): string => `/api/v1/agreements/${encodeURIComponent(id)}/file`,
} as const;
