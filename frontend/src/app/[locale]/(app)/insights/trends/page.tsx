"use client";

import { useEffect, useMemo, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { Loader2, RefreshCw } from "lucide-react";
import { DIRECTION_STYLE } from "@/components/insights/direction-style";
import { Link } from "@/i18n/routing";
import { api } from "@/lib/api";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Ltr } from "@/components/i18n/bidi";
import { NativeSelect } from "@/components/portal/form-controls";
import { cn } from "@/lib/utils";
import { formatDateTime } from "@/lib/portal/types";
import {
  DIRECTIONS, EMPTY_TREND_FILTERS, TREND_SORTS, filterTopics,
  type TrendFilters, type TrendsListResponse,
} from "@/lib/insights/trends";

const POLL_MS = 4000;
const PAGE_SIZE = 50;


/** «المواضيع الرائجة»: every research topic of the university from OpenAlex, last two years vs the two before. */
export default function TrendingTopicsPage() {
  const t = useTranslations("trends");
  const locale = useLocale();
  const [state, setState] = useState<TrendsListResponse | null>(null);
  const [failed, setFailed] = useState(false);
  const [tick, setTick] = useState(0);
  const [filters, setFilters] = useState<TrendFilters>(EMPTY_TREND_FILTERS);
  const [shown, setShown] = useState(PAGE_SIZE);

  useEffect(() => {
    let active = true;
    api.get<TrendsListResponse>("/api/v1/insights/trends")
      .then((res) => {
        if (!active) return;
        setState(res.data ?? null);
        setFailed(false);
      })
      .catch(() => active && setFailed(true));
    return () => {
      active = false;
    };
  }, [tick]);

  const waiting = state?.status === "generating" || !!state?.refreshing;
  useEffect(() => {
    if (!waiting) return;
    const timer = setTimeout(() => setTick((n) => n + 1), POLL_MS);
    return () => clearTimeout(timer);
  }, [waiting, tick]);

  const snap = state?.snapshot;
  const topics = useMemo(() => (snap ? filterTopics(snap.topics, filters) : []), [snap, filters]);
  const setFilter = (patch: Partial<TrendFilters>) => {
    setFilters((f) => ({ ...f, ...patch }));
    setShown(PAGE_SIZE);
  };

  async function refresh() {
    await api.post("/api/v1/insights/trends/refresh", {}).catch(() => setFailed(true));
    setTick((n) => n + 1);
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">{t("title")}</h1>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        {snap && (
          <Button variant="outline" onClick={refresh} disabled={waiting}>
            {waiting ? <Loader2 className="size-4 animate-spin" aria-hidden /> : <RefreshCw className="size-4" aria-hidden />}
            {waiting ? t("refreshing") : t("refresh")}
          </Button>
        )}
      </div>

      {(failed || state?.status === "failed") && (
        <Alert variant="danger">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span>{t("failed")}</span>
            <Button size="sm" variant="outline" onClick={refresh}>{t("retry")}</Button>
          </div>
        </Alert>
      )}
      {(state === null && !failed) || state?.status === "generating" ? (
        <Card>
          <CardContent className="py-12 text-center">
            <Loader2 className="mx-auto size-10 animate-spin text-primary" aria-hidden />
            <p className="mt-4 font-medium">{t("analyzing")}</p>
            <p className="mt-1 text-sm text-muted-foreground">{t("analyzingHint")}</p>
          </CardContent>
        </Card>
      ) : null}

      {snap && (
        <>
          <p className="text-xs text-muted-foreground">
            {t("periods", {
              recent: `${snap.recent_from}–${snap.recent_to}`, previous: `${snap.previous_from}–${snap.previous_to}`,
              works: snap.works, topics: snap.topics.length,
            })}
            {" · "}{t("source")}{" · "}{t("generatedAt")} <Ltr>{formatDateTime(snap.generated_at, locale)}</Ltr>
          </p>

          <div className="flex flex-wrap gap-2" role="group" aria-label={t("fields")}>
            <button type="button" onClick={() => setFilter({ field: "" })}
              className={cn("rounded-full border px-3 py-1 text-sm", !filters.field ? "border-primary bg-primary text-primary-foreground" : "hover:bg-muted")}>
              {t("allFields")}
            </button>
            {snap.fields.map((f) => (
              <button key={f.name} type="button" onClick={() => setFilter({ field: filters.field === f.name ? "" : f.name })}
                className={cn("rounded-full border px-3 py-1 text-sm", filters.field === f.name ? "border-primary bg-primary text-primary-foreground" : "hover:bg-muted")}>
                <span dir="ltr">{f.name}</span> <span className="tabular-nums opacity-75">({f.recent})</span>
              </button>
            ))}
          </div>

          <Card>
            <CardHeader>
              <div className="grid gap-3 md:grid-cols-3">
                <Input type="search" aria-label={t("search")} placeholder={t("searchPlaceholder")} value={filters.q}
                  onChange={(e) => setFilter({ q: e.target.value })} />
                <NativeSelect aria-label={t("direction")} className="h-9" value={filters.direction} onChange={(e) => setFilter({ direction: e.target.value })}>
                  <option value="">{t("allDirections")}</option>
                  {DIRECTIONS.map((d) => <option key={d} value={d}>{t(`directions.${d}`)}</option>)}
                </NativeSelect>
                <NativeSelect aria-label={t("sort")} className="h-9" value={filters.sort} onChange={(e) => setFilter({ sort: e.target.value as TrendFilters["sort"] })}>
                  {TREND_SORTS.map((s) => <option key={s} value={s}>{t(`sorts.${s}`)}</option>)}
                </NativeSelect>
              </div>
              <p className="text-xs text-muted-foreground">{t("count", { count: topics.length })}</p>
            </CardHeader>
            <CardContent className="space-y-2">
              {topics.length === 0 && <p className="py-8 text-center text-muted-foreground">{t("empty")}</p>}
              {topics.slice(0, shown).map((topic) => {
                const style = DIRECTION_STYLE[topic.direction];
                const Icon = style.icon;
                return (
                  <Link key={topic.id} href={`/insights/trends/${topic.id}`}
                    className="flex items-center gap-3 rounded-lg border p-3 transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none">
                    <span className={cn("rounded-lg p-2", style.tint)}><Icon className="size-4" aria-hidden /></span>
                    <span className="min-w-0 flex-1">
                      <span className="block truncate font-medium" dir="ltr">{topic.name}</span>
                      <span className="block truncate text-xs text-muted-foreground" dir="ltr">{topic.field} · {topic.subfield}</span>
                    </span>
                    <span className="text-end text-sm tabular-nums">
                      <Ltr>{topic.recent} / {topic.previous}</Ltr>
                      <Badge variant="secondary" className={cn("ms-2", style.tint)}>
                        <Ltr>{topic.delta > 0 ? `+${topic.delta}` : topic.delta}</Ltr>
                      </Badge>
                    </span>
                  </Link>
                );
              })}
              {topics.length > shown && (
                <div className="pt-2 text-center">
                  <Button variant="outline" onClick={() => setShown((n) => n + PAGE_SIZE)}>
                    {t("showMore", { count: topics.length - shown })}
                  </Button>
                </div>
              )}
            </CardContent>
          </Card>
        </>
      )}
    </div>
  );
}
