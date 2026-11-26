"use client";

import { useLocale, useTranslations } from "next-intl";
import { FileText, Pencil, Trash2 } from "lucide-react";
import { downloadFile } from "@/lib/api";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Bidi, Ltr } from "@/components/i18n/bidi";
import { cn } from "@/lib/utils";
import { FAMILY_TINT } from "@/lib/portal/status";
import { formatDate } from "@/lib/portal/types";
import type { Agreement } from "@/lib/portal/agreements";

const STATUS_TINT: Record<string, string> = {
  active: FAMILY_TINT.success,
  negotiation: FAMILY_TINT.warning,
  expired: FAMILY_TINT.neutral,
};

interface AgreementsTableProps {
  items: Agreement[];
  onEdit: (a: Agreement) => void;
  onDelete: (a: Agreement) => void;
}

/** The register: partner and title, type, scope (college), dates, status and the signed copy. */
export function AgreementsTable({ items, onEdit, onDelete }: AgreementsTableProps) {
  const t = useTranslations("portal.agreements");
  const locale = useLocale();

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead className="w-[34%]">{t("partnerAndTitle")}</TableHead>
          <TableHead>{t("type")}</TableHead>
          <TableHead>{t("college")}</TableHead>
          <TableHead>{t("signedAt")}</TableHead>
          <TableHead>{t("expiresAt")}</TableHead>
          <TableHead>{t("status")}</TableHead>
          <TableHead />
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((a) => (
          <TableRow key={a.id} className="align-top">
            <TableCell className="whitespace-normal">
              <Bidi as="p" block text={a.partner_name_ar} className="font-semibold" />
              <Bidi as="p" block text={a.title_ar} className="text-sm text-muted-foreground" />
            </TableCell>
            <TableCell>
              <Badge variant="outline" className={a.type === "twinning" ? "border-accent/40 text-accent" : undefined}>
                {t(`types.${a.type}`)}
              </Badge>
            </TableCell>
            <TableCell className="whitespace-normal">
              {a.college_name ? <Bidi text={a.college_name} /> : <span className="text-muted-foreground">{t("wholeUniversity")}</span>}
            </TableCell>
            <TableCell>{a.signed_at ? <Ltr>{formatDate(a.signed_at, locale)}</Ltr> : "—"}</TableCell>
            <TableCell className={cn(a.expiring_soon && "font-semibold text-status-danger-fg")}>
              {a.expires_at ? <Ltr>{formatDate(a.expires_at, locale)}</Ltr> : t("openEnded")}
              {a.expiring_soon && <div className="text-xs font-normal">{t("endingSoon")}</div>}
            </TableCell>
            <TableCell>
              <Badge variant="secondary" className={STATUS_TINT[a.effective_status]}>{t(`statuses.${a.effective_status}`)}</Badge>
            </TableCell>
            <TableCell>
              <div className="flex justify-end gap-1">
                {a.file_id && (
                  <Button variant="ghost" size="icon" aria-label={t("downloadCopy")}
                    onClick={() => downloadFile(`/api/v1/portal/files/${a.file_id}`, `${a.title_ar}.pdf`)}>
                    <FileText className="size-4" aria-hidden />
                  </Button>
                )}
                {a.can_manage && (
                  <>
                    <Button variant="ghost" size="icon" aria-label={t("edit")} onClick={() => onEdit(a)}>
                      <Pencil className="size-4" aria-hidden />
                    </Button>
                    <Button variant="ghost" size="icon" aria-label={t("delete")} onClick={() => onDelete(a)}>
                      <Trash2 className="size-4 text-status-danger-fg" aria-hidden />
                    </Button>
                  </>
                )}
              </div>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
