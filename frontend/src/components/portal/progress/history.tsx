"use client";

import { useLocale, useTranslations } from "next-intl";
import { FileText } from "lucide-react";
import { downloadFile } from "@/lib/api";
import { Badge } from "@/components/ui/badge";
import { Bidi, Ltr } from "@/components/i18n/bidi";
import { formatDate, formatDateTime } from "@/lib/portal/types";
import type { ProgressUpdate } from "@/lib/portal/progress";

/** Every recorded stage, newest first, with who entered it and its document. */
export function ProgressHistory({ updates }: { updates: ProgressUpdate[] }) {
  const t = useTranslations("portal.progress");
  const locale = useLocale();
  if (updates.length === 0) return <p className="py-4 text-sm text-muted-foreground">{t("noUpdates")}</p>;

  return (
    <ol className="space-y-4 border-s ps-4">
      {updates.map((u) => (
        <li key={u.id} className="relative">
          <span className="absolute -start-[1.3rem] top-1.5 size-2.5 rounded-full bg-primary" aria-hidden />
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">{t(`stages.${u.stage}`)}</Badge>
            {u.percent !== null && <span className="text-xs tabular-nums text-muted-foreground"><Ltr>{u.percent}%</Ltr></span>}
            <Ltr className="text-xs text-muted-foreground">{formatDate(u.happened_on, locale)}</Ltr>
          </div>
          {u.journal_name && <p className="mt-1 text-sm">{t("journal")}: <Bidi text={u.journal_name} /></p>}
          {u.note && <Bidi as="p" block text={u.note} className="mt-1 whitespace-pre-line text-sm" />}
          {u.file_id && (
            <button type="button" onClick={() => downloadFile(`/api/v1/portal/files/${u.file_id}`, u.file_name ?? "document.pdf")}
              className="mt-1 inline-flex items-center gap-1 text-sm text-primary hover:underline">
              <FileText className="size-4" aria-hidden />
              <Bidi text={u.file_name ?? t("document")} />
            </button>
          )}
          <p className="mt-1 text-xs text-muted-foreground">
            {u.author_name && <>{t("by")} <Bidi text={u.author_name} /> · </>}
            {u.on_behalf && <>{t("onBehalf")} · </>}
            <Ltr>{formatDateTime(u.created_at, locale)}</Ltr>
          </p>
        </li>
      ))}
    </ol>
  );
}
