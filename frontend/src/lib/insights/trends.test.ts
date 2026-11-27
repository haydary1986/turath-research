import assert from "node:assert/strict";
import { test } from "node:test";
import { EMPTY_TREND_FILTERS, filterTopics, type TrendTopic } from "./trends.ts";

const topic = (id: string, name: string, field: string, recent: number, previous: number, direction: TrendTopic["direction"]): TrendTopic =>
  ({ id, name, subfield: "", field, recent, previous, delta: recent - previous, direction, citations: 0 });

const topics = [
  topic("T1", "MXene Materials", "Materials Science", 16, 1, "rising"),
  topic("T2", "IoT Computing", "Computer Science", 3, 13, "declining"),
  topic("T3", "Quantum Dots", "Materials Science", 9, 0, "new"),
  topic("T4", "Blockchain", "Computer Science", 20, 18, "rising"),
];

test("default order puts the biggest growth first", () => {
  assert.deepEqual(filterTopics(topics, EMPTY_TREND_FILTERS).map((t) => t.id), ["T1", "T3", "T4", "T2"]);
});

test("filters by field, direction and text", () => {
  assert.deepEqual(filterTopics(topics, { ...EMPTY_TREND_FILTERS, field: "Materials Science" }).map((t) => t.id), ["T1", "T3"]);
  assert.deepEqual(filterTopics(topics, { ...EMPTY_TREND_FILTERS, direction: "declining" }).map((t) => t.id), ["T2"]);
  assert.deepEqual(filterTopics(topics, { ...EMPTY_TREND_FILTERS, q: "quantum" }).map((t) => t.id), ["T3"]);
});

test("sorts by activity or name", () => {
  assert.deepEqual(filterTopics(topics, { ...EMPTY_TREND_FILTERS, sort: "active" }).map((t) => t.id), ["T4", "T1", "T3", "T2"]);
  assert.deepEqual(filterTopics(topics, { ...EMPTY_TREND_FILTERS, sort: "name" }).map((t) => t.id), ["T4", "T2", "T1", "T3"]);
});
