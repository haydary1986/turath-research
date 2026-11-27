"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { ArrowRight } from "lucide-react";
import { Link } from "@/i18n/routing";
import { api } from "@/lib/api";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Bidi, Ltr } from "@/components/i18n/bidi";
import { RequireAuth } from "@/components/portal/require-auth";
import { usePortalErrors } from "@/components/portal/use-portal-errors";
import { ProgressHistory } from "@/components/portal/progress/history";
import { StageTrack } from "@/components/portal/progress/stage-track";
import { UpdateForm } from "@/components/portal/progress/update-form";
import { PROGRESS_API, type ProgressDetail } from "@/lib/portal/progress";
import { formatDate } from "@/lib/portal/types";

/** One research: where it stands, the update form and its history. */
function ResearchProgressDetail() {
  const { id } = useParams<{ id: string }>();
  const t = useTranslations("portal.progress");
  const locale = useLocale();
  const toMessage = usePortalErrors();
  const [state, setState] = useState<{ id: string; detail: ProgressDetail | null; error: string }>({ id: "", detail: null, error: "" });

  useEffect(() => {
    let active = true;
    api.get<ProgressDetail>(PROGRESS_API.one(id))
      .then((res) => active && setState({ id, detail: res.data ?? null, error: "" }))
      .catch((err) => active && setState({ id, detail: null, error: toMessage(err) }));
    return () => {
      active = false;
    };
  }, [id, toMessage]);

  if (state.id !== id) return <p className="text-center text-muted-foreground">{t("loading")}</p>;
  if (!state.detail) return <Alert variant="danger">{state.error || t("notFound")}</Alert>;
  const { plan, updates } = state.detail;

  return (
    <div className="space-y-6">
      <Button variant="outline" size="sm" nativeButton={false} render={<Link href="/portal/research-progress" />}>
        <ArrowRight className="size-4 ltr:-scale-x-100" aria-hidden />
        {t("back")}
      </Button>
      <div>
        <p className="text-sm text-muted-foreground"><Ltr>{plan.request_no}</Ltr> · <Bidi text={plan.applicant_name} /></p>
        <Bidi as="h1" block text={plan.title_ar || plan.title_en} className="text-2xl font-bold" />
      </div>
      {plan.overdue && <Alert variant="danger">{t("overdueBanner", { date: plan.expected_completion ? formatDate(plan.expected_completion, locale) : "" })}</Alert>}
      {!plan.overdue && plan.stale && <Alert variant="warning">{t("staleBanner")}</Alert>}

      <Card>
        <CardContent className="space-y-3 pt-4">
          <StageTrack stage={plan.stage} />
          {plan.percent !== null && (
            <div className="space-y-1">
              <div className="flex justify-between text-xs text-muted-foreground">
                <span>{t("percent")}</span><Ltr>{plan.percent}%</Ltr>
              </div>
              <div className="h-2 rounded-full bg-muted" role="progressbar" aria-valuenow={plan.percent} aria-valuemin={0} aria-valuemax={100}>
                <div className="h-2 rounded-full bg-primary" style={{ width: `${plan.percent}%` }} />
              </div>
            </div>
          )}
          <div className="flex flex-wrap gap-x-6 gap-y-1 text-sm text-muted-foreground">
            {plan.expected_completion && <span>{t("expected")}: <Ltr>{formatDate(plan.expected_completion, locale)}</Ltr></span>}
            {plan.journal_name && <span>{t("journal")}: <Bidi text={plan.journal_name} /></span>}
          </div>
          {plan.stage === "published" && (
            <Alert variant="success">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span>{t("publishedHint")}</span>
                <Button size="sm" nativeButton={false} render={<Link href="/portal/new/journal_verification" />}>{t("startVerification")}</Button>
              </div>
            </Alert>
          )}
        </CardContent>
      </Card>

      {plan.can_update && <UpdateForm plan={plan} onSaved={(detail) => setState({ id, detail, error: "" })} />}

      <Card>
        <CardHeader><CardTitle>{t("historyTitle")}</CardTitle></CardHeader>
        <CardContent><ProgressHistory updates={updates} /></CardContent>
      </Card>
    </div>
  );
}

export default function Page() {
  return (
    <RequireAuth>
      <ResearchProgressDetail />
    </RequireAuth>
  );
}
