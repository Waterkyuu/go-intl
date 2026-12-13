import type { ReactNode } from "react";
import { repository, sitePath } from "./navigation";

export function Header({ children }: { children: ReactNode }) {
  const tabs = [
    ["Overview", "", "overview"],
    ["Documentation", "guides/get-started/", "guides"],
    ["Benchmarks", "guides/performance/", "performance"],
  ];
  return (
    <header>
      <nav aria-label="Main" className="border-b border-hairline bg-pearl">
        <div className="flex min-h-11 flex-wrap items-center justify-between gap-x-5 px-5 text-sm sm:px-8">
          <a
            href={sitePath()}
            className="inline-flex items-center gap-1 text-lg font-semibold tracking-tight sm:gap-1.5 sm:text-[21px]"
          >
            <svg
              aria-hidden="true"
              className="size-5 sm:size-6"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.5"
            >
              <circle cx="12" cy="12" r="9.5" />
              <ellipse cx="12" cy="12" rx="4.4" ry="9.5" />
              <path d="M2.5 12h19M4.5 6.6q7.5 2.7 15 0M4.5 17.4q7.5-2.7 15 0" />
            </svg>
            go-intl
          </a>
          <div className="order-last flex w-full flex-wrap items-center justify-between gap-x-2 sm:order-none sm:ml-auto sm:w-auto sm:gap-x-5">
            {tabs.map(([title, href, group]) => (
              <a
                key={href}
                href={sitePath(href)}
                aria-current={group === "overview" ? "page" : undefined}
                className="py-2 hover:text-primary aria-[current=page]:text-primary"
              >
                {title}
              </a>
            ))}
          </div>
          <div className="flex items-center gap-5">{children}</div>
        </div>
      </nav>
    </header>
  );
}

export function Footer() {
  return (
    <footer className="border-t border-hairline bg-parchment py-8 text-sm">
      <div className="frame flex flex-wrap items-center justify-between gap-4">
        <a href={sitePath()} className="font-semibold">
          go-intl
        </a>
        <div className="flex flex-wrap gap-5">
          <a href={sitePath("guides/get-started/")}>Documentation</a>
          <a href={`${repository}/releases/latest`}>Release notes</a>
          <a href={repository}>GitHub ↗</a>
        </div>
      </div>
    </footer>
  );
}
