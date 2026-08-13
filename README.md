# datagen

Generates synthetic HR/People-Analytics data as CSV, matching a specific column schema.

## What It Does

`datagen` reads a column schema (`input.json`) and produces `output.csv` full of
synthetic-but-plausible values — names, job titles, org hierarchy, pay, dates — for
a fixed HR-roster layout. It's not a generic "give me N rows of Faker data" tool:
`generateVal` maps each column by its exact `ExcelColumnName` to a purpose-fit
[gofakeit](https://github.com/brianvoe/gofakeit) call or a hardcoded slice, so a
`Job Title` column gets `faker.JobTitle()`, a `Currency Code` column gets
`faker.CurrencyShort()`, and an `Employee ID` column gets an 8-digit numeric code —
rather than every String column defaulting to a person's name.

## How to Run

```sh
go build -o datagen.exe .
./datagen.exe [numRecords]
```

- `numRecords` is optional. Omit it, or pass something that doesn't parse as an
  integer, and it falls back to 2,000,000.
- Reads `input.json` from the current working directory.
- Writes `output.csv` to the current working directory (overwriting any existing file).

```sh
./datagen.exe 200000    # 200k rows, useful for a quick sanity check
./datagen.exe           # full 2M-row run
```

## Schema

`input.json` is an array of column descriptors:

```go
type ColumnInfo struct {
    DataType        string // "String", "Date", "Numeric", or "" (stub, dropped)
    Order           string
    ExcelColumnName string // becomes the CSV header
    Format          string
    IsDate          string // "1" overrides DataType-based generation
    IsDouble        string // "1" overrides DataType-based generation
    IsInteger       string // "1" overrides DataType-based generation
}
```

`generateVal` checks `IsDate`/`IsInteger`/`IsDouble` *before* looking at `DataType` —
those flags win regardless of what `DataType` says. Only after that does it fall
into a `DataType` switch, where the `String` case has its own inner switch keyed on
`ExcelColumnName`. Anything not explicitly named there falls back to `faker.Name()`.

Two categories of column are dropped entirely, via `skipColumn`, applied identically
to both the header row and every data row so the two can't drift out of alignment:
- the one stub entry with empty `DataType`
- all 60 `Custom Field N` columns

Dropping shrinks the output from 108 columns to 47.

## Architecture

```
main()
 ├─ reads input.json, unmarshals into []ColumnInfo
 ├─ starts a goroutine that feeds job indices 0..numRecords into `jobs`, then closes it
 ├─ starts NumCPU() doWork goroutines, each with its own *gofakeit.Faker
 │   └─ each pulls indices from `jobs`, calls generateRow, accumulates rows into
 │       a batch of up to 10,000, sends full batches (and one final partial
 │       batch) into `res`
 ├─ starts a goroutine that waits on a sync.WaitGroup, then closes `res`
 └─ ranges over `res`, writing each row of each batch through one csv.Writer
```

The only cross-goroutine state is two channels (`jobs`, `res`) and a `WaitGroup`.
Nothing else is shared.

## Race-Freedom

There's no explicit locking anywhere in this codebase, and there doesn't need to be —
the design has no shared *mutable* state for goroutines to race on:

- **Each worker owns its Faker.** `gofakeit.New(uint64(id))` in `doWork` creates an
  independent PRNG per worker, never touched by any other goroutine. This is the
  thing that would actually race if skipped — using one shared/global Faker across
  goroutines is the classic way to corrupt gofakeit's RNG state under concurrency.
- **The lookup slices are read-only after init.** `jobFamilies`, `payGrades`,
  `orgLevel5`, etc. are populated once at package initialization and only ever read
  by `randomFrom` afterward. Concurrent reads of immutable data need no
  synchronization under the Go memory model.
- **Channels are the only handoff points**, and channel send/receive is
  synchronized by the runtime itself — a send happens-before the corresponding
  receive completes.
- **`WaitGroup.Add` happens before the goroutine starts**, and `Done` is deferred
  inside it, so `wg.Wait()` in the closer goroutine cannot return before every
  worker has actually finished — `close(res)` can't race a still-pending send.

This is a "proven by construction" argument, not a "verified by testing" one — worth
running `go build -race` / `go run -race .` at some point as a sanity check, since
the reasoning above hasn't been machine-checked in this project yet.

## Lock Contention & Performance

Zero `sync.Mutex` in this codebase. But "no locks" isn't the same as "no
contention" — the real bottleneck is structural: every row from every worker has to
funnel through one `encoding/csv.Writer` in `main()`, one `Write` call at a time,
no matter how many CPUs are generating in parallel. Three states of this pipeline,
benchmarked at 2M rows:

| Version | Time | Change |
|---|---|---|
| Unbuffered `chan []string` | 15.10s | — |
| Buffered `chan []string`, cap 10000 | 10.24s | −32% |
| Batched `chan [][]string`, 10000 rows/send | 8.36s | −18% further (−45% total) |

**Unbuffered → buffered:** with no buffer, every `results <- generateRow(...)`
blocked the sending worker until `main()`'s single receive loop was ready for
*that exact row*. So even though `NumCPU()` workers were computing in parallel,
they were synchronizing against a serial writer on every row — most of the
parallelism was being thrown away at the handoff point. A cap-10000 buffer lets
workers get ahead of the writer instead of lockstepping with it.

**Buffered → batched:** buffering reduced *wait time* per send but not the *number*
of sends — still ~2,000,000 channel operations for 2M rows. Having each worker
accumulate a local batch and send once per 10,000 rows (flushing whatever's left
when its job stream closes) drops that to ~200 operations, amortizing the fixed
per-operation cost (goroutine scheduling, channel internals) across many rows
instead of paying it per row.

**What neither fix touches:** the CSV writer itself is still single-threaded and
still processes every row in order. Both optimizations are about *how often*
independently-running goroutines have to synchronize, not about parallelizing the
part of the pipeline that's actually serial. That's the ceiling on this design —
going meaningfully faster than 8.36s would mean parallelizing the write itself
(sharded output files, a lock-free/partitioned writer) or changing the output
format, not tuning the channel further.

## Value Ranging

Early on, every `IsDate` column used unranged `faker.Date()` (year 1–2100), every
`IsInteger` column used `faker.Number(0, 100)`, and every `IsDouble` column used
`faker.Float64Range(0, 100000)` — type-correct, not domain-plausible. That
produced 8-year-old birth dates, hire dates decades before the company plausibly
existed, and an hourly pay rate of $86,510.82. Each column now gets its own bounds:

- **Dates** (`Date of Birth`, `Hire Date`, `Termination Date`, `Seniority Date`,
  `Current Job Title/Level Start Date`) use `faker.DateRange(start, end)` with a
  window sized to what that date means — DOB within the last 70–18 years (adult
  ages), hire/seniority/termination within the last 30 years, current job
  title/level start within the last 15 years.
- **Age** ranges 18–65 instead of 0–100.
- **Numerics** each get bounds appropriate to their meaning: hourly pay $15–150,
  bonus $0–50,000, equity awards $0–200,000, unvested equity $0–500,000,
  compa-ratio 0.70–1.30 (it's a ratio, not a currency amount — the original shared
  range put it in the tens of thousands), company tenure 0–30 years,
  position/level tenure 0–15 years.

None of these ranges are constrained by *other* columns on the same row — a
Termination Date can still land before its row's Hire Date, and Age isn't derived
from Date of Birth. That's intentional scoping: ranging a column only needs that
column's own meaning, while making siblings agree needs the row, which is a
different (harder) piece of work than this pass covers.

Verified against a 200k-row scan: every date column's min/max fell inside its
intended window, every numeric column's min/max fell inside its intended bounds,
and Employee ID (see below) was 100% unique with zero full-row duplicates.

## Trade-offs

### Schema-specific mapping
`generateVal`'s `ExcelColumnName` switch is keyed to this exact HR-roster schema.
Point it at a different `input.json` and every String column not explicitly named
falls back to `faker.Name()` — the tool still produces the right *shape* (column
count, types) for any schema, but only produces semantically meaningful *values*
for the columns this switch knows about. A generic column-name-sniffing or
config-driven mapper would generalize better, but that's out of scope for what's
currently a single-schema tool. Extending to a new schema means adding cases to
the switch, not touching the pipeline.

### Dropped custom fields
The 60 `Custom Field N` columns carried no semantic meaning, so they're dropped
entirely via `skipColumn` rather than kept and filled with a placeholder. This
trades output shape for output size: a consumer expecting the original 108-column
layout will break against a 47-column file. Given this is synthetic test-data
generation rather than a fixed production import target, dropping was judged the
better default — but it's worth flagging if a downstream consumer needs the
original column count.

### The buffering/batching result
The 45% wall-clock improvement (15.10s → 8.36s) is real, but it would be easy to
overstate it as "we parallelized CSV writing." What actually happened is "workers
wait on each other less often; the write itself is still exactly as serial as
before." If the real target is 10x this scale, the writer becomes the next thing
to profile — buffering and batching are wrung dry.

### Seeding choice
Each worker seeds its own Faker from its worker ID (`gofakeit.New(uint64(id))`),
which makes *each worker's own stream* deterministic and reproducible in
isolation. It does **not** make `output.csv` reproducible run-to-run: which worker
processes which row index is decided by however the runtime scheduler happens to
service the `jobs` channel, and that's not seeded. Two runs with the same
`numRecords` will not produce byte-identical files, even though each worker's own
random sequence, if you could isolate it, would replay identically. If exact
reproducibility is ever needed (e.g. a regression-testing fixture), the fix is to
seed per-row from the row index itself, decoupling the random stream from
scheduling.

### The Employee ID collision decision — resolved, not just documented
`Employee ID` and `Current Supervisor ID` both started as `faker.Numerify("########")`
— 8 random digits, independently drawn per row, from a flat 10^8-value space. At
200k rows that produced ~215 duplicate Employee IDs, matching the birthday-paradox
estimate (n²/2N ≈ 200); at the full 2M-row scale, the same math puts duplicates in
the low tens of thousands.

This was initially logged as an accepted trade-off, on the reasoning that
guaranteed uniqueness needs either a wider ID space (which only reduces collision
probability, never eliminates it) or shared mutable state across workers (a
monotonic counter with locking — reintroducing exactly the contention the
channel work eliminated). But there was a third option that needed neither: **the
row index itself.** Each row already gets a globally unique `int` handed out
exactly once by the `jobs` channel (workers pull from a shared source, never
duplicate work). `Employee ID` now formats that index directly
(`fmt.Sprintf("%08d", rowID+1)`), which required threading the row index down
through `doWork` → `generateRow` → `generateVal` (previously `doWork` discarded
it with `for range jobs`). Verified at 200k rows: 200,000 distinct Employee IDs,
zero collisions — the row-index approach is a bijection, so this holds at any
scale, not just the tested one, and needs no locking to prove it.

`Current Supervisor ID` deliberately stays on `faker.Numerify("########")` —
its duplicates are correct output, not a bug: many employees share one supervisor.
