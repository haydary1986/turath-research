import assert from "node:assert/strict";
import { test } from "node:test";
import { EMPTY_AGREEMENT, toInput, type Agreement } from "./agreements.ts";

test("an existing agreement becomes form values with dates trimmed to YYYY-MM-DD", () => {
  const a: Agreement = {
    id: "1", partner_name_ar: "جامعة بغداد", partner_name_en: null, partner_kind: "university",
    title_ar: "توأمة", title_en: null, type: "twinning", status: "active", effective_status: "active",
    expiring_soon: false, scope_ar: null, scope_en: null, college_id: null, college_name: null,
    signed_at: "2026-01-10T00:00:00Z", expires_at: null, file_id: null, can_manage: true, updated_at: "",
  };
  const input = toInput(a);
  assert.equal(input.signed_at, "2026-01-10");
  assert.equal(input.expires_at, "");
  assert.equal(input.partner_name_en, "");
  assert.equal(input.college_id, "");
  assert.deepEqual(Object.keys(input).sort(), Object.keys(EMPTY_AGREEMENT).sort());
});
