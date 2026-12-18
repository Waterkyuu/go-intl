import assert from "node:assert/strict";
import test from "node:test";
import { globePaths, radius } from "./globe_projection.ts";

test("relative dot positions stay inside the visible cap on each path", () => {
  for (const paths of [globePaths(), globePaths(135, -90)]) {
    for (const path of Object.values(paths)) {
      let x = 0;
      let y = 0;
      for (const dot of path.split("h0").slice(0, -1)) {
        const [, dx, dy] = /^m(-?\d+) (-?\d+)$/.exec(dot)!;
        x += Number(dx);
        y += Number(dy);
        assert.ok(y >= 0 && y <= radius / 2 + 2);
        // Rounding both coordinates can move a dot slightly outside the sphere.
        assert.ok(Math.hypot(x, radius - y) <= radius + 1);
      }
      assert.ok(path.endsWith("h0"));
    }
  }
});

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
