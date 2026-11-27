import assert from "node:assert/strict";
import { test } from "node:test";
import { needsJournal, stageIndex, todayISO } from "./progress.ts";

test("the journal is asked for from submission on", () => {
  assert.equal(needsJournal("drafting"), false);
  assert.equal(needsJournal("internal_review"), false);
  assert.equal(needsJournal("submitted"), true);
  assert.equal(needsJournal("published"), true);
});

test("stage positions", () => {
  assert.equal(stageIndex(null), -1);
  assert.equal(stageIndex("started"), 0);
  assert.equal(stageIndex("published"), 8);
  assert.equal(stageIndex("dreaming"), -1);
});

test("today is formatted as an ISO date", () => {
  assert.equal(todayISO(new Date(2026, 0, 5)), "2026-01-05");
});
