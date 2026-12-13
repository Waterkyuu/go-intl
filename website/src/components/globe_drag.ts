import { globePaths, initialTilt } from "./globe_projection";

const globe = document.querySelector<SVGSVGElement>("[data-globe]")!;
const surface = globe.querySelector("circle")!;
const land = globe.querySelector("[data-land]")!;
const sea = globe.querySelector("[data-sea]")!;

let rotation = 0;
let tilt = initialTilt;
let frame = 0;

function draw() {
  frame = 0;
  const paths = globePaths(rotation, tilt);
  land.setAttribute("d", paths.land);
  sea.setAttribute("d", paths.sea);
}

surface.addEventListener("pointerdown", (event) => {
  if (!event.isPrimary || event.button !== 0) return;
  const { pointerId } = event;
  const degreesPerPixel = 150 / globe.getBoundingClientRect().width;
  let x = event.clientX;
  let y = event.clientY;

  function move(event: PointerEvent) {
    if (event.pointerId !== pointerId) return;
    rotation = (rotation + (event.clientX - x) * degreesPerPixel) % 360;
    // The visible cap spans 30° to 90° above the sphere's center.
    tilt = Math.max(
      -150,
      Math.min(30, tilt + (event.clientY - y) * degreesPerPixel),
    );
    x = event.clientX;
    y = event.clientY;
    if (!frame) frame = requestAnimationFrame(draw);
  }

  surface.setPointerCapture(pointerId);
  surface.addEventListener("pointermove", move);
  // Release, cancellation and losing capture all end the same drag.
  surface.addEventListener(
    "lostpointercapture",
    () => {
      surface.removeEventListener("pointermove", move);
    },
    { once: true },
  );
});
