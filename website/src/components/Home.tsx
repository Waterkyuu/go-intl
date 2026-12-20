import type { ReactNode } from "react";
import BenchmarkResults from "./BenchmarkResults";
import Globe from "./Globe";
import { repository, sitePath, type GuideLink } from "./navigation";

export default function Home({
  guides,
  children,
}: {
  guides: GuideLink[];
  children: ReactNode;
}) {
  return (
    <>
      <section
        className="hero flex flex-col items-center gap-10 overflow-hidden text-center md:gap-12"
        aria-labelledby="hero-title"
      >
        <div className="frame flex flex-col items-center gap-5 md:gap-6">
          <a
            className="inline-flex items-center gap-2 text-sm font-semibold text-primary hover:underline"
            href={`${repository}/releases/latest`}
          >
            Latest release <span aria-hidden="true">↗</span>
          </a>
          <h1 id="hero-title" className="hero-title text-balance">
            Go internationalization.{" "}
            <span className="block text-primary">
              Simple. Fast. Lightweight.
            </span>
          </h1>
          <p className="max-w-[580px] text-lg leading-[1.4] text-balance text-secondary sm:text-[21px]">
            Share one translation catalog across your CLI, desktop app, and
            server.
          </p>
          <div className="flex flex-wrap items-center justify-center gap-x-6 gap-y-3 pt-2">
            <a href={sitePath("guides/get-started/")} className="button">
              Get started
            </a>
            <a
              href={sitePath("guides/performance/")}
              className="text-primary hover:underline"
            >
              View benchmarks <span aria-hidden="true">›</span>
            </a>
          </div>
        </div>
        <Globe />
      </section>
      {children}
      <section className="bg-tile text-white" aria-labelledby="bench-title">
        <div className="frame py-16 md:py-20">
          <h2
            id="bench-title"
            className="text-[32px] leading-[1.1] font-semibold tracking-tight md:text-[40px]"
          >
            <span className="text-[#85c4ff]">Faster</span> lookups.
          </h2>
          <p className="mt-4 max-w-2xl text-[17px] leading-relaxed text-muted">
            Repeated lookups of one static key took{" "}
            <strong className="text-white">13.87 ns</strong> with go-intl and
            112.10 ns with go-i18n, an{" "}
            <strong className="text-white">8.08× speedup</strong>. Both made
            zero allocations. Compare all 13 cases below.
          </p>
          <BenchmarkResults />
          <div className="mt-10 flex flex-wrap items-center justify-between gap-4">
            <p className="text-sm text-muted">
              Apple M3 Pro · Go 1.27.1 · darwin/arm64
            </p>
            <a
              href={sitePath("guides/performance/")}
              className="text-action-light hover:underline"
            >
              Benchmark methodology <span aria-hidden="true">›</span>
            </a>
          </div>
        </div>
      </section>
      <section aria-labelledby="guide-title" className="frame py-16 md:py-20">
        <h2
          id="guide-title"
          className="mb-8 text-[40px] font-semibold tracking-tight"
        >
          Documentation
        </h2>
        <div className="grid gap-x-14 md:grid-cols-2">
          {guides.map(({ href, title, summary }) => (
            <a
              key={href}
              href={href}
              className="group flex items-center justify-between gap-4 border-t border-hairline py-6"
            >
              <div>
                <h3 className="text-xl font-semibold group-hover:text-primary">
                  {title}
                </h3>
                <p className="mt-1 text-sm text-secondary">{summary}</p>
              </div>
              <span aria-hidden="true" className="text-xl text-primary">
                ›
              </span>
            </a>
          ))}
        </div>
      </section>
    </>
  );
}
