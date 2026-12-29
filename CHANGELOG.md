# Changelog

releases: [docs](https://docs.roadrunner.dev/docs/releases)

## 3.6.0 (2026-12-29)

### 🎯 Core

- 📦 **Bundled plugins and Go dependencies**: Update 41 `roadrunner-server/*` modules (`amqp` `v6.1.1`, `amqp1` `v6.1.1`, `api-go` `v6.1.1`, `app-logger` `v6.0.2`, `beanstalk` `v6.0.3`, `boltdb` `v6.0.3`, `centrifuge` `v6.1.2`, `endure` `v2.7.3`, `events` `v1.1.1`, `fileserver` `v6.2.2`, `google-pub-sub` `v6.0.4`, `grpc` `v6.1.2`, `headers` `v6.0.1`, `http` `v6.2.4`, `informer` `v6.0.2`, `jobs` `v6.2.1`, `jwt` `v6.0.2`, `kafka` `v6.3.0`, `kv` `v6.0.2`, `lock` `v6.0.2`, `logger` `v6.0.2`, `memcached` `v6.0.2`, `memory` `v6.0.4`, `metrics` `v6.2.1`, `nats` `v6.0.5`, `nsq` `v6.0.3`, `otel` `v6.0.3`, `pool` `v2.1.1`, `prometheus` `v6.0.1`, `protoreg` `v6.0.2`, `proxy_ip_parser` `v6.0.2`, `rate-limiter` `v6.0.1`, `redis` `v6.1.2`, `resetter` `v6.0.1`, `rpc` `v6.1.1`, `send` `v6.0.1`, `server` `v6.2.2`, `service` `v6.0.2`, `sqs` `v6.0.5`, `static` `v6.0.1`, and `status` `v6.1.1`) and `temporalio/roadrunner-temporal/v6` (`v6.4.0`). Remove `aws-lambda-go` from indirect dependencies and update `aws-sdk-go-v2` `v1.51.3`, `aws-sdk-go-v2/config` `v1.34.4`, `aws-sdk-go-v2/service/s3` `v1.119.4`, `aws-sdk-go-v2/service/sqs` `v1.55.4`, `aws/smithy-go` `v1.33.1`, `bmatcuk/doublestar/v4` `v4.10.9`, `cenkalti/backoff/v7` `v7.1.5`, `gofiber/utils/v2` `v2.7.0`, `mattn/go-runewidth` `v0.0.34`, `petermattis/goid` `v0.0.0-20261228125931-fce0e5ba4d8e`, `prometheus/common` `v0.75.0`, and `valyala/fasthttp` `v1.85.0`. See [PR #2516](https://github.com/roadrunner-server/roadrunner/pull/2516) and [commit `713def69`](https://github.com/roadrunner-server/roadrunner/commit/713def69964557db31c3a23af94c44d291dffbfd).
- 🔧 **Config schema, example config, and CI**: Sync `schemas/config/3.0.schema.json`, `.rr.yaml`, and `schemas/test.js` with Kafka `consumer_options.retry_on_fail` and Temporal `v6.4.0` options, and bump `codecov/codecov-action` from `7.1.1` to `7.2.0`. See [PR #2516](https://github.com/roadrunner-server/roadrunner/pull/2516) and [PR #2510](https://github.com/roadrunner-server/roadrunner/pull/2510).

### 📦 `http` plugin

- 🐛 **Multipart and form key spaces**: `http` (`v6.2.4`) preserves internal spaces in multipart and form array keys and rewrites the form parser. See [BUG #2509](https://github.com/roadrunner-server/roadrunner/issues/2509), [PR #2516](https://github.com/roadrunner-server/roadrunner/pull/2516), and [http PR #345](https://github.com/roadrunner-server/http/pull/345).

### 📦 `kafka` driver

- ✨ **Bounded retries and partition-revocation lease guards**: `kafka` (`v6.3.0`) adds `consumer_options.retry_on_fail` (`max_retries`, `delay`) for bounded in-memory retries of protocol-level `Nack` failures, cancels pending retries and rejects late callbacks on partition revocation, and exports `rr_kafka_consumer_nack_requeues_total` and `rr_kafka_consumer_nack_dropped_total` Prometheus counters. It also fixes lease-binding, commit, settlement, and `FanOut` race conditions. See [FR #2504](https://github.com/roadrunner-server/roadrunner/issues/2504), [PR #2516](https://github.com/roadrunner-server/roadrunner/pull/2516), and [kafka PR #678](https://github.com/roadrunner-server/kafka/pull/678).

### 📦 `temporal` plugin

- ⚠️ **Replay compatibility for local activity backoffs**: `roadrunner-temporal` (`v6.3.1` included in `v6.4.0`) schedules a server backoff timer when a local activity fails with a retry backoff longer than the workflow task timeout. Running workflows that already caught such a failure get a nondeterminism error (`[TMPRL1100]`) during replay after upgrading. See [temporal PR #923](https://github.com/temporalio/roadrunner-temporal/pull/923).
- ⚠️ **Replay compatibility for update dispatch and cancel flushes**: `roadrunner-temporal` (`v6.4.0`) removes Go map iteration over `wp.updatesQueue` so updates dispatch in arrival order, and defers `handleCancelCommand` queue flushes to `pendingFlush`. Running workflows created on `<= v6.3.1` that handled two or more distinct update names in one workflow task can fail replay with `[TMPRL1100]` after upgrading. See [temporal PR #929](https://github.com/temporalio/roadrunner-temporal/pull/929).
- ⚠️ **Stricter startup configuration validation**: `roadrunner-temporal` (`v6.4.0`) rejects invalid TLS PEM files, unmatched `tls.key` and `tls.cert` pairs, negative `cache_size`, `flush_interval`, or `flush_bytes` values, and unknown metrics drivers or Prometheus types on startup. It also aligns the `statsd.flush_interval` schema default to `300ms` and adds `disable_activity_workers` and `tls.use_h2c`. See [temporal PR #929](https://github.com/temporalio/roadrunner-temporal/pull/929).
- 🐛 **Local activities, heartbeats, hardening, and late lookups**: Start local activities at attempt `1` (`temporal#921`), retry long-backoff local activities (`temporal#923`), report `error` in `RecordHeartbeatResponse` (`temporal#922`), harden runtime, protocol, lifecycle, and pool handling (`temporal#929`), and retain child workflow execution IDs and Nexus start envelopes for late PHP lookups (`temporal#930`). See [PR #2516](https://github.com/roadrunner-server/roadrunner/pull/2516), [temporal PR #921](https://github.com/temporalio/roadrunner-temporal/pull/921), [temporal PR #922](https://github.com/temporalio/roadrunner-temporal/pull/922), [temporal PR #923](https://github.com/temporalio/roadrunner-temporal/pull/923), [temporal PR #929](https://github.com/temporalio/roadrunner-temporal/pull/929), and [temporal PR #930](https://github.com/temporalio/roadrunner-temporal/pull/930).

## 3.5.1 (2026-12-23)

### 🎯 Core

- 📦 **Bundled plugins and Go dependencies**: Update `http` (`v6.2.3`), `fileserver` (`v6.2.1`), `kafka` (`v6.2.1`), `sqs` (`v6.0.4`), `google-pub-sub` (`v6.0.3`), `otel` (`v6.0.2`), `config` (`v6.0.2`), `server` (`v6.2.1`), and `nats` (`v6.0.4`). Transitive updates include `quic-go` `v0.67.0`, `valyala/fasthttp` `v1.84.0`, `twmb/franz-go` `v1.22.5`, `pierrec/lz4/v4` `v4.2.0`, `aws-sdk-go-v2` `v1.51.2`, `aws-sdk-go-v2/service/sqs` `v1.55.3`, `cloud.google.com/go/pubsub/v2` `v2.10.0`, `grpc-ecosystem/grpc-gateway/v2` `v2.35.0`, `mholt/acmez/v3` `v3.2.0`, `go-viper/mapstructure/v2` `v2.6.0`, `spf13/cast` `v1.11.0`, `cenkalti/backoff/v7` `v7.1.0`, `golang.org/x/crypto` `v0.62.0`, and `go-jose/v4` `v4.1.9`. See [PR #2507](https://github.com/roadrunner-server/roadrunner/pull/2507).
- 📦 **WinGet release automation**: Submit the `SpiralScout.RoadRunner` WinGet manifest automatically when a stable release publishes. See [PR #2459](https://github.com/roadrunner-server/roadrunner/pull/2459).

### 📦 `memory` driver

- 🐛 **KV memory 1-second TTL expiration**: `memory` (`v6.0.3`) replaces per-key ticker goroutines with `time.Time` deadlines and `time.AfterFunc` timers to keep sub-second `time.Duration` precision in `Set` and `MExpire`. Items with a 1-second RFC 3339 TTL now expire on time. When the remaining TTL is zero or negative, the driver deletes any existing key and skips storage. `MExpire` preserves stored values. See [KV memory docs](https://github.com/roadrunner-server/docs/blob/master/kv/memory.md#expiration), [BUG #2502](https://github.com/roadrunner-server/roadrunner/issues/2502), [PR #2507](https://github.com/roadrunner-server/roadrunner/pull/2507), [memory PR #282](https://github.com/roadrunner-server/memory/pull/282), and [docs PR #107](https://github.com/roadrunner-server/docs/pull/107).

## 3.5.0 (2026-12-15)

### 🎯 Core

- 📦 **Velox v3.5.0** includes `compression` and `amqp1` in the full sample. See [custom build settings](https://github.com/roadrunner-server/docs/blob/cac2782bb386f02308c7befec193b8a4a35ce357/customization/build.md#plugins-in-v350), the [v3.4 to v3.5 upgrade steps](https://github.com/roadrunner-server/docs/blob/cac2782bb386f02308c7befec193b8a4a35ce357/intro/compatibility.md#upgrade-from-v34-to-v35) and [Velox PR #390](https://github.com/roadrunner-server/velox/pull/390).
- 📦 **Go dependencies** include `klauspost/compress` `v1.21.0` and `andybalholm/brotli` `v1.3.0`. The [JWT middleware](https://github.com/roadrunner-server/docs/blob/cac2782bb386f02308c7befec193b8a4a35ce357/http/jwt.md) stays at `v6.0.1` and uses `MicahParks/jwkset` `v0.13.0`. See [PR #2497](https://github.com/roadrunner-server/roadrunner/pull/2497) and [commit `dab8c495`](https://github.com/roadrunner-server/roadrunner/commit/dab8c495b93acce6fd99e84ee89452a97234e29f).

### 📦 `http` plugin

- ⚠️ **Replace `gzip`, `zstd` or both** in `http.middleware` with a single `compression` entry. The default RoadRunner build logs a warning and skips each old name. See [Migration from gzip and zstd](https://github.com/roadrunner-server/docs/blob/aab16a8caedfde01cbc048b28103910c64a7dd95/http/compression.md#migration-from-gzip-and-zstd) and [PR #2497](https://github.com/roadrunner-server/roadrunner/pull/2497).
- ✨ **HTTP response compression** now supports Brotli. For each eligible response, [`compression`](https://github.com/roadrunner-server/compression/releases/tag/v6.0.0) selects the enabled encoding with the highest positive quality value in `Accept-Encoding`. If values match, RoadRunner prefers Zstandard (`zstd`), then Brotli (`br`), then gzip (`gzip`). Set `http.compression.encodings` to limit the encodings or change their order. See [Response compression](https://github.com/roadrunner-server/docs/blob/aab16a8caedfde01cbc048b28103910c64a7dd95/http/compression.md), [FR #1322](https://github.com/roadrunner-server/roadrunner/issues/1322) and [compression PR #1](https://github.com/roadrunner-server/compression/pull/1).

### 📦 `amqp1` driver

- ✨ Use the **AMQP 1.0 Jobs driver** ([`amqp1` v6.1.0](https://github.com/roadrunner-server/amqp1/releases/tag/v6.1.0)) with ActiveMQ Artemis or RabbitMQ 4.x. Define a named connection under `amqp1`. Set `driver: amqp1` in the pipeline and select the connection with `config.connection`. For AMQP 0.9.1, keep `driver: amqp`. See [AMQP 1.0](https://github.com/roadrunner-server/docs/blob/34fd1dd7eff49567e75e10ca848d26b9f75292c7/queues/amqp1.md), [FR #1990](https://github.com/roadrunner-server/roadrunner/issues/1990), [PR #2500](https://github.com/roadrunner-server/roadrunner/pull/2500) and [amqp1 PR #1](https://github.com/roadrunner-server/amqp1/pull/1).
- `spiral/roadrunner-jobs` v4.8.0 reports `Driver::Unknown` for AMQP 1.0 tasks. You can still receive and acknowledge these tasks. Use `getPipeline()` to identify the pipeline. See the [PHP driver list](https://github.com/roadrunner-php/jobs/blob/v4.8.0/src/Queue/Driver.php) and the [task factory](https://github.com/roadrunner-php/jobs/blob/v4.8.0/src/Task/Factory/ReceivedTaskFactory.php).

### 📚 Documentation and examples

- 📖 The [worker pool guide](https://github.com/roadrunner-server/docs/blob/master/php/pool.md#timeouts-and-admission) explains how the **worker allocation timeout** (`pool.allocate_timeout`) controls worker startup, the wait for a free worker and the trigger for automatic scaling. See [Issue #2111](https://github.com/roadrunner-server/roadrunner/issues/2111) and [docs PR #99](https://github.com/roadrunner-server/docs/pull/99).
- ✨ The [standalone AWS Lambda example](https://github.com/roadrunner-server/aws-lambda#forms-and-file-uploads) passes **form fields** from URL-encoded and multipart requests to PHP workers. It also passes **uploaded files** from multipart requests. It removes temporary files after each invocation. See [FR #2267](https://github.com/roadrunner-server/roadrunner/issues/2267) and [aws-lambda PR #6](https://github.com/roadrunner-server/aws-lambda/pull/6).

## 3.4.0 (2026-12-11)

### 🎯 Core

- ✨ **Multi-address binding**: Accept a single listen address string or a list of addresses across `rpc.listen`, `http.address`, `http.ssl.address`, `http.fcgi.address`, `http.http3.address`, `grpc.listen`, `fileserver.address`, `centrifuge.proxy_address`, `metrics.address`, and `status.address` (`tcplisten` `v1.7.0`, `http` `v6.2.0`, `grpc` `v6.1.0`, `rpc` `v6.1.0`, `server` `v6.1.0`, `fileserver` `v6.2.0`, `centrifuge` `v6.1.0`, `metrics` `v6.2.0`, and `status` `v6.1.0`). RoadRunner CLI RPC commands dial configured addresses in order. See [FR #2448](https://github.com/roadrunner-server/roadrunner/issues/2448), [PR #2487](https://github.com/roadrunner-server/roadrunner/pull/2487), and [tcplisten PR #82](https://github.com/roadrunner-server/tcplisten/pull/82).
- ✨ **Dedicated worker log channel**: Configure `logs.channels.worker` in `server` (`v6.2.0`) and `pool` (`v2.1.0`) to separate PHP worker stderr output from internal server and pool logs. RoadRunner falls back to the `server` channel when `logs.channels.worker` is omitted. See [FR #2423](https://github.com/roadrunner-server/roadrunner/issues/2423) and [PR #2492](https://github.com/roadrunner-server/roadrunner/pull/2492).
- 🐛 **Configuration schema, dependencies, and toolchain**: Update Go in `go.mod`, `go.work`, and `tests/go.mod` to `1.27.5` and update bundled and transitive Go dependencies. Add commented `amqp.queue.consumer_args` and Kafka consumer-group and `max_poll_interval` examples to `.rr.yaml`, update Redis schema references in `schemas/config/3.0.schema.json`, and add `consumer_args` schema tests. See [PR #2495](https://github.com/roadrunner-server/roadrunner/pull/2495) and [commit `29d6734e`](https://github.com/roadrunner-server/roadrunner/commit/29d6734e5a9467493b1bb8a3bf725ca07ef9e8a7).

### 📦 `http` plugin

- ✨ **Bundled JWT authentication middleware**: Bundle `jwt` (`v6.0.1`) as the `http.jwt` middleware. Validate bearer tokens with symmetric secrets, static public keys, or remote JWKS endpoints, scope routes with `include_paths` and `skip_paths`, and forward claims to PHP via PSR-7 attributes and headers. See [FR #912](https://github.com/roadrunner-server/roadrunner/issues/912), [PR #2493](https://github.com/roadrunner-server/roadrunner/pull/2493), and [jwt v6.0.1](https://github.com/roadrunner-server/jwt/releases/tag/v6.0.1).
- 🐛 **Form and upload UTF-8 and JSON handling**: `http` (`v6.2.2`) preserves Go `json.DefaultOptionsV1()` serialization for parsed form bodies and uploaded file trees so invalid UTF-8 and empty values match v1 expectations, and aligns OpenTelemetry semantic conventions to `semconv/v1.45.0` alongside `otel` (`v6.0.1`). See [BUG #2488](https://github.com/roadrunner-server/roadrunner/issues/2488), [PR #2493](https://github.com/roadrunner-server/roadrunner/pull/2493), [http PR #327](https://github.com/roadrunner-server/http/pull/327), [http PR #337](https://github.com/roadrunner-server/http/pull/337), and [otel PR #127](https://github.com/roadrunner-server/otel/pull/127).

### 📦 `status` plugin

- 🐛 **Idle-worker readiness**: Restore `/ready` and `/readyz` to require at least one idle worker (`fsm.StateReady`) while keeping `IsActive()` in `Status()` and nil-pool guards across `http` (`v6.2.1`), `grpc` (`v6.1.1`), `jobs` (`v6.2.0`), `centrifuge` (`v6.1.1`), and `temporal` (`v6.3.0`). See [PR #2490](https://github.com/roadrunner-server/roadrunner/pull/2490), [http PR #329](https://github.com/roadrunner-server/http/pull/329), [grpc PR #164](https://github.com/roadrunner-server/grpc/pull/164), [jobs PR #174](https://github.com/roadrunner-server/jobs/pull/174), [centrifuge PR #260](https://github.com/roadrunner-server/centrifuge/pull/260), and [temporal PR #904](https://github.com/temporalio/roadrunner-temporal/pull/904).

### 📦 `jobs` plugin

- ✨ **Optional driver health checks**: `jobs` (`v6.2.0`) queries active drivers that implement `Status() (*status.Status, error)` during `/health` and `/ready` probes and returns `503` with joined driver errors when a driver reports unhealthy. See [jobs PR #172](https://github.com/roadrunner-server/jobs/pull/172) and [PR #2495](https://github.com/roadrunner-server/roadrunner/pull/2495).
- 🐛 **Case-insensitive OpenTelemetry trace headers**: Propagate job trace headers case-insensitively with lowercase W3C and Jaeger keys on inject, and use `noop.NewTracerProvider()` as the fallback across `jobs` (`v6.2.0`), `amqp` (`v6.1.0`), `beanstalk` (`v6.0.2`), `boltdb` (`v6.0.2`), `google-pub-sub` (`v6.0.2`), `kafka` (`v6.2.0`), `memory` (`v6.0.2`), `nats` (`v6.0.3`), `nsq` (`v6.0.2`), and `sqs` (`v6.0.3`). See [BUG #2491](https://github.com/roadrunner-server/roadrunner/issues/2491), [jobs PR #175](https://github.com/roadrunner-server/jobs/pull/175), [nats PR #320](https://github.com/roadrunner-server/nats/pull/320), and [PR #2495](https://github.com/roadrunner-server/roadrunner/pull/2495).

### 📦 `kafka` driver

- ✨ **Consumer-group options, poll metrics, and health check**: `kafka` (`v6.2.0`) adds `group_options.session_timeout`, `rebalance_timeout`, `heartbeat_interval`, `balancers`, and `consumer_options.max_poll_interval`, exports consumer poll and partition Prometheus metrics, commits marked offsets on partition revoke, and adds an opt-in consumer poll health check. See [FR #2476](https://github.com/roadrunner-server/roadrunner/issues/2476), [FR #2441](https://github.com/roadrunner-server/roadrunner/issues/2441), [FR #2442](https://github.com/roadrunner-server/roadrunner/issues/2442), [FR #2446](https://github.com/roadrunner-server/roadrunner/issues/2446), [PR #2485](https://github.com/roadrunner-server/roadrunner/pull/2485), and [kafka PR #663](https://github.com/roadrunner-server/kafka/pull/663).

### 📦 `amqp` driver

- ✨ **Consumer arguments**: `amqp` (`v6.1.0`) adds `queue.consumer_args` for `basic.consume` arguments such as RabbitMQ stream offsets, normalizes integer values, and preserves arguments across `Run`, `Resume`, and reconnects. See [amqp PR #299](https://github.com/roadrunner-server/amqp/pull/299), [amqp PR #308](https://github.com/roadrunner-server/amqp/pull/308), and [PR #2495](https://github.com/roadrunner-server/roadrunner/pull/2495).
- 🐛 **Consumer state across redial**: `amqp` (`v6.1.0`) tracks desired consumer state across `Run`, `Pause`, `Resume`, and `Stop` so paused pipelines stay paused and active consumers restore cleanly after redial. See [amqp PR #305](https://github.com/roadrunner-server/amqp/pull/305) and [PR #2495](https://github.com/roadrunner-server/roadrunner/pull/2495).

### 📦 `redis` driver

- 🐛 **Redis 6.2+ and Valkey compatibility**: `redis` (`v6.1.1`) removes the Redis 8.0 server version check in the Redis Jobs driver so Redis 6.2+ and Valkey 8 and 9 run Jobs pipelines without version rejection. See [redis PR #268](https://github.com/roadrunner-server/redis/pull/268) and [PR #2495](https://github.com/roadrunner-server/roadrunner/pull/2495).

### 📦 `temporal` plugin

- ✨ **StatsD tagged metrics**: `temporal` (`v6.3.0`) adds `temporal.metrics.statsd.tag_format` supporting `datadog`, `influxdb`, and `graphite`, fixes duplicate StatsD metric prefixes, and removes the `go.temporal.io/server` dependency. See [FR #1288](https://github.com/roadrunner-server/roadrunner/issues/1288), [PR #2494](https://github.com/roadrunner-server/roadrunner/pull/2494), and [temporal PR #906](https://github.com/temporalio/roadrunner-temporal/pull/906).

## 3.3.2 (2026-12-03)

### 📦 `http` plugin

- 🐛 **Deterministic form and upload JSON keys**: `http` (`v6.1.3`) sorts JSON object keys deterministically when encoding parsed form bodies and uploaded file trees with `encoding/json/v2`. This restores stable key order in PHP for indexed form and upload arrays. See [BUG #2481](https://github.com/roadrunner-server/roadrunner/issues/2481), [PR #2482](https://github.com/roadrunner-server/roadrunner/pull/2482), and [http PR #319](https://github.com/roadrunner-server/http/pull/319).

### 📦 `temporal` plugin

- 🐛 **Nil worker pool guards**: `temporal` (`v6.2.1`) guards against uninitialized (`nil`) workflow and activity pools in `Workers()`, `Reset()`, `AddWorker()`, and `RemoveWorker()`. This prevents a nil-pointer panic when `rr workers` or informer RPC calls run before pools initialize or after `Serve()` fails during startup. See [temporal Issue #897](https://github.com/temporalio/roadrunner-temporal/issues/897), [temporal PR #898](https://github.com/temporalio/roadrunner-temporal/pull/898), and [PR #2482](https://github.com/roadrunner-server/roadrunner/pull/2482).

## 3.3.1 (2026-12-01)

### 🎯 Core

- 🐛 **Goridge JSON RPC compatibility**: `goridge` (`v4.0.2`) matches struct field names case-insensitively when decoding JSON RPC bodies. This fixes `metrics.Add`, `metrics.Sub`, `metrics.Observe`, and `metrics.Set` calls from the PHP client (`name`, `value`, `labels`) while keeping Go field names working. `goridge` also encodes and decodes `time.Duration` values as nanoseconds and handles empty protobuf structs over JSON RPC. Duplicate JSON keys remain rejected. See [BUG #2478](https://github.com/roadrunner-server/roadrunner/issues/2478), [PR #2479](https://github.com/roadrunner-server/roadrunner/pull/2479), and [goridge PR #233](https://github.com/roadrunner-server/goridge/pull/233).

### 📦 `jobs` drivers

- 🐛 **Binary broker headers UTF-8 handling**: `amqp` (`v6.0.2`), `kafka` (`v6.1.2`), and `sqs` (`v6.0.2`) replace invalid UTF-8 bytes with `U+FFFD` when marshaling and unmarshaling broker header and job context JSON instead of failing and rejecting the job. See [amqp PR #297](https://github.com/roadrunner-server/amqp/pull/297), [kafka PR #661](https://github.com/roadrunner-server/kafka/pull/661), and [sqs PR #918](https://github.com/roadrunner-server/sqs/pull/918).
- 🐛 **NATS unpack nil options guard**: `nats` (`v6.0.2`) matches RoadRunner job JSON keys case-insensitively on unpack and falls back to a synthetic raw payload item when decoded `options` are missing or `null`. This prevents a nil-pointer panic when consuming non-RoadRunner JSON messages. See [nats PR #313](https://github.com/roadrunner-server/nats/pull/313).

### 📦 `grpc` plugin

- 🐛 **Response metadata UTF-8 handling**: `grpc` (`v6.0.2`) replaces invalid UTF-8 bytes with `U+FFFD` when unmarshaling worker response context, headers, and trailers JSON, matching the request metadata encoder. See [grpc PR #160](https://github.com/roadrunner-server/grpc/pull/160).

## 3.3.0 (2026-12-01)

### 🎯 Core

- ✨ **Graceful shutdown ordering**: `endure` (`v2.7.1`, `v2.7.2`) stops active plugins in reverse dependency order. Provider plugins such as `logger` stop only after dependent plugins finish in-flight requests and close worker pools. This preserves HTTP access logs, worker stderr, and pool shutdown logs after `SIGTERM`. See [BUG #2471](https://github.com/roadrunner-server/roadrunner/issues/2471), [PR #2472](https://github.com/roadrunner-server/roadrunner/pull/2472), [endure PR #236](https://github.com/roadrunner-server/endure/pull/236), and [endure PR #238](https://github.com/roadrunner-server/endure/pull/238).
- 🐛 **Endure configuration loading**: RoadRunner loads the `endure` section through the `config` plugin. This applies `include`, `envfile`, environment expansion, and `-o` CLI overrides to `endure` settings. The `config` plugin (`v6.0.1`) merges included leaf keys and keeps non-overridden keys in the same section. See [BUG #2444](https://github.com/roadrunner-server/roadrunner/issues/2444), [PR #2474](https://github.com/roadrunner-server/roadrunner/pull/2474), [BUG #2445](https://github.com/roadrunner-server/roadrunner/issues/2445), and [config PR #121](https://github.com/roadrunner-server/config/pull/121).
- ✨ **JSON v2 migration**: RoadRunner migrates JSON encoding and decoding to Go `encoding/json/v2` in `goridge` (`v4.0.1`), `pool` (`v2.0.1`), `rpc` (`v6.0.1`), `status` (`v6.0.1`), `centrifuge` (`v6.0.1`), `grpc` (`v6.0.1`), and nine Jobs drivers (`amqp`, `beanstalk`, `boltdb`, `google-pub-sub`, `kafka`, `memory`, `nats`, `nsq`, `sqs`). The JSON v2 encoder and decoder reject duplicate object keys and keep `<`, `>`, and `&` unescaped. `goridge`, `pool`, `rpc`, and the Jobs drivers reject invalid UTF-8 bytes. `status`, `centrifuge`, and `grpc` replace invalid UTF-8 bytes. Empty or nil Jobs header maps and slices serialize as `{}` and `[]` instead of `null`. See [goridge PR #229](https://github.com/roadrunner-server/goridge/pull/229), [pool PR #78](https://github.com/roadrunner-server/pool/pull/78), [rpc PR #141](https://github.com/roadrunner-server/rpc/pull/141), [status PR #166](https://github.com/roadrunner-server/status/pull/166), [centrifuge PR #251](https://github.com/roadrunner-server/centrifuge/pull/251), [grpc PR #157](https://github.com/roadrunner-server/grpc/pull/157), and [kafka PR #643](https://github.com/roadrunner-server/kafka/pull/643).
- 🐛 **Configuration schema and toolchain**: Update Go in `go.mod`, `go.work`, and `tests/go.mod` to `1.27.4`. Update `.rr.yaml` comments and JSON schema descriptions for `status`. Sync `temporal` `v6.2.0` properties in `3.0.schema.json`. Run E2E tests on PHP `8.6`. See [PR #2472](https://github.com/roadrunner-server/roadrunner/pull/2472), [PR #2477](https://github.com/roadrunner-server/roadrunner/pull/2477), and [commit `8a865b6`](https://github.com/roadrunner-server/roadrunner/commit/8a865b627c23cdcfbb2474c97d024d0a93e4c87d).

### 📦 `status` plugin

- 🐛 **Active-worker readiness**: `/ready` and `/readyz` return HTTP `200` when at least one worker is active (`Ready` or `Working`) instead of requiring an idle worker. This applies to `http` (`v6.1.2`), `grpc` (`v6.0.1`), `jobs` (`v6.1.2`), `centrifuge` (`v6.0.1`), and `temporal` (`v6.2.0`). Each plugin guards against uninitialized (`nil`) worker pools and returns `503` until pools start. See [Issue #2403](https://github.com/roadrunner-server/roadrunner/issues/2403), [http PR #315](https://github.com/roadrunner-server/http/pull/315), [grpc PR #158](https://github.com/roadrunner-server/grpc/pull/158), [jobs PR #170](https://github.com/roadrunner-server/jobs/pull/170), [centrifuge PR #253](https://github.com/roadrunner-server/centrifuge/pull/253), and [temporal PR #880](https://github.com/temporalio/roadrunner-temporal/pull/880).
- 🐛 **Consistent error status codes**: `status` (`v6.0.1`) returns `unavailable_status_code` (`503` by default) on `/health`, `/livez`, `/ready`, and `/readyz` when a checked plugin fails, returns nil status, or is uninitialized. It also returns `unavailable_status_code` when `?plugin=` matches no registered plugin. Each request writes response headers once. See [status PR #168](https://github.com/roadrunner-server/status/pull/168).

### 📦 `jobs` plugin

- 🐛 **Concurrent pipeline declaration**: Serialize `jobs.Declare` calls to prevent duplicate drivers and orphan consumers for the same pipeline name. Stop the initialized driver if `Run` fails. See [Issue #2438](https://github.com/roadrunner-server/roadrunner/issues/2438), [Issue #2433](https://github.com/roadrunner-server/roadrunner/issues/2433), and [jobs PR #164](https://github.com/roadrunner-server/jobs/pull/164).
- 🐛 **Pipeline restart state and error reporting**: Preserve paused or active pipeline state across automatic pipeline restarts. Report a service error if restarting a dynamically declared pipeline fails. See [Issue #2440](https://github.com/roadrunner-server/roadrunner/issues/2440), [Issue #2439](https://github.com/roadrunner-server/roadrunner/issues/2439), [jobs PR #166](https://github.com/roadrunner-server/jobs/pull/166), and [jobs PR #167](https://github.com/roadrunner-server/jobs/pull/167).
- 🐛 **Shutdown and worker allocation timeouts**: Cancel execution contexts and destroy worker pools during `Stop` without blocking on running handlers. Retry unstarted jobs instead of dropping them with `Nack` when worker allocation times out. See [Issue #2443](https://github.com/roadrunner-server/roadrunner/issues/2443), [Issue #2447](https://github.com/roadrunner-server/roadrunner/issues/2447), [jobs PR #168](https://github.com/roadrunner-server/jobs/pull/168), [jobs PR #169](https://github.com/roadrunner-server/jobs/pull/169), [jobs PR #165](https://github.com/roadrunner-server/jobs/pull/165), and [PR #2475](https://github.com/roadrunner-server/roadrunner/pull/2475).

### 📦 `proxy_ip_parser` middleware

- 🐛 **Port-less IPv6 in Forwarded**: `proxy_ip_parser` (`v6.0.1`) strips outer square brackets from port-less IPv6 addresses in the `Forwarded` header `for=` parameter (such as `for="[2001:db8:cafe::17]"`). Addresses with a port keep their brackets. See [PR #153](https://github.com/roadrunner-server/proxy_ip_parser/pull/153).

### 📦 `temporal` plugin

- ✨ **Nexus support**: Host Nexus service handlers on Temporal PHP workers and call Nexus operations across endpoints and task queues. Call `temporal.GetNexusServiceNames` over RPC to list registered services. Handler execution uses the activity worker pool, so `temporal.disable_activity_workers: true` skips Nexus service registration. See [PR #804](https://github.com/temporalio/roadrunner-temporal/pull/804).
- ✨ **External payload storage**: Offload large workflow and activity payloads with `temporal.external_storage`. Use the built-in AWS S3 driver (`driver: s3`) or a custom `api.StorageDriver` plugin, with replay RPC support. See [PR #874](https://github.com/temporalio/roadrunner-temporal/pull/874).
- ✨ **AWS Lambda Runtime API mode**: Answer the `AWS_LAMBDA_RUNTIME_API` runtime loop directly from the Temporal plugin. The plugin starts Temporal pollers per invocation and drains workers within `temporal.lambda.graceful_timeout` and `temporal.lambda.shutdown_buffer`. See [Issue #839](https://github.com/temporalio/roadrunner-temporal/issues/839) and [PR #876](https://github.com/temporalio/roadrunner-temporal/pull/876).
- ✨ **Workflow cancellation reason**: Forward incoming workflow cancellation `cause` strings to PHP. Pass outgoing `reason` strings when canceling external workflows. See [PR #881](https://github.com/temporalio/roadrunner-temporal/pull/881).
- 🐛 **Dynamic workflow versioning**: Pass declared `versioning_behavior` values for dynamic workflows to the Temporal Go SDK through `LoadDynamicRuntimeOptions`. Use the worker default when `versioning_behavior` is unspecified. See [PR #875](https://github.com/temporalio/roadrunner-temporal/pull/875).
- 🐛 **Active-worker readiness**: Return HTTP `200` from `/ready` and `/readyz` when at least one worker is active (`Ready` or `Working`). Guard against uninitialized pools during startup. See [PR #880](https://github.com/temporalio/roadrunner-temporal/pull/880).

## 3.2.0 (2026-11-26)

### 🎯 Core

- ✨ **Linux packages**: Install RoadRunner from an RPM on amd64 or arm64. Debian packages now use the name `roadrunner` across versions and set file ownership to `root`. See [RPM packages](https://github.com/roadrunner-server/roadrunner/pull/2460) and [Debian packages](https://github.com/roadrunner-server/roadrunner/pull/2467).
- ✨ **Composer package**: The v3 metapackage moved from `spiral/roadrunner` to `roadrunner/roadrunner`. See [PR #2431](https://github.com/roadrunner-server/roadrunner/pull/2431).
- 🐛 **Configuration schema**: RoadRunner uses the `logger` and `amqp` plugin schemas for v3 validation. The logger schema accepts `format` and `time_format`, rejects `file_logger_options`, and removes a trailing comma in channel options. The AMQP schema and sample configuration use named connections and nested `exchange` and `queue` settings. See [BUG #2420](https://github.com/roadrunner-server/roadrunner/issues/2420), [PR #2461](https://github.com/roadrunner-server/roadrunner/pull/2461), and [logger PR #128](https://github.com/roadrunner-server/logger/pull/128).
- 🐛 **Security and dependencies**: Update Go in `go.mod` to `1.27.3` ([CVE-2026-111943](https://pkg.go.dev/vuln/GO-2026-6809)) and `golang.org/x/net` to `v0.63.0` ([CVE-2026-78661](https://www.cve.org/CVERecord?id=CVE-2026-78661)). Retract the accidentally published `v3.1.0` Go module version. See [Issue #2456](https://github.com/roadrunner-server/roadrunner/issues/2456) and [PR #2429](https://github.com/roadrunner-server/roadrunner/pull/2429).

### 📦 `http` plugin

- ✨ **HTTP/3**: Configure `http.http3` to start the HTTP/3 listener without the `-e` flag. See [PR #294](https://github.com/roadrunner-server/http/pull/294).
- 🐛 **Multipart upload cleanup**: Remove temporary multipart files when request form parsing fails. This prevents unauthenticated temporary disk fill on HTTP/3 and FastCGI listeners. See [GHSA-f9gq-r78x-2pg4](https://github.com/roadrunner-server/roadrunner/security/advisories/GHSA-f9gq-r78x-2pg4) and [PR #314](https://github.com/roadrunner-server/http/pull/314).
- 🐛 **ACME issuer and renewal**: Apply `email`, `use_production_endpoint`, `challenge_type`, and alternate port settings to the configured CertMagic issuer and restore certificate renewal. See [BUG #2455](https://github.com/roadrunner-server/roadrunner/issues/2455) and [PR #307](https://github.com/roadrunner-server/http/pull/307).

### 📦 `fileserver` plugin

- ✨ **Fiber v3**: Use Fiber v3 for static file serving and match URL prefixes at path-segment boundaries. See [PR #107](https://github.com/roadrunner-server/fileserver/pull/107).

### 📦 `jobs` plugin

- ✨ **Redis Streams**: Use `driver: redis` to run Jobs pipelines on Redis 8.0 or later. The driver supports delayed delivery and recovers unacknowledged jobs when a consumer stops. See [FR #965](https://github.com/roadrunner-server/roadrunner/issues/965) and [PR #2466](https://github.com/roadrunner-server/roadrunner/pull/2466).

### 📦 `kafka` driver

- ✨ **Partition ordering**: Set `consumer_options.pipelining_strategy` to `Serial` to finish each record and its retries before processing the next record from that partition. Other partitions can still run in parallel. See [FR #2222](https://github.com/roadrunner-server/roadrunner/issues/2222) and [PR #632](https://github.com/roadrunner-server/kafka/pull/632).
- 🐛 **Pause and resume**: Start one consumer listener per pipeline across pause and resume operations. See [PR #632](https://github.com/roadrunner-server/kafka/pull/632).

### 📦 `redis` driver

- ✨ **Native Redis commands**: Call Redis commands over RPC using a named Redis KV connection. For example, use `redis.IncrBy` for atomic counters, `redis.HSet` for hashes, and `redis.ZAdd` for sorted sets. See [FR #1195](https://github.com/roadrunner-server/roadrunner/issues/1195) and [PR #250](https://github.com/roadrunner-server/redis/pull/250).

### 📦 `metrics` plugin

- ✨ **Prometheus metrics**: Set `metrics.prefix` and `metrics.labels` to add a name prefix and constant labels to metrics from RoadRunner plugins. Application, Go, and process metrics keep their names and labels. See [FR #2145](https://github.com/roadrunner-server/roadrunner/issues/2145) and [PR #208](https://github.com/roadrunner-server/metrics/pull/208).

### 📦 `temporal` plugin

- ✨ **Activity resets**: `temporal.RecordActivityHeartbeat` returns `"reset": true` when the server resets a running activity. With [Temporal PHP SDK 2.19](https://github.com/temporalio/sdk-php/releases/tag/v2.19) or later, `Activity::heartbeat()` throws `ActivityResetException` so PHP code can distinguish a reset from cancellation. See [FR #2249](https://github.com/roadrunner-server/roadrunner/issues/2249) and [PR #842](https://github.com/temporalio/roadrunner-temporal/pull/842).

## 3.0.0 (2026-10-08)

RoadRunner v3 uses v6 Go plugins. See [Upgrade from v2025 to v3](https://github.com/roadrunner-server/docs/blob/release/v3/intro/v3-migration.md) for the required configuration and API changes.

### 🎯 Core

- ✨ **Go module**: Import RoadRunner through `github.com/roadrunner-server/roadrunner/v3`. See [Embedding a server](https://github.com/roadrunner-server/docs/blob/release/v3/customization/embedding.md).
- ✨ **Plugin API**: Protobuf schemas, generated Go messages, and Go plugin contracts now have separate repositories: `api`, `api-go/v6`, and `api-plugins/v6`. Custom plugins use `log/slog`, `pool/v2`, and `goridge/v4`. See [Writing a Plugin](https://github.com/roadrunner-server/docs/blob/release/v3/customization/plugin.md), [PR](https://github.com/roadrunner-server/roadrunner/pull/2383).
- ✨ **Unix sockets**: Configure socket mode, owner, and group for supported listeners and worker relays. See [Configuration](https://github.com/roadrunner-server/docs/blob/release/v3/intro/config.md#unix-socket-attributes), [FR](https://github.com/roadrunner-server/roadrunner/issues/1789).
- ✨ **Environment files**: Load the root `envfile` without experimental mode. A configured file is required when the server starts. See [Environment](https://github.com/roadrunner-server/docs/blob/release/v3/php/environment.md).
- ✨ **RPC codecs**: Goridge v4 removes MessagePack support. JSON, protobuf, Gob, and raw payloads remain available through the existing Goridge RPC transport. See [RPC](https://github.com/roadrunner-server/docs/blob/release/v3/php/rpc.md), [PR](https://github.com/roadrunner-server/goridge/pull/194).
- ✨ **Worker scaling**: Retry worker acquisition after automatic scale-up and revise idle-worker removal. `dynamic_allocator.max_workers` counts workers added above the base pool size. See [Auto workers scaling](https://github.com/roadrunner-server/docs/blob/release/v3/php/auto-scaling.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2086).
- ✨ **Initialization environment**: Values in `server.on_init.env` override inherited values. See [Server](https://github.com/roadrunner-server/docs/blob/release/v3/plugins/server.md), [PR](https://github.com/roadrunner-server/server/pull/137).
- ✨ **Default plugins**: Add NSQ, HTTP rate limiting, Zstd compression, and the protobuf registry to the default container. TCP requires a [custom build](https://github.com/roadrunner-server/docs/blob/release/v3/plugins/tcp.md). See [NSQ and TCP](https://github.com/roadrunner-server/roadrunner/pull/2383), [rate limiting](https://github.com/roadrunner-server/roadrunner/pull/2389), and [Zstd and Protoreg](https://github.com/roadrunner-server/roadrunner/pull/2410).

### 📦 `http` plugin

- ✨ **Middleware order**: Requests enter `http.middleware` from left to right. Reverse a v5 list to keep its previous order. See [Middleware order](https://github.com/roadrunner-server/docs/blob/release/v3/http/http.md#middleware-order), [PR](https://github.com/roadrunner-server/http/pull/226).
- ✨ **Cleartext HTTP/2**: Use HTTP/2 prior knowledge for H2C connections. HTTP/1.1 `Upgrade: h2c` is no longer supported. See [HTTP/2](https://github.com/roadrunner-server/docs/blob/release/v3/http/http.md#http2).
- ✨ **PROXY protocol**: Accept v1 and v2 headers on HTTP and HTTPS listeners with explicit trusted proxy addresses. See [HTTP](https://github.com/roadrunner-server/docs/blob/release/v3/http/http.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/937).

### 📦 `proxy_ip_parser` middleware

- ✨ **Trusted headers**: Select forwarding headers and their priority through `http.trusted_headers`. See [Proxy IP parser](https://github.com/roadrunner-server/docs/blob/release/v3/http/proxy.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/1515).

### 📦 `static` middleware

- ✨ **File serving controls**: Configure URL prefixes, metadata cache TTL, missing-file cache TTL, and cache limits. Reset both caches with `rr reset static`. Weak ETags now use file size and modification time. See [Static files](https://github.com/roadrunner-server/docs/blob/release/v3/http/static.md), [PR](https://github.com/roadrunner-server/static/pull/147).

### 📦 `rate_limiter` middleware

- ✨ **Request limits**: Limit requests by global, IP, or header key. Rejected requests return `429` with `Retry-After`. See [Rate limiter](https://github.com/roadrunner-server/docs/blob/release/v3/http/rate-limiter.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/934).

### 📦 `zstd` middleware

- ✨ **Response compression**: Compress HTTP responses with Zstandard when the client accepts `zstd`. See [Zstd](https://github.com/roadrunner-server/docs/blob/release/v3/http/zstd.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2080).

### 📦 `grpc` plugin

- ✨ **Server reflection**: Discover services through reflection and retrieve PHP service descriptors through the bundled Protoreg plugin. See [Protoreg](https://github.com/roadrunner-server/docs/blob/release/v3/grpc/protoreg.md#server-reflection), [FR](https://github.com/roadrunner-server/roadrunner/issues/1208).
- ✨ **Error details**: Include supported `google.rpc.Status` details in failed unary-call logs. See [gRPC](https://github.com/roadrunner-server/docs/blob/release/v3/grpc/grpc.md#error-details-in-logs), [FR](https://github.com/roadrunner-server/roadrunner/issues/1897).

### 📦 `amqp` driver

- ✨ **Named connections**: Connect pipelines to different brokers. Static pipelines require `config.connection` and nested `exchange` and `queue` settings; AMQP `config.version` is removed. See [RabbitMQ](https://github.com/roadrunner-server/docs/blob/release/v3/queues/amqp.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/1962).
- ✨ **Declaration controls**: Configure queue and exchange declarations independently. Use existing broker resources with accounts that cannot declare them. See [RabbitMQ](https://github.com/roadrunner-server/docs/blob/release/v3/queues/amqp.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2275).

### 📦 `jobs` plugin

- ✨ **Named worker pools**: Assign pipelines to separate PHP worker pools with their own commands and capacity. The `pool` header selects the destination pool. See [Jobs](https://github.com/roadrunner-server/docs/blob/release/v3/queues/overview-queues.md#named-worker-pools), [PR](https://github.com/roadrunner-server/jobs/pull/139).
- ✨ **Trace continuity**: Preserve valid producer trace context when jobs are submitted through RPC. See [Jobs](https://github.com/roadrunner-server/docs/blob/release/v3/queues/overview-queues.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2211).
- ✨ **Outcome metrics**: Count successful, failed, and requeued attempts separately with `rr_jobs_jobs_requeue`. Outcome and push totals use counters. See [Metrics](https://github.com/roadrunner-server/docs/blob/release/v3/lab/metrics.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/1566).

### 📦 `nsq` driver

- ✨ **NSQ jobs**: Publish and consume jobs through NSQ topics and channels. Support broker discovery, delayed delivery, acknowledgements, and configurable reconnection intervals. See [NSQ](https://github.com/roadrunner-server/docs/blob/release/v3/queues/nsq.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/1948).

### 📦 `nats` driver

- ✨ **Stream retention**: Preserve stream contents when a pipeline stops unless stream deletion is enabled. Review retention and repeated-delivery handling when upgrading. See [NATS](https://github.com/roadrunner-server/docs/blob/release/v3/queues/nats.md), [PR](https://github.com/roadrunner-server/nats/pull/226).
- ✨ **Acknowledgment wait**: Configure `ack_wait` for JetStream redelivery timing. See [NATS](https://github.com/roadrunner-server/docs/blob/release/v3/queues/nats.md), [PR](https://github.com/roadrunner-server/nats/pull/190).

### 📦 `kafka` driver

- ✨ **Direct partition consumption**: Apply `consume_partitions` to select topic partitions and starting offsets. See [Kafka](https://github.com/roadrunner-server/docs/blob/release/v3/queues/kafka.md), [PR](https://github.com/roadrunner-server/kafka/pull/580).
- 🐛 **Requeue isolation**: A requeued job, or a job nacked with redelivery, goes back to the RoadRunner priority queue. The driver no longer produces a copy to the source topic, so other consumer groups do not receive the retry. The driver honors the requested delay. A burst of retries no longer drops jobs. A retry waits in memory: it is lost after a stop, restart, or crash once a later offset of its partition is committed. See [Kafka](https://github.com/roadrunner-server/docs/blob/release/v3/queues/kafka.md), [BUG](https://github.com/roadrunner-server/roadrunner/issues/2413).
- 🐛 **Consumer recovery**: When the consumer gets a non-retriable Kafka error, for example when the broker denies access to the topic or removes the consumer from the group, the `jobs` plugin restarts the pipeline. The old consumer closes, and a pipeline in `jobs.consume` continues with a new consumer. If the restart of a configured pipeline fails, RoadRunner stops with an error. See [Kafka](https://github.com/roadrunner-server/docs/blob/release/v3/queues/kafka.md), [BUG](https://github.com/roadrunner-server/roadrunner/issues/2391).

### 📦 `sqs` driver

- 🐛 **FIFO retry delivery**: Use a fresh broker deduplication ID for each republished retry while retaining the application job ID. This prevents SQS from discarding the retry as a duplicate of the deleted original. See [SQS](https://github.com/roadrunner-server/docs/blob/release/v3/queues/sqs.md), [PR](https://github.com/roadrunner-server/sqs/pull/864).

### 📦 `beanstalk` driver

- ✨ **Job headers**: Preserve headers through storage and retries, including trace context and named-pool routing. Existing messages cannot recover headers that were not stored. See [Beanstalk](https://github.com/roadrunner-server/docs/blob/release/v3/queues/beanstalk.md).

### 📦 `logger` plugin

- ✨ **Logging configuration**: Use Go `log/slog` with JSON, text, and raw formats. Configure file destinations through `output`; built-in rotation and `file_logger_options` are removed. See [Logger](https://github.com/roadrunner-server/docs/blob/release/v3/lab/logger.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/1750).
- ✨ **Custom formats**: Set `format` placeholders and `time_format` to control log records and timestamps. See [Logger](https://github.com/roadrunner-server/docs/blob/release/v3/lab/logger.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/1376).
- ✨ **Non-blocking output**: Queue log records before writing them. A full output queue drops new records to keep application calls responsive. See [Logger](https://github.com/roadrunner-server/docs/blob/release/v3/lab/logger.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2195).

### 📦 `lock` plugin

- ✨ **Redis backend**: Share locks between RoadRunner instances through Redis with the existing lock RPC API. The in-memory backend remains the default. See [Locks](https://github.com/roadrunner-server/docs/blob/release/v3/plugins/locks.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2070).

### 📦 `redis` driver

- ✨ **Sentinel authentication**: Configure `sentinel_username` and `sentinel_password` independently from Redis master credentials. Password-only Sentinel authentication remains supported. See [Redis](https://github.com/roadrunner-server/docs/blob/release/v3/kv/redis.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2407).

### 📦 `service` plugin

- ✨ **Deferred updates**: Change stored service configuration through `service.Update`. Existing processes keep their current settings; new processes use the updated values. PHP applications need client and DTO support for this method. See [Service](https://github.com/roadrunner-server/docs/blob/release/v3/plugins/service.md), [FR](https://github.com/roadrunner-server/roadrunner/issues/2119).

### 📦 `status` plugin

- ✨ **Kubernetes probes**: Use `/livez` as an alias for `/health` and `/readyz` as an alias for `/ready`. See [HealthChecks](https://github.com/roadrunner-server/docs/blob/release/v3/lab/health.md), [PR](https://github.com/roadrunner-server/status/pull/154).

### 📦 `otel` plugin

- ✨ **Span timing**: End named middleware spans before the next handler starts. Use the outer HTTP server span for request latency. See [OpenTelemetry](https://github.com/roadrunner-server/docs/blob/release/v3/lab/otel.md) and [HTTP tracing](https://github.com/roadrunner-server/docs/blob/release/v3/http/http.md#tracing), [FR](https://github.com/roadrunner-server/roadrunner/issues/2276).
- ✨ **Exporters**: Remove the native Zipkin exporter. Send traces through OTLP to a compatible receiver. See [OpenTelemetry](https://github.com/roadrunner-server/docs/blob/release/v3/lab/otel.md).

### 📦 `centrifuge` plugin

- ✨ **Protocol update**: Add `NotifyCacheEmpty` event support and remove `centrifuge.RateLimit`. The new event needs matching PHP DTO and handler support. See [Centrifuge](https://github.com/roadrunner-server/docs/blob/release/v3/plugins/centrifuge.md).

### 📦 `temporal` plugin

- ✨ **Worker heartbeats**: Configure the worker heartbeat interval and report PHP SDK identity with host CPU and memory metrics. See [Temporal](https://github.com/roadrunner-server/docs/blob/release/v3/workflow/temporal.md), [PR](https://github.com/temporalio/roadrunner-temporal/pull/790).
- ✨ **Dynamic workflows**: Register a catch-all workflow for workflow types without a named registration. See [Worker](https://github.com/roadrunner-server/docs/blob/release/v3/workflow/worker.md), [PR](https://github.com/temporalio/roadrunner-temporal/pull/784).
- 🐛 **Activity-worker recovery**: Replace a failed activity worker without restarting healthy workers in the same activity pool. See [Worker](https://github.com/roadrunner-server/docs/blob/release/v3/workflow/worker.md), [BUG](https://github.com/roadrunner-server/roadrunner/issues/2335).

### 📦 `velox` builder

- ✨ **Module configuration**: Select plugins through `[plugins.<name>]`, with `module_name` and `tag`. Support module replacements, exclusions, and repeatable build timestamps. The remote build server and Windows targets are removed. See [Building a Server](https://github.com/roadrunner-server/docs/blob/release/v3/customization/build.md), [PR](https://github.com/roadrunner-server/velox/pull/350).
