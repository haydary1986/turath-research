"use client";

import { useEffect, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { Handshake, Plus } from "lucide-react";
import { api } from "@/lib/api";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { DataOption } from "@/components/i18n/data-option";
import { NativeSelect } from "@/components/portal/form-controls";
import { RequireAuth } from "@/components/portal/require-auth";
import { usePortalErrors } from "@/components/portal/use-portal-errors";
import { AgreementForm } from "@/components/portal/agreements/agreement-form";
import { AgreementsTable } from "@/components/portal/agreements/agreements-table";
import {
  AGREEMENT_STATUS_FILTERS, AGREEMENT_TYPES, AGREEMENTS_API, type Agreement, type AgreementList,
} from "@/lib/portal/agreements";
import type { Org } from "@/lib/portal/types";

const STATS = ["total", "active", "twinning", "expiring", "negotiation"] as const;

/** «الاتفاقيات المحلية»: the register of local agreements, twinning included. */
function AgreementsPage() {
  const t = useTranslations("portal.agreements");
  const locale = useLocale();
  const toMessage = usePortalErrors();
  const [filters, setFilters] = useState({ q: "", type: "", status: "", college_id: "" });
  const [reload, setReload] = useState(0);
  const [result, setResult] = useState<{ query: string; data: AgreementList | null; error: string }>({ query: "", data: null, error: "" });
  const [colleges, setColleges] = useState<Org[]>([]);
  const [editing, setEditing] = useState<Agreement | "new" | null>(null);

  const params = new URLSearchParams(Object.entries(filters).filter(([, v]) => v.trim() !== ""));
  const query = `${params.toString()}#${reload}`;

  useEffect(() => {
    let active = true;
    const timer = setTimeout(() => {
      api.get<AgreementList>(`${AGREEMENTS_API.list}?${query.split("#")[0]}`)
        .then((res) => active && setResult({ query, data: res.data ?? null, error: "" }))
        .catch((err) => active && setResult({ query, data: null, error: toMessage(err) }));
    }, 250);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [query, toMessage]);

  useEffect(() => {
    let active = true;
    api.get<Org[]>("/api/v1/colleges").then((res) => active && setColleges(res.data ?? [])).catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);

  async function remove(a: Agreement) {
    if (!window.confirm(t("deleteConfirm", { title: a.title_ar }))) return;
    try {
      await api.delete(AGREEMENTS_API.one(a.id));
      setReload((n) => n + 1);
    } catch (err) {
      setResult((prev) => ({ ...prev, error: toMessage(err) }));
    }
  }

  const data = result.data;
  const loading = result.query !== query;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex items-start gap-3">
          <div className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <Handshake className="size-5" aria-hidden />
          </div>
          <div>
            <h1 className="text-2xl font-bold">{t("title")}</h1>
            <p className="text-sm text-muted-foreground">{t("intro")}</p>
          </div>
        </div>
        {data?.can_create && editing === null && (
          <Button onClick={() => setEditing("new")}>
            <Plus className="size-4" aria-hidden />
            {t("add")}
          </Button>
        )}
      </div>

      {result.error && <Alert variant="danger">{result.error}</Alert>}

      {data && (
        <div className="grid gap-3 sm:grid-cols-3 lg:grid-cols-5">
          {STATS.map((k) => (
            <button key={k} type="button"
              onClick={() => setFilters((f) => ({ ...f, status: k === "expiring" || k === "active" || k === "negotiation" ? k : "", type: k === "twinning" ? "twinning" : "" }))}
              className="rounded-xl border bg-card p-4 text-start transition-shadow hover:shadow-md focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none">
              <div className={`text-2xl font-bold tabular-nums ${k === "expiring" && data.summary.expiring > 0 ? "text-status-danger-fg" : "text-primary"}`}>
                {data.summary[k]}
              </div>
              <div className="mt-1 text-sm text-muted-foreground">{t(`stats.${k}`)}</div>
            </button>
          ))}
        </div>
      )}

      {editing !== null && (
        <AgreementForm existing={editing === "new" ? null : editing} colleges={colleges}
          onCancel={() => setEditing(null)} onSaved={() => { setEditing(null); setReload((n) => n + 1); }} />
      )}

      <Card>
        <CardHeader>
          <div className="grid gap-3 md:grid-cols-4">
            <Input type="search" placeholder={t("searchPlaceholder")} aria-label={t("search")} value={filters.q}
              onChange={(e) => setFilters((f) => ({ ...f, q: e.target.value }))} />
            <NativeSelect aria-label={t("type")} className="h-9" value={filters.type} onChange={(e) => setFilters((f) => ({ ...f, type: e.target.value }))}>
              <option value="">{t("allTypes")}</option>
              {AGREEMENT_TYPES.map((v) => <option key={v} value={v}>{t(`types.${v}`)}</option>)}
            </NativeSelect>
            <NativeSelect aria-label={t("status")} className="h-9" value={filters.status} onChange={(e) => setFilters((f) => ({ ...f, status: e.target.value }))}>
              <option value="">{t("allStatuses")}</option>
              {AGREEMENT_STATUS_FILTERS.map((v) => <option key={v} value={v}>{t(`statusFilters.${v}`)}</option>)}
            </NativeSelect>
            <NativeSelect aria-label={t("college")} className="h-9" value={filters.college_id} onChange={(e) => setFilters((f) => ({ ...f, college_id: e.target.value }))}>
              <option value="">{t("allColleges")}</option>
              <option value="university">{t("wholeUniversity")}</option>
              {colleges.map((c) => <DataOption key={c.id} value={c.id} ar={c.name_ar} en={c.name_en} locale={locale} />)}
            </NativeSelect>
          </div>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          {!data && loading ? (
            <p className="py-8 text-center text-muted-foreground">{t("loading")}</p>
          ) : !data || data.items.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">{t("empty")}</p>
          ) : (
            <div className={loading ? "opacity-60" : undefined}>
              <AgreementsTable items={data.items} onEdit={(a) => setEditing(a)} onDelete={remove} />
            </div>
          )}
        </CardContent>
      </Card>
      <p className="text-xs text-muted-foreground">{t("fs003Note")}</p>
    </div>
  );
}

export default function Page() {
  return (
    <RequireAuth>
      <AgreementsPage />
    </RequireAuth>
  );
}
