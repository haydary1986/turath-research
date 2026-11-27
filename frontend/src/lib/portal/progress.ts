/** Research follow-up after an approved plan: stages and API shapes (mirrors the backend). */

export const PROGRESS_STAGES = [
  "started", "data_collection", "drafting", "internal_review",
  "submitted", "under_review", "revisions", "accepted", "published",
] as const;

export type ProgressStage = (typeof PROGRESS_STAGES)[number];

/** From submission on, the update names the journal. */
export function needsJournal(stage: string): boolean {
  return PROGRESS_STAGES.indexOf(stage as ProgressStage) >= PROGRESS_STAGES.indexOf("submitted");
}

/** Position of a stage, -1 for none or unknown. */
export function stageIndex(stage: string | null | undefined): number {
  return stage ? PROGRESS_STAGES.indexOf(stage as ProgressStage) : -1;
}

export interface ProgressPlan {
  id: string;
  request_no: string | null;
  title_ar: string | null;
  title_en: string | null;
  applicant_id: string;
  applicant_name: string;
  college_name: string | null;
  approved_at: string | null;
  expected_completion: string | null;
  stage: ProgressStage | null;
  percent: number | null;
  journal_name: string | null;
  last_update: string | null;
  overdue: boolean;
  stale: boolean;
  can_update: boolean;
}

export interface ProgressUpdate {
  id: string;
  stage: ProgressStage;
  percent: number | null;
  note: string | null;
  journal_name: string | null;
  happened_on: string;
  file_id: string | null;
  file_name: string | null;
  author_name: string | null;
  on_behalf: boolean;
  created_at: string;
}

export interface ProgressDetail {
  plan: ProgressPlan;
  updates: ProgressUpdate[];
}

export const PROGRESS_API = {
  list: "/api/v1/research-progress",
  one: (id: string): string => `/api/v1/research-progress/${encodeURIComponent(id)}`,
  add: (id: string): string => `/api/v1/research-progress/${encodeURIComponent(id)}/updates`,
  file: (updateId: string): string => `/api/v1/research-progress/updates/${encodeURIComponent(updateId)}/file`,
} as const;

/** Today as YYYY-MM-DD in local time, the default "happened on" date. */
export function todayISO(now: Date = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}
