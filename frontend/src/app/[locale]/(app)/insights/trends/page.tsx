"use client";

import { useEffect, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { TrendingUp, TrendingDown, Minus, Sparkles, Loader2 } from "lucide-react";
import { Alert } from "@/components/ui/alert";
import { Bidi, Ltr } from "@/components/i18n/bidi";
import { formatDateTime } from "@/lib/portal/types";

interface TrendingTopic {
  topic_ar: string;
  topic_en: string;
  direction: "rising" | "declining" | "stable";
  score: number;
  researchers: number;
  publications: number;
}

interface TrendsResponse {
  status: "ready" | "generating" | "failed" | "not_configured";
  data?: TrendingTopic[];
  generated_at?: string;
  refreshing: boolean;
  error?: string;
}

/** How often the page asks again while the analysis runs in the background. */
const POLL_MS = 4000;

const directionIcons = {
  rising: TrendingUp,
  declining: TrendingDown,
  stable: Minus,
};

const directionColors = {
  rising: "bg-status-success-bg text-status-success-fg",
  declining: "bg-status-danger-bg text-status-danger-fg",
  stable: "bg-status-pending-bg text-status-pending-fg",
};

export default function TrendingTopicsPage() {
  const t = useTranslations("trends");
  const locale = useLocale();
  const [state, setState] = useState<TrendsResponse | null>(null);
  const [error, setError] = useState("");
  const [tick, setTick] = useState(0);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let active = true;
    api.get<TrendsResponse>("/api/v1/ai/trends")
      .then((res) => active && (setState(res.data ?? null), setError("")))
      .catch(() => active && setError(t("failed")));
    return () => {
      active = false;
    };
  }, [tick, t]);

  // The analysis runs on the server; ask again until it is ready.
  const waiting = state?.status === "generating" || !!state?.refreshing;
  useEffect(() => {
    if (!waiting) return;
    const timer = setTimeout(() => setTick((n) => n + 1), POLL_MS);
    return () => clearTimeout(timer);
  }, [waiting, tick]);

  async function refresh() {
    setBusy(true);
    try {
      await api.post("/api/v1/ai/trends/refresh", {});
      setTick((n) => n + 1);
    } catch {
      setError(t("failed"));
    } finally {
      setBusy(false);
    }
  }

  const topics = state?.status === "ready" ? state.data ?? [] : [];
  const loading = state === null && !error;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">{t("title")}</h1>
          <p className="text-sm text-muted-foreground">
            {t("subtitle")}
          </p>
        </div>
        {state?.status === "ready" && (
          <Button variant="outline" onClick={refresh} disabled={busy || waiting}>
            {waiting ? <Loader2 className="size-4 animate-spin" /> : <Sparkles className="size-4" />}
            <span className="ms-2">{waiting ? t("analyzing") : t("refresh")}</span>
          </Button>
        )}
      </div>

      {error && <Alert variant="danger">{error}</Alert>}
      {state?.status === "not_configured" && <Alert variant="warning">{t("notConfigured")}</Alert>}
      {state?.status === "failed" && (
        <Alert variant="danger">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span>{state.error === "no_data" ? t("noData") : t("failed")}</span>
            <Button size="sm" variant="outline" onClick={refresh} disabled={busy}>{t("retry")}</Button>
          </div>
        </Alert>
      )}
      {(loading || state?.status === "generating") && (
        <Card>
          <CardContent className="py-12 text-center">
            <Loader2 className="mx-auto size-10 animate-spin text-primary" />
            <p className="mt-4 font-medium">{t("analyzing")}</p>
            <p className="mt-1 text-sm text-muted-foreground">{t("analyzingHint")}</p>
          </CardContent>
        </Card>
      )}
      {state?.status === "ready" && state.generated_at && (
        <p className="text-xs text-muted-foreground">
          {t("generatedAt")} <Ltr>{formatDateTime(state.generated_at, locale)}</Ltr>
          {state.refreshing && <> · {t("refreshing")}</>}
        </p>
      )}

      {topics.length > 0 && (
        <div className="grid gap-4 md:grid-cols-2">
          {topics.map((topic, i) => {
            const Icon = directionIcons[topic.direction] || Minus;
            const color = directionColors[topic.direction] || directionColors.stable;
            return (
              <Card key={i}>
                <CardHeader className="flex flex-row items-start justify-between pb-3">
                  <div>
                    <CardTitle className="text-base"><Bidi text={topic.topic_ar} /></CardTitle>
                    <Bidi as="p" block text={topic.topic_en} className="text-sm text-muted-foreground" />
                  </div>
                  <div className={`rounded-lg p-2 ${color}`}>
                    <Icon className="size-4" />
                  </div>
                </CardHeader>
                <CardContent>
                  <div className="flex items-center gap-3">
                    <Badge variant={topic.direction === "rising" ? "default" : "secondary"}>
                      {t(`directions.${topic.direction}`)}
                    </Badge>
                    <span className="text-xs text-muted-foreground">
                      {t("counts", { researchers: topic.researchers, publications: topic.publications })}
                    </span>
                    <div className="ms-auto text-sm font-bold">
                      <Ltr>{(topic.score * 100).toFixed(0)}%</Ltr>
                    </div>
                  </div>
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}

      {state?.status === "ready" && topics.length === 0 && (
        <Card>
          <CardContent className="py-12 text-center">
            <Sparkles className="mx-auto size-10 text-muted-foreground" />
            <p className="mt-4 text-muted-foreground">{t("empty")}</p>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
