"use client";

import { useTranslations } from "next-intl";
import { Check } from "lucide-react";
import { cn } from "@/lib/utils";
import { PROGRESS_STAGES, stageIndex } from "@/lib/portal/progress";

/** The nine research stages, with those reached so far marked; compact for list rows. */
export function StageTrack({ stage, compact }: { stage: string | null; compact?: boolean }) {
  const t = useTranslations("portal.progress.stages");
  const current = stageIndex(stage);

  return (
    <ol className={cn("flex items-start overflow-x-auto", compact ? "gap-0.5" : "py-2")} aria-label={t("label")}>
      {PROGRESS_STAGES.map((key, i) => {
        const done = i < current || (i === current && key === "published");
        const now = i === current && key !== "published";
        return (
          <li key={key} aria-current={now ? "step" : undefined}
            className={cn("relative flex flex-1 flex-col items-center text-center", compact ? "min-w-3" : "min-w-16 gap-1.5 px-0.5")}>
            {compact ? (
              <span title={t(key)} className={cn("h-1.5 w-full rounded-full", done || now ? "bg-primary" : "bg-border", now && "bg-accent")} />
            ) : (
              <>
                <span className={cn(
                  "flex size-7 items-center justify-center rounded-full border-2 text-xs font-bold",
                  done ? "border-primary bg-primary text-primary-foreground"
                    : now ? "border-accent bg-background text-accent ring-2 ring-accent/30"
                    : "border-border text-muted-foreground",
                )}>
                  {done ? <Check className="size-3.5" aria-hidden /> : i + 1}
                </span>
                <span className={cn("text-[11px] leading-tight", now ? "font-bold" : done ? "" : "text-muted-foreground")}>{t(key)}</span>
              </>
            )}
          </li>
        );
      })}
    </ol>
  );
}
