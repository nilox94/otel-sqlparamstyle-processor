# Building and running a custom collector with sqlparamstyle

The `sqlparamstyle` processor is a custom component: it is not included in the standard OpenTelemetry Collector distribution. To use it you build your own collector binary that includes this processor, then run that binary with a config that enables the processor in a pipeline.

This guide walks you through that in order: **configure the processor** (runtime config), **configure the custom collector** (which components to bake into the binary), **build** the binary, and **run** it.

## 1. Configure the processor (runtime config)

You need a collector config file that defines pipelines and enables the `sqlparamstyle` processor. The processor normalizes parameterized SQL in span attributes (e.g. `db.statement`) so traces group by query shape instead of literal values.

**File:** `examples/collector-config.yaml`

Relevant parts:

- **Processors:** `sqlparamstyle` with:
  - `attribute_keys`: list of span attribute names to normalize (e.g. `db.statement`).
  - `normalize_in_clause`: if `true`, reduces `IN (?, ?, ?)` to a single placeholder for better grouping.
- **Pipeline:** a traces pipeline that uses `sqlparamstyle` (and e.g. `batch`) between receivers and exporters.

```yaml
processors:
  sqlparamstyle:
    attribute_keys:
      - db.statement
    normalize_in_clause: true

  batch:
    timeout: 10s

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [sqlparamstyle, batch]
      exporters: [debug]
```

You will pass this file to the collector when you run it (step 4). No changes are required for the rest of this guide; you can edit it later to add receivers/exporters or tune the processor.

## 2. Configure the custom collector (builder manifest)

Because the processor is not in the default distribution, you define a *custom* distribution by listing the components to include. The [OpenTelemetry Collector Builder](https://github.com/open-telemetry/opentelemetry-collector/tree/main/cmd/builder) reads a manifest and generates a Go project that compiles to a single binary containing only those components.

**File:** `examples/builder-config.yaml`

- **`dist`:** name of the binary (`custom-otelcol`), output directory (`./dist`), and optional module/version/otelcol version.
- **`receivers` / `processors` / `exporters`:** list of components. Core components are pulled by `gomod` (e.g. `batchprocessor`, `otlpreceiver`). This repo’s processor is included by pointing at the local module:

```yaml
processors:
  - gomod: go.opentelemetry.io/collector/processor/batchprocessor v0.147.0
  - gomod: go.opentelemetry.io/collector/processor/memorylimiterprocessor v0.147.0
  # sqlparamstyle: PEP 249 paramstyle normalization for trace attribute_keys (e.g. db.statement)
  - gomod: github.com/nilox94/otel-sqlparamstyle-processor v0.0.0
    path: .
```

The `path: .` entry means “use the source at the repository root” for that module. The builder generates a **`replace` in `dist/go.mod`** (pointing at your repo directory) so the custom collector compiles against your checked-out code. You do **not** need a `replace` in this repo's root `go.mod` for that to work, and the root `go.mod` stays publishable. Once the processor is published, depend on it by version in the builder config (e.g. `gomod: github.com/nilox94/otel-sqlparamstyle-processor v1.0.0`) and omit `path: .`; no replace is used.

## 3. Build the custom collector binary

Install the Collector Builder (if you haven’t already). It is published as the `builder` binary when installed via Go:

```bash
go install go.opentelemetry.io/collector/cmd/builder@v0.147.0
```

From the **repository root**, run the builder with the manifest from step 2:

```bash
builder --config=examples/builder-config.yaml
```

When it finishes, the custom collector binary is at:

```text
./dist/custom-otelcol
```

## 4. Run the custom collector

Start the collector with the runtime config from step 1:

```bash
./dist/custom-otelcol --config=examples/collector-config.yaml
```

Send traces whose spans have parameterized SQL in the configured attributes (e.g. `db.statement`). The `sqlparamstyle` processor will normalize placeholder styles and, if `normalize_in_clause` is enabled, collapse `IN` lists so that traces group by query shape.
