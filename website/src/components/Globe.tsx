import { globePaths, radius } from "./globe_projection";

const paths = globePaths();

export default function Globe() {
  return (
    <svg
      aria-hidden="true"
      focusable="false"
      viewBox="-475 -2 950 272"
      className="block h-auto w-[clamp(460px,94vw,1120px)] max-w-none shrink-0 select-none"
      fill="none"
      strokeLinecap="round"
      data-globe
    >
      <path
        data-sea
        d={paths.sea}
        className="stroke-primary/30"
        strokeWidth="2.6"
      />
      <path
        data-land
        d={paths.land}
        className="stroke-primary"
        strokeWidth="4.4"
      />
      <circle
        cy={radius}
        r={radius}
        fill="transparent"
        className="cursor-grab touch-pan-y touch-pinch-zoom active:cursor-grabbing"
      />
    </svg>
  );
}
