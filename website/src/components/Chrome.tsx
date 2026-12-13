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
        <div className="flex min-h-11 flex-wrap items-center justify-between gap-x-2 gap-y-1 px-4 py-1 sm:px-8">
          <a
            href={sitePath()}
            className="text-lg font-semibold tracking-tight sm:text-[21px]"
          >
            go-intl
          </a>
          <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs sm:gap-x-5 sm:text-sm">
            {children}
            {tabs.map(([title, href, group]) => (
              <a
                key={href}
                href={sitePath(href)}
                aria-current={group === "overview" ? "page" : undefined}
                className={
                  group === "overview" ? "text-primary" : "hover:text-primary"
                }
              >
                {title}
              </a>
            ))}
          </div>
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
