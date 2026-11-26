export type RequestKind =
  | "research_plan"
  | "journal_verification"
  | "appreciation_letter"
  | "title_change";

export const REQUEST_KINDS: RequestKind[] = [
  "research_plan",
  "journal_verification",
  "appreciation_letter",
  "title_change",
];

export type RequestStatus =
  | "draft"
  | "pending_dean"
  | "pending"
  | "pending_vp"
  | "returned"
  | "approved"
  | "rejected"
  | "verified"
  | "not_eligible"
  | "awaiting_signatures"
  | "completed"
  | "issued";

export interface PortalRequest {
  id: string;
  request_no: string | null;
  kind: RequestKind;
  status: RequestStatus;
  applicant_id: string;
  applicant_name: string;
  applicant_email: string;
  title_ar: string | null;
  title_en: string | null;
  doi: string | null;
  college_id: string | null;
  department_id: string | null;
  college_name: string | null;
  department_name: string | null;
  details: Record<string, string>;
  related_request_id: string | null;
  decision_note: string | null;
  sa_decision: string | null;
  submitted_at: string | null;
  decided_at: string | null;
  created_at: string;
}

export interface Attachment {
  id: string;
  role: string;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  uploaded_by: string | null;
  created_at: string;
}

export interface RequestEvent {
  from_status: string | null;
  to_status: string;
  note: string | null;
  actor_name: string | null;
  created_at: string;
}

export interface JournalFlag {
  matched: boolean;
  classification?: "accredited" | "predatory" | "suspended";
  name?: string;
  note?: string | null;
  matched_by?: string;
}

export interface RequestDetail {
  request: PortalRequest;
  attachments: Attachment[];
  events: RequestEvent[];
  allowed_transitions: RequestStatus[];
  can_edit: boolean;
  can_issue_letter: boolean;
  letter_id: string | null;
  journal_flag?: JournalCheck;
}

export interface StatCount {
  kind: RequestKind;
  status: RequestStatus;
  count: number;
}

export interface LetterTemplate {
  id: string;
  name: string;
  header_line_1: string;
  header_line_2: string;
  title_text: string;
  body_text: string;
  closing_text: string;
  signer_name: string;
  signer_title: string;
  background_file_id: string | null;
  signature_file_id: string | null;
  is_active: boolean;
}

export interface IssuedLetter {
  id: string;
  request_id: string;
  letter_no: string;
  diwan_no?: string | null;
  issued_date: string;
  recipient_name: string;
  college_name: string;
  department_name: string;
  header_line_1: string;
  header_line_2: string;
  title_text: string;
  body_text: string;
  closing_text: string;
  signer_name: string;
  signer_title: string;
  background_file_id: string | null;
  signature_file_id: string | null;
}

export interface Org {
  id: string;
  name_ar: string;
  name_en?: string | null;
  college_id?: string;
}

const STAFF_ROLES = ["admin", "scientific_affairs", "vp_research"];

export function isStaffRole(role?: string | null): boolean {
  return !!role && STAFF_ROLES.includes(role);
}

/** Roles of files the applicant must/can attach, per request kind. */
export const APPLICANT_ATTACHMENT_ROLES: Record<RequestKind, string[]> = {
  research_plan: ["research_form"],
  journal_verification: ["journal_form", "committee_approval", "published_paper"],
  appreciation_letter: ["journal_form", "committee_approval", "published_paper"],
  title_change: ["committee_approval"],
};

export const STAFF_ATTACHMENT_ROLES: Record<RequestKind, string[]> = {
  research_plan: ["signed_form"],
  journal_verification: ["signed_form"],
  appreciation_letter: [],
  title_change: [],
};

/**
 * The official form the applicant downloads blank, has signed by the department scientific
 * committee and the college deanship on paper, then uploads (null: the kind has none).
 */
export const APPLICANT_FORM_ROLE: Record<RequestKind, string | null> = {
  research_plan: "research_form",
  journal_verification: "journal_form",
  appreciation_letter: "journal_form",
  title_change: null,
};

/** Parses the API's "validation:field:code,field:code" error into field/code pairs, or null for other errors. */
export function parseValidation(message: string): { field: string; code: string }[] | null {
  if (!message.startsWith("validation:")) return null;
  return message
    .slice("validation:".length)
    .split(",")
    .filter(Boolean)
    .map((entry) => {
      const [field, code] = entry.split(":");
      return { field, code: code ?? "invalid" };
    });
}

export function formatDate(value: string | null | undefined, locale: string): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  // Strip bidi control marks (RLM/LRM/ALM) the Arabic formatter embeds:
  // inside dir="ltr" table cells they reorder the digits into garbage.
  return date
    .toLocaleDateString(locale === "ar" ? "ar-IQ-u-nu-latn" : "en-GB")
    .replace(/[‎‏؜]/g, "");
}

export function formatDateTime(value: string | null | undefined, locale: string): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date
    .toLocaleString(locale === "ar" ? "ar-IQ-u-nu-latn" : "en-GB")
    .replace(/[‎‏؜]/g, "");
}

export function requestTitle(r: Pick<PortalRequest, "title_ar" | "title_en">): string {
  return r.title_en || r.title_ar || "—";
}

export type JournalVerdict = "danger" | "caution" | "found" | "unknown";
export type JournalSourceStatus = "found" | "not_found" | "failed" | "not_checked" | "unknown";

export interface JournalSourceEvidence {
  status: JournalSourceStatus;
  title?: string;
  publisher?: string;
  issns?: string[];
  type?: string;
  in_doaj?: boolean;
  h_index?: number;
  two_year_mean_citedness?: number;
  works_count?: number;
  total_dois?: number;
  url?: string;
}

export interface JournalReferenceHit {
  list: "predatory_journal" | "predatory_publisher" | "hijacked";
  matched_by: "name" | "publisher" | "url" | "homepage";
  name: string;
  url?: string;
  authentic_name?: string;
  authentic_url?: string;
  authentic_match?: boolean;
  source: string;
}

/** Advisory evidence from /screening/check; extends the manual watchlist flag. */
export interface JournalCheck extends JournalFlag {
  advisory: boolean;
  verdict: JournalVerdict;
  reasons: string[];
  reference_hits: JournalReferenceHit[];
  evidence: {
    openalex: JournalSourceEvidence;
    crossref: JournalSourceEvidence;
    doaj: JournalSourceEvidence;
    scopus: JournalSourceEvidence;
  };
  canonical_name?: string;
  publisher?: string;
  issns: string[];
  issn_online?: string;
  sources_failed: string[];
  lists_refreshed_at?: string;
  throttled?: boolean;
}

export interface JournalListStatus {
  list_type: JournalReferenceHit["list"];
  count: number;
  last_attempt_at: string | null;
  last_success_at: string | null;
  last_failed: boolean;
}
