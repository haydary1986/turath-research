/** Research trends from OpenAlex: shapes and the list's filtering (names stay as OpenAlex gives them). */

export type Direction = "rising" | "new" | "stable" | "declining";
export const DIRECTIONS: Direction[] = ["rising", "new", "stable", "declining"];
export const TREND_SORTS = ["change", "active", "name"] as const;
export type TrendSort = (typeof TREND_SORTS)[number];

export interface TrendWork {
  title: string;
  year: number;
  venue?: string;
  citations: number;
  url: string;
  openalex: string;
  authors: string[] | null;
}

export interface TrendTopic {
  id: string;
  name: string;
  subfield: string;
  field: string;
  recent: number;
  previous: number;
  delta: number;
  direction: Direction;
  citations: number;
  works?: TrendWork[];
}

export interface TrendField {
  name: string;
  recent: number;
  previous: number;
  topics: number;
}

export interface TrendSnapshot {
  generated_at: string;
  recent_from: number;
  recent_to: number;
  previous_from: number;
  previous_to: number;
  works: number;
  fields: TrendField[];
  topics: TrendTopic[];
}

export interface TrendsListResponse {
  status: "ready" | "generating" | "failed";
  snapshot?: TrendSnapshot;
  refreshing: boolean;
}

export interface TrendFilters {
  q: string;
  field: string;
  direction: string;
  sort: TrendSort;
}

export const EMPTY_TREND_FILTERS: TrendFilters = { q: "", field: "", direction: "", sort: "change" };

/** Topics matching the filters, in the chosen order. */
export function filterTopics(topics: TrendTopic[], f: TrendFilters): TrendTopic[] {
  const q = f.q.trim().toLowerCase();
  const kept = topics.filter((t) =>
    (!f.field || t.field === f.field)
    && (!f.direction || t.direction === f.direction)
    && (!q || t.name.toLowerCase().includes(q) || t.subfield.toLowerCase().includes(q)));
  const byName = (a: TrendTopic, b: TrendTopic) => a.name.localeCompare(b.name);
  switch (f.sort) {
    case "active":
      return [...kept].sort((a, b) => b.recent - a.recent || b.delta - a.delta || byName(a, b));
    case "name":
      return [...kept].sort(byName);
    default:
      return [...kept].sort((a, b) => b.delta - a.delta || b.recent - a.recent || byName(a, b));
  }
}
