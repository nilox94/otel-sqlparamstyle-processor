// Package sqlparamstyleprocessor provides an OpenTelemetry Collector processor
// that normalizes parameterized SQL in span attributes (e.g. db.statement) so
// traces group by query shape instead of literal values. It supports all
// PEP 249 paramstyles (qmark, numeric, named, format, pyformat) and optionally
// normalizes IN clauses to a single placeholder for better grouping.
//
// Naming: the component type in pipeline config is "sqlparamstyle"; the Go
// package is sqlparamstyleprocessor; the module path is
// github.com/nilox94/otel-sqlparamstyle-processor.
//
// Use NewFactory to register the processor with a collector distribution.
// See the examples directory for collector and builder configuration.
package sqlparamstyleprocessor
