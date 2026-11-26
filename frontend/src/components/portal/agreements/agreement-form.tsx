"use client";

import { useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { DataOption } from "@/components/i18n/data-option";
import { NativeSelect, Textarea } from "@/components/portal/form-controls";
import { usePortalErrors } from "@/components/portal/use-portal-errors";
import {
  AGREEMENT_STATUSES, AGREEMENT_TYPES, AGREEMENTS_API, EMPTY_AGREEMENT, PARTNER_KINDS, toInput,
  type Agreement, type AgreementInput,
} from "@/lib/portal/agreements";
import type { Org } from "@/lib/portal/types";

interface AgreementFormProps {
  existing: Agreement | null;
  colleges: Org[];
  onSaved: () => void;
  onCancel: () => void;
}

function Field({ id, label, children, wide }: { id: string; label: string; children: React.ReactNode; wide?: boolean }) {
  return (
    <div className={`space-y-1.5 ${wide ? "md:col-span-2" : ""}`}>
      <Label htmlFor={id}>{label}</Label>
      {children}
    </div>
  );
}

/** Add or edit one agreement; the signed copy (PDF) is uploaded with the save. */
export function AgreementForm({ existing, colleges, onSaved, onCancel }: AgreementFormProps) {
  const t = useTranslations("portal.agreements");
  const locale = useLocale();
  const toMessage = usePortalErrors();
  const [form, setForm] = useState<AgreementInput>(existing ? toInput(existing) : EMPTY_AGREEMENT);
  const [file, setFile] = useState<File | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const set = (patch: Partial<AgreementInput>) => setForm((prev) => ({ ...prev, ...patch }));

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (file && file.type !== "application/pdf" && !file.name.toLowerCase().endsWith(".pdf")) {
      setError(t("pdfOnly"));
      return;
    }
    setBusy(true);
    try {
      const res = existing
        ? await api.put<Agreement>(AGREEMENTS_API.one(existing.id), form)
        : await api.post<Agreement>(AGREEMENTS_API.list, form);
      if (file && res.data) await api.upload(AGREEMENTS_API.file(res.data.id), file);
      onSaved();
    } catch (err) {
      setError(toMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{existing ? t("editTitle") : t("addTitle")}</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={save} className="grid gap-4 md:grid-cols-2">
          {error && <div className="md:col-span-2"><Alert variant="danger">{error}</Alert></div>}
          <Field id="ag-partner" label={`${t("partner")} *`}>
            <Input id="ag-partner" dir="rtl" required maxLength={255} value={form.partner_name_ar}
              onChange={(e) => set({ partner_name_ar: e.target.value })} placeholder={t("partnerPlaceholder")} />
          </Field>
          <Field id="ag-partner-en" label={t("partnerEn")}>
            <Input id="ag-partner-en" dir="ltr" maxLength={255} value={form.partner_name_en}
              onChange={(e) => set({ partner_name_en: e.target.value })} />
          </Field>
          <Field id="ag-title" label={`${t("agreementTitle")} *`} wide>
            <Input id="ag-title" dir="rtl" required maxLength={300} value={form.title_ar}
              onChange={(e) => set({ title_ar: e.target.value })} />
          </Field>
          <Field id="ag-title-en" label={t("agreementTitleEn")} wide>
            <Input id="ag-title-en" dir="ltr" maxLength={300} value={form.title_en}
              onChange={(e) => set({ title_en: e.target.value })} />
          </Field>
          <Field id="ag-type" label={`${t("type")} *`}>
            <NativeSelect id="ag-type" className="h-9 w-full" value={form.type} onChange={(e) => set({ type: e.target.value })}>
              {AGREEMENT_TYPES.map((v) => <option key={v} value={v}>{t(`types.${v}`)}</option>)}
            </NativeSelect>
          </Field>
          <Field id="ag-kind" label={t("partnerKind")}>
            <NativeSelect id="ag-kind" className="h-9 w-full" value={form.partner_kind} onChange={(e) => set({ partner_kind: e.target.value })}>
              {PARTNER_KINDS.map((v) => <option key={v} value={v}>{t(`partnerKinds.${v}`)}</option>)}
            </NativeSelect>
          </Field>
          <Field id="ag-status" label={`${t("status")} *`}>
            <NativeSelect id="ag-status" className="h-9 w-full" value={form.status} onChange={(e) => set({ status: e.target.value })}>
              {AGREEMENT_STATUSES.map((v) => <option key={v} value={v}>{t(`statuses.${v}`)}</option>)}
            </NativeSelect>
          </Field>
          <Field id="ag-college" label={t("college")}>
            <NativeSelect id="ag-college" className="h-9 w-full" value={form.college_id} onChange={(e) => set({ college_id: e.target.value })}>
              <option value="">{t("wholeUniversity")}</option>
              {colleges.map((c) => <DataOption key={c.id} value={c.id} ar={c.name_ar} en={c.name_en} locale={locale} />)}
            </NativeSelect>
          </Field>
          <Field id="ag-signed" label={`${t("signedAt")}${form.status === "active" ? " *" : ""}`}>
            <Input id="ag-signed" type="date" dir="ltr" value={form.signed_at} onChange={(e) => set({ signed_at: e.target.value })} />
          </Field>
          <Field id="ag-expires" label={t("expiresAt")}>
            <Input id="ag-expires" type="date" dir="ltr" min={form.signed_at || undefined} value={form.expires_at}
              onChange={(e) => set({ expires_at: e.target.value })} />
          </Field>
          <Field id="ag-scope" label={t("scope")} wide>
            <Textarea id="ag-scope" maxLength={2000} value={form.scope_ar} onChange={(e) => set({ scope_ar: e.target.value })} />
          </Field>
          <Field id="ag-file" label={existing?.file_id ? t("replaceFile") : t("file")} wide>
            <Input id="ag-file" type="file" accept="application/pdf,.pdf" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />
            <p className="text-xs text-muted-foreground">{t("fileHint")}</p>
          </Field>
          <div className="flex justify-end gap-2 md:col-span-2">
            <Button type="button" variant="outline" onClick={onCancel}>{t("cancel")}</Button>
            <Button type="submit" disabled={busy}>{busy ? t("saving") : t("save")}</Button>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
