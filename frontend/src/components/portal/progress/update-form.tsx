"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, Textarea } from "@/components/portal/form-controls";
import { usePortalErrors } from "@/components/portal/use-portal-errors";
import {
  PROGRESS_API, PROGRESS_STAGES, needsJournal, todayISO, type ProgressDetail, type ProgressPlan,
} from "@/lib/portal/progress";

interface UpdateFormProps {
  plan: ProgressPlan;
  onSaved: (detail: ProgressDetail) => void;
}

/** Records the stage the research reached, with the date, a percentage, a note, the journal and a PDF. */
export function UpdateForm({ plan, onSaved }: UpdateFormProps) {
  const t = useTranslations("portal.progress");
  const toMessage = usePortalErrors();
  const [stage, setStage] = useState<string>(plan.stage ?? "started");
  const [percent, setPercent] = useState(plan.percent?.toString() ?? "");
  const [happenedOn, setHappenedOn] = useState(todayISO());
  const [journal, setJournal] = useState(plan.journal_name ?? "");
  const [note, setNote] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const published = stage === "published";

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (file && file.type !== "application/pdf" && !file.name.toLowerCase().endsWith(".pdf")) {
      setError(t("pdfOnly"));
      return;
    }
    setBusy(true);
    try {
      const res = await api.post<ProgressDetail>(PROGRESS_API.add(plan.id), {
        stage, note, happened_on: happenedOn,
        percent: published ? 100 : percent === "" ? null : Number(percent),
        journal_name: needsJournal(stage) ? journal : "",
      });
      let detail = res.data;
      // The newest update comes first; the document is attached to it.
      if (file && detail?.updates[0]) {
        detail = (await api.upload<ProgressDetail>(PROGRESS_API.file(detail.updates[0].id), file)).data ?? detail;
      }
      if (detail) onSaved(detail);
      setNote("");
      setFile(null);
    } catch (err) {
      setError(toMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("updateTitle")}</CardTitle>
        {plan.can_update && plan.applicant_name && <p className="text-xs text-muted-foreground">{t("updateHint")}</p>}
      </CardHeader>
      <CardContent>
        <form onSubmit={save} className="grid gap-4 md:grid-cols-3">
          {error && <div className="md:col-span-3"><Alert variant="danger">{error}</Alert></div>}
          <div className="space-y-1.5">
            <Label htmlFor="pg-stage">{t("stage")} *</Label>
            <NativeSelect id="pg-stage" className="h-9 w-full" value={stage} onChange={(e) => setStage(e.target.value)}>
              {PROGRESS_STAGES.map((s) => <option key={s} value={s}>{t(`stages.${s}`)}</option>)}
            </NativeSelect>
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="pg-percent">{t("percent")}</Label>
            <Input id="pg-percent" type="number" min={0} max={100} dir="ltr" disabled={published}
              value={published ? "100" : percent} onChange={(e) => setPercent(e.target.value)} />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="pg-date">{t("happenedOn")} *</Label>
            <Input id="pg-date" type="date" dir="ltr" required max={todayISO()} value={happenedOn} onChange={(e) => setHappenedOn(e.target.value)} />
          </div>
          {needsJournal(stage) && (
            <div className="space-y-1.5 md:col-span-3">
              <Label htmlFor="pg-journal">{t("journal")} *</Label>
              <Input id="pg-journal" required maxLength={300} value={journal} onChange={(e) => setJournal(e.target.value)} />
            </div>
          )}
          <div className="space-y-1.5 md:col-span-3">
            <Label htmlFor="pg-note">{t("note")}</Label>
            <Textarea id="pg-note" maxLength={2000} placeholder={t("notePlaceholder")} value={note} onChange={(e) => setNote(e.target.value)} />
          </div>
          <div className="space-y-1.5 md:col-span-2">
            <Label htmlFor="pg-file">{t("file")}</Label>
            <Input id="pg-file" type="file" accept="application/pdf,.pdf" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />
            <p className="text-xs text-muted-foreground">{t("fileHint")}</p>
          </div>
          <div className="flex items-end justify-end">
            <Button type="submit" disabled={busy}>{busy ? t("saving") : t("save")}</Button>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
