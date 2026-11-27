/** File manager (admin): every stored file and what it belongs to. */

export const FILE_GROUPS = ["requests", "agreements", "progress", "announcements", "forms", "letterhead", "site"] as const;

export interface ManagedFile {
  id: string;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  original_size_bytes: number | null;
  role: string;
  uploaded_by: string | null;
  created_at: string;
  link_type: "request" | "agreement" | "progress" | "announcement" | "form_template" | "letter_template" | "site" | "unlinked";
  link_label: string | null;
  link_owner: string | null;
  link_id: string | null;
}

export interface FileManagerList {
  items: ManagedFile[];
  total: number;
  total_bytes: number;
  saved_bytes: number;
}

/** Where a file's owning record is opened in the portal (null: nowhere to go). */
export function linkHref(f: Pick<ManagedFile, "link_type" | "link_id">): string | null {
  switch (f.link_type) {
    case "request":
      return f.link_id ? `/portal/requests/${f.link_id}` : null;
    case "progress":
      return f.link_id ? `/portal/research-progress/${f.link_id}` : null;
    case "agreement":
      return "/portal/agreements";
    case "announcement":
    case "site":
      return "/portal/site";
    case "form_template":
    case "letter_template":
      return "/portal/templates";
    default:
      return null;
  }
}

/** Human-readable size: B, KB or MB. */
export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
