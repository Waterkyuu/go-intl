import { Fragment } from "react";
import "./benchmark-results.css";

type Measurement = [time: number, bytes: number, allocs: number];
type Result = [scenario: string, intl: Measurement, i18n: Measurement];

const groups: { title: string; decimals: number; cases: Result[] }[] = [
  {
    title: "Interpolation · median of 7 runs",
    decimals: 2,
    cases: [
      ["Bare argument {first}", [25.68, 8, 1], [290.5, 275, 7]],
      ["Hello, {first}!", [47.54, 24, 2], [308.2, 288, 7]],
      ["Item {id}. (42)", [84.75, 24, 3], [319.5, 280, 7]],
      ["{first} {last}", [68.03, 24, 2], [435.3, 320, 9]],
      ["{first}{last}", [67.11, 24, 2], [414.8, 320, 9]],
      ["4 distinct arguments", [90.93, 24, 2], [678.4, 384, 13]],
      ["8 distinct arguments", [146, 40, 2], [1213, 528, 21]],
      ["16 distinct arguments", [250.7, 136, 3], [2070, 816, 37]],
      ["32 distinct arguments", [444.8, 264, 3], [4116, 1520, 70]],
      ["One argument repeated 16 times", [261.6, 136, 3], [2195, 816, 37]],
    ],
  },
  {
    title: "Static lookup and plural · median of 7 runs",
    decimals: 2,
    cases: [
      ["Repeated static key", [13.87, 0, 0], [112.1, 0, 0]],
      ["Rotating static keys (1,024 keys)", [16.96, 0, 0], [130.1, 0, 0]],
      ["English plural (count 7)", [91.49, 16, 2], [399.3, 344, 8]],
    ],
  },
];

const maxSpeedup = Math.max(
  ...groups.flatMap(({ cases }) =>
    cases.map(([, [intl], [i18n]]) => i18n / intl),
  ),
);

export default function BenchmarkResults() {
  return (
    <div className="benchmark-results">
      {groups.map(({ title, decimals, cases }) => {
        const time = new Intl.NumberFormat("en-US", {
          minimumFractionDigits: decimals,
          maximumFractionDigits: decimals,
        });
        return (
          <div
            className="benchmark-scroll"
            key={title}
            tabIndex={0}
            role="region"
            aria-label={title}
          >
            <table>
              <caption>{title}</caption>
              <colgroup>
                <col className="case-column" />
              </colgroup>
              <colgroup span={3} />
              <colgroup span={3} />
              <colgroup />
              <colgroup />
              <thead>
                <tr>
                  <th scope="col" rowSpan={2}>
                    Case
                  </th>
                  <th scope="colgroup" colSpan={3}>
                    go-intl
                  </th>
                  <th scope="colgroup" colSpan={3}>
                    go-i18n
                  </th>
                  <th scope="col" rowSpan={2}>
                    Speedup
                  </th>
                  <th scope="col" rowSpan={2}>
                    Memory ratio
                    <span className="ratio-unit">B/op</span>
                  </th>
                </tr>
                <tr>
                  {["go-intl", "go-i18n"].map((library) => (
                    <Fragment key={library}>
                      <th scope="col">ns/op</th>
                      <th scope="col">B/op</th>
                      <th scope="col">allocs/op</th>
                    </Fragment>
                  ))}
                </tr>
              </thead>
              <tbody>
                {cases.map(([scenario, intl, i18n]) => (
                  <tr key={scenario}>
                    <th scope="row">{scenario}</th>
                    {[intl, i18n].map(([ns, bytes, allocs], index) => (
                      <Fragment key={index}>
                        <td>{time.format(ns)}</td>
                        <td>{bytes.toLocaleString("en-US")}</td>
                        <td>{allocs}</td>
                      </Fragment>
                    ))}
                    <td>
                      <strong>{(i18n[0] / intl[0]).toFixed(2)}×</strong>
                      <span aria-hidden="true" className="speedup-track">
                        <span
                          style={{
                            width: `${(i18n[0] / intl[0] / maxSpeedup) * 100}%`,
                          }}
                        />
                      </span>
                    </td>
                    <td>
                      {intl[1] === 0 && i18n[1] === 0 ? (
                        "—"
                      ) : (
                        <strong>{(i18n[1] / intl[1]).toFixed(2)}×</strong>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        );
      })}
      <p className="benchmark-note">
        Ratios = go-i18n ÷ go-intl. A dash (—) means both libraries allocate
        zero bytes.
      </p>
    </div>
  );
}
