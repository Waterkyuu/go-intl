import { landBands, southernLandBands } from "./land_bands.ts";

const radians = Math.PI / 180;
export const radius = 540;
export const initialTilt = -13;

// Keep the same dots on the sphere across the static render and every drag.
function globeDots() {
  const dots = [];
  let seed = 42;
  function random() {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
    return seed / 2 ** 32;
  }

  const bands = [...landBands, ...southernLandBands];
  for (const [index, crossings] of bands.entries()) {
    const latitude =
      index < landBands.length ? index : landBands.length - index - 1;
    const lat = latitude * radians;
    const count = Math.round(360 * Math.cos(lat));
    const offset = random();
    let crossing = 0;

    for (let i = 0; i < count; i++) {
      const longitude = ((i + offset) * 360) / count - 180;
      while (crossing < crossings.length && longitude >= crossings[crossing]) {
        crossing++;
      }
      const land = crossing % 2 === 1;
      if (random() > (land ? 0.96 : 0.38)) continue;

      const phi = lat + (random() - 0.5) * 0.35 * radians;
      const lambda = (longitude + 18 + (random() - 0.5) * 0.35) * radians;
      dots.push({
        x: radius * Math.cos(phi) * Math.sin(lambda),
        y: radius * Math.sin(phi),
        z: radius * Math.cos(phi) * Math.cos(lambda),
        land,
      });
    }
  }
  return dots;
}

// The browser already has the static SVG until the first drag.
let dots: ReturnType<typeof globeDots> | undefined;

// Rotate in degrees, then project only the visible cap into the SVG.
export function globePaths(rotation = 0, tilt = initialTilt) {
  dots ??= globeDots();
  const paths = { sea: "", land: "" };
  // Each SVG path has its own cursor. Nearby dots need fewer digits as offsets.
  const cursor = { sea: { x: 0, y: 0 }, land: { x: 0, y: 0 } };
  const sin = Math.sin(rotation * radians);
  const cos = Math.cos(rotation * radians);
  const sinTilt = Math.sin(tilt * radians);
  const cosTilt = Math.cos(tilt * radians);
  for (const dot of dots) {
    const forward = dot.z * cos - dot.x * sin;
    if (forward * cosTilt + dot.y * sinTilt < 0) continue;
    const y = Math.round(radius - dot.y * cosTilt + forward * sinTilt);
    if (y > radius / 2 + 2) continue;
    const x = Math.round(dot.x * cos + dot.z * sin);
    const layer = dot.land ? "land" : "sea";
    const previous = cursor[layer];
    paths[layer] += `m${x - previous.x} ${y - previous.y}h0`;
    previous.x = x;
    previous.y = y;
  }
  return paths;
}
