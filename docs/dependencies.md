# Dependency licenses

This inventory covers every module explicitly recorded in `go.mod`, including indirect, test and model-generation dependencies. Versions come from the resolved Go module graph; license identifiers were checked against the license files distributed in the local module cache. No GPL, AGPL, LGPL, SSPL or BUSL dependency was found in this inventory.

Full upstream notices are preserved in [R1 Go dependency notices](licenses/go.txt) and [R2 additions and updates](licenses/go-r2.txt). MPL-2.0 dependencies are unmodified. Mentions of GPL in the MPL license explain its compatibility terms; these modules are used under MPL-2.0.

The gorm/gen MySQL dependencies serve the generator dependency graph; secfabric metadata supports SQLite and PostgreSQL only. Pyroscope client libraries are Apache-2.0; their inclusion comes from go-zero, and secfabric does not configure a profiling service.

R2 also records `github.com/dlclark/regexp2 v1.11.0` (MIT) in `go.sum` for upstream JSON Schema tests; it is not imported by the SecFabric binary. Its notice is included in the R2 notice file.

## Go

| Module | Version | License |
| --- | --- | --- |
| `github.com/google/cel-go` | `v0.26.1` | Apache-2.0 |
| `github.com/santhosh-tekuri/jsonschema/v6` | `v6.0.2` | Apache-2.0 |
| `sigs.k8s.io/yaml` | `v1.4.0` | MIT; Apache-2.0 (embedded YAML) |
| `cel.dev/expr` | `v0.24.0` | Apache-2.0 |
| `github.com/antlr4-go/antlr/v4` | `v4.13.0` | BSD-3-Clause |
| `github.com/stoewer/go-strcase` | `v1.2.0` | MIT |
| `filippo.io/edwards25519` | `v1.1.0` | BSD-3-Clause |
| `github.com/beorn7/perks` | `v1.0.1` | MIT |
| `github.com/cenkalti/backoff/v4` | `v4.3.0` | MIT |
| `github.com/cespare/xxhash/v2` | `v2.3.0` | MIT |
| `github.com/davecgh/go-spew` | `v1.1.1` | ISC |
| `github.com/dustin/go-humanize` | `v1.0.1` | MIT |
| `github.com/fatih/color` | `v1.18.0` | MIT |
| `github.com/glebarez/go-sqlite` | `v1.21.2` | BSD-3-Clause |
| `github.com/glebarez/sqlite` | `v1.11.0` | MIT |
| `github.com/go-logr/logr` | `v1.4.2` | Apache-2.0 |
| `github.com/go-logr/stdr` | `v1.2.2` | Apache-2.0 |
| `github.com/go-sql-driver/mysql` | `v1.9.3` | MPL-2.0 |
| `github.com/golang-jwt/jwt/v4` | `v4.5.2` | MIT |
| `github.com/golang-migrate/migrate/v4` | `v4.18.3` | MIT |
| `github.com/google/uuid` | `v1.6.0` | BSD-3-Clause |
| `github.com/grafana/pyroscope-go` | `v1.2.7` | Apache-2.0 |
| `github.com/grafana/pyroscope-go/godeltaprof` | `v0.1.9` | Apache-2.0 |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | `v2.20.0` | BSD-3-Clause |
| `github.com/hashicorp/errwrap` | `v1.1.0` | MPL-2.0 |
| `github.com/hashicorp/go-multierror` | `v1.1.1` | MPL-2.0 |
| `github.com/inconshreveable/mousetrap` | `v1.1.0` | Apache-2.0 |
| `github.com/jackc/pgpassfile` | `v1.0.0` | MIT |
| `github.com/jackc/pgservicefile` | `v0.0.0-20240606120523-5a60cdf6a761` | MIT |
| `github.com/jackc/pgx/v5` | `v5.7.4` | MIT |
| `github.com/jackc/puddle/v2` | `v2.2.2` | MIT |
| `github.com/jinzhu/inflection` | `v1.0.0` | MIT |
| `github.com/jinzhu/now` | `v1.1.5` | MIT |
| `github.com/klauspost/compress` | `v1.18.0` | BSD-3-Clause; Apache-2.0 and other permissive notices (see license text) |
| `github.com/lib/pq` | `v1.10.9` | MIT |
| `github.com/mattn/go-colorable` | `v0.1.13` | MIT |
| `github.com/mattn/go-isatty` | `v0.0.20` | MIT |
| `github.com/munnerz/goautoneg` | `v0.0.0-20191010083416-a7dc8b61c822` | BSD-3-Clause |
| `github.com/openzipkin/zipkin-go` | `v0.4.3` | Apache-2.0 |
| `github.com/pelletier/go-toml/v2` | `v2.2.4` | MIT |
| `github.com/pmezard/go-difflib` | `v1.0.0` | BSD-2-Clause |
| `github.com/prometheus/client_golang` | `v1.23.2` | Apache-2.0 |
| `github.com/prometheus/client_model` | `v0.6.2` | Apache-2.0 |
| `github.com/prometheus/common` | `v0.66.1` | Apache-2.0 |
| `github.com/prometheus/procfs` | `v0.16.1` | Apache-2.0 |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` | BSD-3-Clause |
| `github.com/spaolacci/murmur3` | `v1.1.0` | BSD-3-Clause |
| `github.com/spf13/cobra` | `v1.9.1` | Apache-2.0 |
| `github.com/spf13/pflag` | `v1.0.6` | BSD-3-Clause |
| `github.com/stretchr/testify` | `v1.11.1` | MIT |
| `github.com/zeromicro/go-zero` | `v1.10.0` | MIT |
| `go.opentelemetry.io/otel` | `v1.29.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace` | `v1.29.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` | `v1.24.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp` | `v1.24.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/exporters/stdout/stdouttrace` | `v1.24.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/exporters/zipkin` | `v1.24.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/metric` | `v1.29.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/sdk` | `v1.29.0` | Apache-2.0 |
| `go.opentelemetry.io/otel/trace` | `v1.29.0` | Apache-2.0 |
| `go.opentelemetry.io/proto/otlp` | `v1.3.1` | Apache-2.0 |
| `go.uber.org/atomic` | `v1.10.0` | MIT |
| `go.uber.org/automaxprocs` | `v1.6.0` | MIT |
| `go.yaml.in/yaml/v2` | `v2.4.2` | Apache-2.0 AND MIT |
| `golang.org/x/crypto` | `v0.41.0` | BSD-3-Clause |
| `golang.org/x/exp` | `v0.0.0-20240112132812-db7319d0e0e3` | BSD-3-Clause |
| `golang.org/x/mod` | `v0.26.0` | BSD-3-Clause |
| `golang.org/x/net` | `v0.43.0` | BSD-3-Clause |
| `golang.org/x/sync` | `v0.16.0` | BSD-3-Clause |
| `golang.org/x/sys` | `v0.35.0` | BSD-3-Clause |
| `golang.org/x/text` | `v0.28.0` | BSD-3-Clause |
| `golang.org/x/time` | `v0.10.0` | BSD-3-Clause |
| `golang.org/x/tools` | `v0.35.0` | BSD-3-Clause |
| `google.golang.org/genproto/googleapis/api` | `v0.0.0-20240826202546-f6391c0de4c7` | Apache-2.0 |
| `google.golang.org/genproto/googleapis/rpc` | `v0.0.0-20240826202546-f6391c0de4c7` | Apache-2.0 |
| `google.golang.org/grpc` | `v1.65.0` | Apache-2.0 |
| `google.golang.org/protobuf` | `v1.36.11` | BSD-3-Clause |
| `gopkg.in/yaml.v2` | `v2.4.0` | Apache-2.0 AND MIT |
| `gopkg.in/yaml.v3` | `v3.0.1` | Apache-2.0 AND MIT |
| `gorm.io/datatypes` | `v1.2.4` | MIT |
| `gorm.io/driver/mysql` | `v1.5.7` | MIT |
| `gorm.io/driver/postgres` | `v1.5.11` | MIT |
| `gorm.io/gen` | `v0.3.29` | MIT |
| `gorm.io/gorm` | `v1.25.12` | MIT |
| `gorm.io/hints` | `v1.1.0` | MIT |
| `gorm.io/plugin/dbresolver` | `v1.5.3` | MIT |
| `modernc.org/libc` | `v1.22.5` | BSD-3-Clause |
| `modernc.org/mathutil` | `v1.5.0` | BSD-3-Clause |
| `modernc.org/memory` | `v1.5.0` | BSD-3-Clause |
| `modernc.org/sqlite` | `v1.23.1` | BSD-3-Clause (Go port); SQLite public domain |

## Frontend

All entries in `web/package-lock.json` were checked using their published SPDX metadata, including optional packages for other platforms. The complete inventory is [npm dependencies](licenses/npm-dependencies.json); installed-package license text and notices are preserved in [npm notices](licenses/npm.txt). Packages omitting a separate license file, package-family attributions, and the shadcn/ui MIT notice are documented in [additional notices](licenses/npm-additional.txt).

No unknown, GPL, AGPL, LGPL, SSPL or BUSL license was found. Build-only datasets include caniuse-lite (CC-BY-4.0) and mdn-data (CC0-1.0); their notices are retained. Lightning CSS is unmodified MPL-2.0. Local UI components follow shadcn/ui conventions and use MIT-licensed Radix primitives. The stackback test dependency also includes a V8 BSD-3-Clause notice preserved in the additional notices.

Direct dependencies (including development/test tools):

| Package | Version | Use | License |
| --- | --- | --- | --- |
| `@hookform/resolvers` | `5.2.2` | Runtime | MIT |
| `@radix-ui/react-dialog` | `1.1.15` | Runtime | MIT |
| `@radix-ui/react-dropdown-menu` | `2.1.16` | Runtime | MIT |
| `@radix-ui/react-slot` | `1.2.3` | Runtime | MIT |
| `@tanstack/react-query` | `5.90.2` | Runtime | MIT |
| `@tanstack/react-table` | `8.21.3` | Runtime | MIT |
| `class-variance-authority` | `0.7.1` | Runtime | Apache-2.0 |
| `clsx` | `2.1.1` | Runtime | MIT |
| `i18next` | `25.5.2` | Runtime | MIT |
| `lucide-react` | `0.544.0` | Runtime | ISC |
| `react` | `19.1.1` | Runtime | MIT |
| `react-dom` | `19.1.1` | Runtime | MIT |
| `react-hook-form` | `7.62.0` | Runtime | MIT |
| `react-i18next` | `15.7.3` | Runtime | MIT |
| `react-router-dom` | `7.18.4` | Runtime | MIT |
| `tailwind-merge` | `3.3.1` | Runtime | MIT |
| `zod` | `4.1.11` | Runtime | MIT |
| `@eslint/js` | `9.36.0` | Build / test | MIT |
| `@playwright/test` | `1.60.0` | Build / test | Apache-2.0 |
| `@tailwindcss/vite` | `4.1.13` | Build / test | MIT |
| `@testing-library/jest-dom` | `6.8.0` | Build / test | MIT |
| `@testing-library/react` | `16.3.0` | Build / test | MIT |
| `@testing-library/user-event` | `14.6.1` | Build / test | MIT |
| `@types/node` | `22.18.6` | Build / test | MIT |
| `@types/react` | `19.1.13` | Build / test | MIT |
| `@types/react-dom` | `19.1.9` | Build / test | MIT |
| `@vitejs/plugin-react` | `5.0.3` | Build / test | MIT |
| `eslint` | `9.36.0` | Build / test | MIT |
| `eslint-plugin-react-hooks` | `5.2.0` | Build / test | MIT |
| `globals` | `16.4.0` | Build / test | MIT |
| `jsdom` | `27.0.0` | Build / test | MIT |
| `tailwindcss` | `4.1.13` | Build / test | MIT |
| `typescript` | `5.9.2` | Build / test | Apache-2.0 |
| `typescript-eslint` | `8.71.0` | Build / test | MIT |
| `vite` | `7.3.6` | Build / test | MIT |
| `vitest` | `4.1.11` | Build / test | MIT |

## Offline interface references

Sources: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8`.

