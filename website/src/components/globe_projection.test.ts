import assert from "node:assert/strict";
import test from "node:test";
import { globePaths } from "./globe_projection.ts";

test("a full turn restores the original dots in either direction", () => {
  const initial = globePaths();
  assert.notEqual(globePaths(180).land, initial.land);
  assert.deepEqual(globePaths(360), initial);
  assert.deepEqual(globePaths(-360), initial);
});

test("tilting between hemispheres keeps land and sea in the cap", () => {
  const north = globePaths(0, 30);
  const south = globePaths(0, -150);
  assert.notEqual(north.land, south.land);
  for (const paths of [north, south]) {
    assert.ok(paths.land.length > 0);
    assert.ok(paths.sea.length > 0);
    assert.doesNotMatch(paths.land + paths.sea, /NaN|Infinity/);
  }
});
