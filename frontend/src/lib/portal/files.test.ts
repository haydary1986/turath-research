import assert from "node:assert/strict";
import { test } from "node:test";
import { formatBytes, linkHref } from "./files.ts";

test("each linked record opens in its portal page", () => {
  assert.equal(linkHref({ link_type: "request", link_id: "r1" }), "/portal/requests/r1");
  assert.equal(linkHref({ link_type: "progress", link_id: "p1" }), "/portal/research-progress/p1");
  assert.equal(linkHref({ link_type: "agreement", link_id: "a1" }), "/portal/agreements");
  assert.equal(linkHref({ link_type: "unlinked", link_id: null }), null);
  assert.equal(linkHref({ link_type: "request", link_id: null }), null);
});

test("sizes read naturally", () => {
  assert.equal(formatBytes(900), "900 B");
  assert.equal(formatBytes(2048), "2 KB");
  assert.equal(formatBytes(3 * 1024 * 1024), "3.0 MB");
});
