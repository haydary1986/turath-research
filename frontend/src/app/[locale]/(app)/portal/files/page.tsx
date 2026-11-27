"use client";

import { useEffect, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { Download, FolderOpen } from "lucide-react";
import { Link } from "@/i18n/routing";
import { api, downloadFile } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Bidi, Ltr } from "@/components/i18n/bidi";
import { NativeSelect } from "@/components/portal/form-controls";
import { RequireAuth } from "@/components/portal/require-auth";
import { usePortalErrors } from "@/components/portal/use-portal-errors";
import { FILE_GROUPS, formatBytes, linkHref, type FileManagerList } from "@/lib/portal/files";
import { formatDateTime } from "@/lib/portal/types";

const PAGE_SIZE = 50;

/** «مدير الملفات» (admin): browse every upload and see what it belongs to. */
function FileManager() {
  const t = useTranslations("portal.files");
  const locale = useLocale();
  const toMessage = usePortalErrors();
  const [filters, setFilters] = useState({ q: "", group: "" });
  const [page, setPage] = useState(1);
  const params = new URLSearchParams({ page: String(page), limit: String(PAGE_SIZE) });
  if (filters.q.trim()) params.set("q", filters.q.trim());
  if (filters.group) params.set("group", filters.group);
  const query = params.toString();
  const [result, setResult] = useState<{ query: string; data: FileManagerList | null; error: string }>({ query: "", data: null, error: "" });

  useEffect(() => {
    let active = true;
    const timer = setTimeout(() => {
      api.get<FileManagerList>(`/api/v1/admin/files?${query}`)
        .then((res) => active && setResult({ query, data: res.data ?? null, error: "" }))
        .catch((err) => active && setResult({ query, data: null, error: toMessage(err) }));
    }, 250);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [query, toMessage]);

  const data = result.data;
  const pages = data ? Math.max(1, Math.ceil(data.total / PAGE_SIZE)) : 1;
  const setFilter = (patch: Partial<typeof filters>) => {
    setFilters((f) => ({ ...f, ...patch }));
    setPage(1);
  };

  return (
    <div className="space-y-6">
      <div className="flex items-start gap-3">
        <div className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
          <FolderOpen className="size-5" aria-hidden />
        </div>
        <div>
          <h1 className="text-2xl font-bold">{t("title")}</h1>
          <p className="text-sm text-muted-foreground">{t("intro")}</p>
        </div>
      </div>
      {result.error && <Alert variant="danger">{result.error}</Alert>}
      {data && (
        <div className="grid gap-3 sm:grid-cols-3">
          {[
            { label: t("count"), value: <Ltr>{data.total}</Ltr> },
            { label: t("storage"), value: <Ltr>{formatBytes(data.total_bytes)}</Ltr> },
            { label: t("saved"), value: <Ltr>{formatBytes(data.saved_bytes)}</Ltr> },
          ].map((s) => (
            <div key={s.label} className="rounded-xl border bg-card p-4">
              <div className="text-2xl font-bold text-primary">{s.value}</div>
              <div className="mt-1 text-sm text-muted-foreground">{s.label}</div>
            </div>
          ))}
        </div>
      )}
      <Card>
        <CardHeader>
          <div className="grid gap-3 md:grid-cols-3">
            <Input type="search" className="md:col-span-2" aria-label={t("search")} placeholder={t("searchPlaceholder")}
              value={filters.q} onChange={(e) => setFilter({ q: e.target.value })} />
            <NativeSelect aria-label={t("group")} className="h-9" value={filters.group} onChange={(e) => setFilter({ group: e.target.value })}>
              <option value="">{t("allGroups")}</option>
              {FILE_GROUPS.map((g) => <option key={g} value={g}>{t(`groups.${g}`)}</option>)}
            </NativeSelect>
          </div>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          {!data ? (
            <p className="py-8 text-center text-muted-foreground">{t("loading")}</p>
          ) : data.items.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">{t("empty")}</p>
          ) : (
            <Table className={result.query !== query ? "opacity-60" : undefined}>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("file")}</TableHead>
                  <TableHead>{t("belongsTo")}</TableHead>
                  <TableHead>{t("uploadedBy")}</TableHead>
                  <TableHead>{t("size")}</TableHead>
                  <TableHead>{t("date")}</TableHead>
                  <TableHead />
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.items.map((f) => {
                  const href = linkHref(f);
                  return (
                    <TableRow key={f.id} className="align-top">
                      <TableCell className="max-w-64 whitespace-normal"><Bidi text={f.original_name} /></TableCell>
                      <TableCell className="max-w-80 whitespace-normal">
                        <Badge variant="outline">{t(`links.${f.link_type}`)}</Badge>
                        {f.link_label && (
                          <div className="mt-1 text-sm">
                            {href ? <Link href={href} className="text-primary hover:underline"><Bidi text={f.link_label} /></Link> : <Bidi text={f.link_label} />}
                          </div>
                        )}
                        {f.link_owner && <div className="text-xs text-muted-foreground"><Bidi text={f.link_owner} /></div>}
                      </TableCell>
                      <TableCell className="whitespace-normal">{f.uploaded_by ? <Bidi text={f.uploaded_by} /> : "—"}</TableCell>
                      <TableCell>
                        <Ltr>{formatBytes(f.size_bytes)}</Ltr>
                        {f.original_size_bytes !== null && f.original_size_bytes > f.size_bytes && (
                          <div className="text-xs text-muted-foreground">{t("compressedFrom")} <Ltr>{formatBytes(f.original_size_bytes)}</Ltr></div>
                        )}
                      </TableCell>
                      <TableCell><Ltr>{formatDateTime(f.created_at, locale)}</Ltr></TableCell>
                      <TableCell>
                        <Button variant="ghost" size="icon" aria-label={t("download")}
                          onClick={() => downloadFile(`/api/v1/portal/files/${f.id}`, f.original_name)}>
                          <Download className="size-4" aria-hidden />
                        </Button>
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          )}
          {pages > 1 && (
            <nav aria-label={t("pagination")} className="mt-4 flex items-center justify-center gap-3">
              <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>{t("previous")}</Button>
              <span className="text-sm tabular-nums">{t("pageOf", { page, pages })}</span>
              <Button variant="outline" size="sm" disabled={page >= pages} onClick={() => setPage((p) => p + 1)}>{t("next")}</Button>
            </nav>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

export default function Page() {
  const role = useAuth((s) => s.user?.role);
  return <RequireAuth>{role === "admin" ? <FileManager /> : null}</RequireAuth>;
}
