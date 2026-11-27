"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { useTranslations } from "next-intl";
import { ArrowRight, ExternalLink } from "lucide-react";
import { Link } from "@/i18n/routing";
import { api } from "@/lib/api";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Ltr } from "@/components/i18n/bidi";
import { cn } from "@/lib/utils";
import type { TrendTopic } from "@/lib/insights/trends";
import { DIRECTION_STYLE } from "@/components/insights/direction-style";

interface TopicResponse {
  topic: TrendTopic;
  recent_from: number;
  recent_to: number;
  previous_from: number;
  previous_to: number;
}

/** One topic: its counts and the university's papers in it, each with its link. */
export default function TrendTopicPage() {
  const { id } = useParams<{ id: string }>();
  const t = useTranslations("trends");
  const [state, setState] = useState<{ id: string; data: TopicResponse | null }>({ id: "", data: null });

  useEffect(() => {
    let active = true;
    api.get<TopicResponse>(`/api/v1/insights/trends/${encodeURIComponent(id)}`)
      .then((res) => active && setState({ id, data: res.data ?? null }))
      .catch(() => active && setState({ id, data: null }));
    return () => {
      active = false;
    };
  }, [id]);

  if (state.id !== id) return <p className="text-center text-muted-foreground">{t("analyzing")}</p>;
  if (!state.data) return <Alert variant="danger">{t("topicNotFound")}</Alert>;
  const { topic } = state.data;
  const style = DIRECTION_STYLE[topic.direction];

  return (
    <div className="space-y-6">
      <Button variant="outline" size="sm" nativeButton={false} render={<Link href="/insights/trends" />}>
        <ArrowRight className="size-4 ltr:-scale-x-100" aria-hidden />
        {t("title")}
      </Button>
      <div>
        <h1 className="text-2xl font-bold"><Ltr>{topic.name}</Ltr></h1>
        <p className="text-sm text-muted-foreground"><Ltr>{topic.field} · {topic.subfield}</Ltr></p>
      </div>
      <div className="grid gap-3 sm:grid-cols-4">
        <div className="rounded-xl border bg-card p-4">
          <Badge variant="secondary" className={cn(style.tint)}>{t(`directions.${topic.direction}`)}</Badge>
        </div>
        <div className="rounded-xl border bg-card p-4">
          <div className="text-2xl font-bold text-primary"><Ltr>{topic.recent}</Ltr></div>
          <div className="text-sm text-muted-foreground"><Ltr>{state.data.recent_from}–{state.data.recent_to}</Ltr></div>
        </div>
        <div className="rounded-xl border bg-card p-4">
          <div className="text-2xl font-bold"><Ltr>{topic.previous}</Ltr></div>
          <div className="text-sm text-muted-foreground"><Ltr>{state.data.previous_from}–{state.data.previous_to}</Ltr></div>
        </div>
        <div className="rounded-xl border bg-card p-4">
          <div className="text-2xl font-bold"><Ltr>{topic.citations}</Ltr></div>
          <div className="text-sm text-muted-foreground">{t("citations")}</div>
        </div>
      </div>

      <Card>
        <CardHeader><CardTitle>{t("works", { count: topic.works?.length ?? 0 })}</CardTitle></CardHeader>
        <CardContent>
          <ol className="divide-y">
            {(topic.works ?? []).map((w) => (
              <li key={w.openalex} className="py-3">
                <a href={w.url} target="_blank" rel="noopener noreferrer" dir="ltr" data-bidi=""
                  className="inline-flex items-start gap-1.5 font-medium text-primary hover:underline">
                  {w.title}
                  <ExternalLink className="mt-1 size-3.5 shrink-0" aria-hidden />
                </a>
                <p className="mt-1 text-xs text-muted-foreground">
                  <Ltr>{w.year}{w.venue ? ` · ${w.venue}` : ""}</Ltr> · {t("citedBy", { count: w.citations })}
                </p>
                {w.authors && w.authors.length > 0 && (
                  <p className="mt-0.5 text-xs"><Ltr>{w.authors.join(", ")}</Ltr></p>
                )}
                <a href={w.openalex} target="_blank" rel="noopener noreferrer" dir="ltr" data-bidi="" className="text-xs text-muted-foreground hover:underline">
                  OpenAlex
                </a>
              </li>
            ))}
          </ol>
        </CardContent>
      </Card>
    </div>
  );
}
