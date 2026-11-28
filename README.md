# meeting-to-opportunity-rate

Go command line tool and library. Give it a CSV of meetings held and opportunities created per lead source and it prints the meeting-to-opportunity rate of each source, best first, with a 95% Wilson range so a source with 9 meetings is not read like one with 900. Rows of one source are added together.

Part of the [OneGTMLab](https://www.onegtmlab.dev) free GTM tools. Background on the idea: [sales qualified lead](https://www.onegtmlab.dev/glossary/sales-qualified-lead).

## Install

```
go install github.com/jaizendra-netizen/meeting-to-opportunity-rate/cmd/meeting-to-opportunity-rate@latest
```

## Use

CSV columns: source, meetings_held, opportunities. Opportunities cannot exceed meetings. A container image is on quay.io/onegtmlab/meeting-to-opportunity-rate.

```
$ go run ./cmd/meeting-to-opportunity-rate sample.csv
source              meetings   opps    rate   95% range
referral                  12      7   58.3%   32.0% to 80.7%
LinkedIn outreach         41     12   29.3%   17.6% to 44.5%
webinar                    9      2   22.2%   6.3% to 54.7%
outbound email            64     13   20.3%   12.3% to 31.7%
conference                 0      0    0.0%   0.0% to 0.0%
ALL                      126     34   27.0%   20.0% to 35.3%
```

## Test

```
go test ./...
```

Offline, no network calls, no dependencies beyond the language runtime. MIT licensed.
