"use client";

import { useEffect, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { AlertTriangle, LineChart } from "lucide-react";
import { Link } from "@/i18n/routing";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Bidi, Ltr } from "@/components/i18n/bidi";
import { NativeSelect } from "@/components/portal/form-controls";
import { RequireAuth } from "@/components/portal/require-auth";
import { usePortalErrors } from "@/components/portal/use-portal-errors";
import { StageTrack } from "@/components/portal/progress/stage-track";
import { PROGRESS_API, PROGRESS_STAGES, type ProgressPlan } from "@/lib/portal/progress";
import { formatDate, isStaffRole } from "@/lib/portal/types";

/** «متابعة البحوث»: approved plans and the stage each research reached. */
function ResearchProgressList() {
  const t = useTranslations("portal.progress");
  const locale = useLocale();
  const toMessage = usePortalErrors();
  const staff = isStaffRole(useAuth((s) => s.user?.role));
  const [filters, setFilters] = useState({ q: "", stage: "", attention: "" });
  const query = new URLSearchParams(Object.entries(filters).filter(([, v]) => v !== "")).toString();
  const [result, setResult] = useState<{ query: string; items: ProgressPlan[]; error: string }>({ query: "-", items: [], error: "" });

  useEffect(() => {
    let active = true;
    const timer = setTimeout(() => {
      api.get<ProgressPlan[]>(`${PROGRESS_API.list}?${query}`)
        .then((res) => active && setResult({ query, items: res.data ?? [], error: "" }))
        .catch((err) => active && setResult({ query, items: [], error: toMessage(err) }));
    }, 250);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [query, toMessage]);

  const loading = result.query !== query;

  return (
    <div className="space-y-6">
      <div className="flex items-start gap-3">
        <div className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
          <LineChart className="size-5" aria-hidden />
        </div>
        <div>
          <h1 className="text-2xl font-bold">{t("title")}</h1>
          <p className="text-sm text-muted-foreground">{staff ? t("introStaff") : t("intro")}</p>
        </div>
      </div>
      {result.error && <Alert variant="danger">{result.error}</Alert>}

      <Card>
        {staff && (
          <CardHeader>
            <div className="grid gap-3 md:grid-cols-3">
              <Input type="search" aria-label={t("search")} placeholder={t("searchPlaceholder")} value={filters.q}
                onChange={(e) => setFilters((f) => ({ ...f, q: e.target.value }))} />
              <NativeSelect aria-label={t("stage")} className="h-9" value={filters.stage} onChange={(e) => setFilters((f) => ({ ...f, stage: e.target.value }))}>
                <option value="">{t("allStages")}</option>
                <option value="none">{t("notStarted")}</option>
                {PROGRESS_STAGES.map((s) => <option key={s} value={s}>{t(`stages.${s}`)}</option>)}
              </NativeSelect>
              <NativeSelect aria-label={t("attention")} className="h-9" value={filters.attention} onChange={(e) => setFilters((f) => ({ ...f, attention: e.target.value }))}>
                <option value="">{t("allResearch")}</option>
                <option value="true">{t("needsAttention")}</option>
              </NativeSelect>
            </div>
          </CardHeader>
        )}
        <CardContent className="space-y-3 pt-4">
          {loading && result.items.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">{t("loading")}</p>
          ) : result.items.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">{staff ? t("emptyStaff") : t("empty")}</p>
          ) : (
            result.items.map((p) => (
              <Link key={p.id} href={`/portal/research-progress/${p.id}`}
                className="block rounded-xl border p-4 transition-shadow hover:shadow-md focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none">
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div className="min-w-0">
                    <Bidi as="p" block text={p.title_ar || p.title_en} className="font-semibold" />
                    <p className="mt-0.5 text-xs text-muted-foreground">
                      <Ltr>{p.request_no}</Ltr>{staff && <> · <Bidi text={p.applicant_name} /></>}
                      {p.college_name && <> · <Bidi text={p.college_name} /></>}
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-1.5">
                    <Badge variant="secondary">{p.stage ? t(`stages.${p.stage}`) : t("notStarted")}</Badge>
                    {p.overdue && <Badge variant="secondary" className="bg-status-danger-bg text-status-danger-fg"><AlertTriangle className="size-3" aria-hidden />{t("overdue")}</Badge>}
                    {!p.overdue && p.stale && <Badge variant="secondary" className="bg-status-warning-bg text-status-warning-fg">{t("stale")}</Badge>}
                  </div>
                </div>
                <div className="mt-3"><StageTrack stage={p.stage} compact /></div>
                <div className="mt-2 flex flex-wrap justify-between gap-2 text-xs text-muted-foreground">
                  <span>{p.percent !== null ? <>{t("percent")}: <Ltr>{p.percent}%</Ltr></> : null}</span>
                  <span>
                    {p.expected_completion && <>{t("expected")}: <Ltr>{formatDate(p.expected_completion, locale)}</Ltr></>}
                    {p.last_update && <> · {t("lastUpdate")}: <Ltr>{formatDate(p.last_update, locale)}</Ltr></>}
                  </span>
                </div>
              </Link>
            ))
          )}
        </CardContent>
      </Card>
    </div>
  );
}

export default function Page() {
  return (
    <RequireAuth>
      <ResearchProgressList />
    </RequireAuth>
  );
}