Reference files and their license copies are not included in this repository or
release archives. The converter reads a separately supplied local archive to
extract interface facts. Its normal tests use independently authored fixtures;
reference regression tests and numeric-vector regeneration require
`SF_FLOCKS_REFERENCE`. No reference runtime is imported or linked into secfabric.
Device packages carry the project's Apache-2.0 license.

## R4 Go additions

The module license texts were read from the downloaded artifacts and preserved in [R4 notices](licenses/go-r4.txt). All additions are compatible with Go 1.24. `kin-openapi v0.133.0` is pinned because newer versions require a newer Go toolchain; the converter preserves OpenAPI 3.1 JSON Schema through its compatibility adapter. No frontend dependency changed.

| Module | Version | License |
| --- | --- | --- |
| github.com/getkin/kin-openapi | v0.133.0 | MIT |
| github.com/go-openapi/jsonpointer | v0.21.0 | Apache-2.0 |
| github.com/go-openapi/swag | v0.23.0 | Apache-2.0 |
| github.com/josharian/intern | v1.0.0 | MIT |
| github.com/mailru/easyjson | v0.7.7 | MIT |
| github.com/mohae/deepcopy | v0.0.0-20170929034955-c48cc78d4826 | MIT |
| github.com/oasdiff/yaml | v0.0.0-20250309154309-f31be36b4037 | MIT; BSD-3-Clause |
| github.com/oasdiff/yaml3 | v0.0.0-20250309153720-d2182401db90 | MIT; Apache-2.0 |
| github.com/perimeterx/marshmallow | v1.1.5 | MIT |
| github.com/woodsbury/decimal128 | v1.3.0 | 0BSD |

`github.com/go-test/deep v1.0.8` and `github.com/ugorji/go/codec v1.2.7` are checksum-only upstream test dependencies (both MIT), not imports of the secfabric binary; their notices are also retained.


## R4 外部复核 / D15

D15 的摘要、HMAC、RSA 与 UTC 函数仅使用 Go 标准库。HTTP Host 的 IDNA
规范化直接使用已锁定的 `golang.org/x/net` v0.43.0（BSD-3-Clause），仅从
indirect 改为直接引用，没有新增模块或升级版本。

`tools/vectors/` 是离线开发期验证工具，不进入二进制。它按原始字节抽取固定
flocks commit 的纯签名/编码函数（Apache-2.0）；RSA 向量验证使用本机已有的
Python `cryptography` 46.0.7（Apache-2.0 OR BSD-3-Clause），没有安装全局依赖。
脚本、测试密钥、哈希和行号证据见该目录 README。测试私钥明确公开且只供测试。
