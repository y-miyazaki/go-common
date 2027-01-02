<!-- omit in toc -->

# go-common

![Go](https://custom-icon-badges.herokuapp.com/badge/Go-00ADD8.svg?logo=Go&logoColor=white)
![Apache-2.0](https://custom-icon-badges.herokuapp.com/badge/license-Apache%202.0-8BB80A.svg?logo=law&logoColor=white)
[![Go Report Card](https://goreportcard.com/badge/github.com/y-miyazaki/go-common)](https://goreportcard.com/report/github.com/y-miyazaki/go-common)
[![GitHub release](https://img.shields.io/github/release/y-miyazaki/go-common.svg)](https://github.com/y-miyazaki/go-common/releases/latest)
[![on-ci-push-go](https://github.com/y-miyazaki/go-common/actions/workflows/on-ci-push-go.yaml/badge.svg)](https://github.com/y-miyazaki/go-common/actions/workflows/on-ci-push-go.yaml)
[![Codecov](https://codecov.io/gh/y-miyazaki/go-common/branch/develop/graph/badge.svg)](https://codecov.io/gh/y-miyazaki/go-common)

This repository provides common libraries and example applications for Go language, utilizing libraries such as AWS SDK v2, Gin, and GORM with practical samples.

- go 1.27.4
- AWS SDK v2
- Gin (Web Framework)
- GORM (ORM)
- golangci-lint (Lint Tool)
- Delve (Debugger)

<!-- omit in toc -->

## Table of Contents

- [Installation](#installation)
- [Quick code example](#quick-code-example)
- [Configuration](#configuration)
- [Development](#development)
  - [Local development environment](#local-development-environment)
    - [Requirements](#requirements)
    - [Setup](#setup)
  - [Local development environment (devcontainer)](#local-development-environment-devcontainer)
    - [Requirements](#requirements-1)
    - [Setup](#setup-1)
  - [Commands](#commands)
    - [Build and Test](#build-and-test)
    - [Code Quality Check](#code-quality-check)
    - [Development Support](#development-support)
- [Troubleshooting](#troubleshooting)
  - [Common Issues](#common-issues)
  - [Getting Help](#getting-help)
- [License](#license)
- [Note](#note)

### Directory Structure

| Directory/File        | Description                                                                                                                                            |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| .github/              | GitHub related files                                                                                                                                   |
| .github/instructions/ | Copilot instruction files                                                                                                                              |
| .github/workflows/    | GitHub Actions CI/CD                                                                                                                                   |
| .vscode/              | VS Code settings                                                                                                                                       |
| env/                  | Environment related files                                                                                                                              |
| env/common/           | Common environment settings                                                                                                                            |
| env/common/scripts/   | Devcontainer setup scripts                                                                                                                             |
| env/example/          | Devcontainer configuration examples                                                                                                                    |
| example/              | Example applications                                                                                                                                   |
| example/gin1/         | Sample using Gin                                                                                                                                       |
| example/...           | Other examples                                                                                                                                         |
| pkg/                  | Common libraries                                                                                                                                       |
| pkg/command/          | Run external commands (`CombinedOutputStr` uses `sh -c`: no untrusted input; `output=true` logs the command and its output as is: do not pass secrets) |
| pkg/config/           | Build the logrus logger and Slack client from settings or a YAML file                                                                                  |
| pkg/dto/              | HTTP error response types                                                                                                                              |
| pkg/gincontext/       | Pass errors and messages through the Gin context                                                                                                       |
| pkg/handler/          | Base HTTP handler (error, CSV, and ZIP responses)                                                                                                      |
| pkg/infrastructure/   | AWS, DB, Redis, and Slack clients                                                                                                                      |
| pkg/logger/           | Logrus, Zap, and slog loggers, with GORM adapters                                                                                                      |
| pkg/middleware/       | Gin middleware for CORS and request logging                                                                                                            |
| pkg/model/gorm/       | GORM base models                                                                                                                                       |
| pkg/repository/       | Repositories for AWS services, Redis, and Slack; gomock mocks in `mocks/`                                                                              |
| pkg/service/          | Base service type                                                                                                                                      |
| pkg/signal/           | OS signal handling                                                                                                                                     |
| pkg/transport/        | HTTP transport that logs outgoing requests                                                                                                             |
| pkg/utils/            | String, CSV, date, byte, DSN, transaction, AWS, and Slack helpers                                                                                      |
| scripts/              | Build, validation, deployment, and DB scripts                                                                                                          |
| tools/                | Vendored mockery template for gomock                                                                                                                   |
| go.mod                | Go module definition                                                                                                                                   |
| go.sum                | Go dependencies                                                                                                                                        |
| LICENSE               | License file                                                                                                                                           |

## Installation

To use this library in your Go project, add it as a dependency:

```bash
go get github.com/y-miyazaki/go-common
```

Then, import the required packages in your code:

```go
import (
    "github.com/y-miyazaki/go-common/pkg/infrastructure" // AWS, DB, Redis, Slack clients
    "github.com/y-miyazaki/go-common/pkg/repository"     // Repositories
    // Add other packages as needed
)
```

After adding the dependency, run:

```bash
go mod tidy
```

This will download and install all necessary dependencies.

## Quick code example

Here is a tiny example showing how to use `pkg/infrastructure` helpers (adjust imports and usage to your needs):

```go
package main

import (
  "fmt"

  "github.com/y-miyazaki/go-common/pkg/infrastructure"
  "gorm.io/driver/mysql"
)

func main() {
  // Example: initialize AWS client helper
  awsCfg, err := infrastructure.GetAWSConfigNoCredentials(nil, infrastructure.AWSServiceS3, "ap-northeast-1", "")
  if err != nil {
    panic(err)
  }
  fmt.Println("AWS region:", awsCfg.Region)

  // Example: open database connection
  dsn := "user:pass@tcp(localhost:3306)/example"
  conn := infrastructure.NewMySQL(&infrastructure.MySQLConfig{Config: &mysql.Config{DSN: dsn}}, infrastructure.GetDefaultGormConfig())
  sqlDB, err := conn.DB()
  if err != nil {
    panic(err)
  }
  defer sqlDB.Close()
  fmt.Println("DB connected")
}
```

## Configuration

`config.NewConfig` takes the logger settings as `config.Setting` fields. `config.NewConfigFile` reads them from `<ConfigFileName>.yaml` in `ConfigPath` (`config.FileSetting`):

```yaml
logger:
  formatter: json # json or text
  out: stdout # only stdout is supported
  level: info # logrus level name
```

Both functions panic on an unsupported value, and `NewConfigFile` also panics when the file cannot be read. A Slack client is created only when `SlackOauthAccessToken` (a field of either struct, not a YAML key) is not empty. A later change to the file is only logged; the logger is not reconfigured.

The logrus logger redacts values of sensitive keys (such as `password`, `token`, or `clientIP`) passed to `WithField` and `WithFields`. Set `AllowSensitive` in `logger.LoggerConfig` to output them as is.

The request logs of `middleware.GinHTTPLogger`, `middleware.GinHTTPZapLogger`, and the `pkg/transport` transports pass URLs through `logger.SanitizeURL` or `logger.SanitizeURLString`; the Gin middleware also does so for the `Referer` header. A user-info password, the fragment, and query values that look like credentials or signatures are redacted. `AllowSensitive` does not change this.

`middleware.GinCors` takes a `middleware.GinCorsConfig`. It responds with 403 to a request whose `Origin` header is not in `AllowOrigins`, unless `AllowAllOrigins` is set. It answers a preflight request with 204 only when `AllowMethods` includes `OPTIONS`; otherwise the request goes on to the next handler. `middleware.DefaultConfig()` sets no origins, so set `AllowOrigins` before you use it.

## Development

This section describes how to set up a local development environment and run example applications.

### Local development environment

This section explains how to set up a local, non-containerized development workspace on your machine. It includes quick, platform-agnostic steps to clone the repository, install dependencies, and run example applications for development and testing.

#### Requirements

- go 1.27.4 or higher
- Git
- GitHub CLI (gh)
- golangci-lint (required by `scripts/go/validate.sh`) and govulncheck (the script skips the vulnerability check without it); `mise.toml` pins their versions

#### Setup

1. Clone the repository:

   ```bash
   git clone https://github.com/y-miyazaki/go-common.git
   cd go-common
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

3. Set up authentication with GitHub CLI:
   ```bash
   gh auth login
   ```

### Local development environment (devcontainer)

This section describes how to use a devcontainer in Grok Build (formerly Cursor) to create a reproducible development environment. The devcontainer provides consistent tool versions and preconfigured mounts so contributors can work with the same development setup.

#### Requirements

- [Grok Build](https://grok.com/product/download#build)
  - Dev Containers extension (install it from the Extensions view)
- Docker (choose one of the following options):
  - [Docker Desktop](https://www.docker.com/products/docker-desktop/) (recommended for Windows/macOS)
  - [Docker Engine](https://docs.docker.com/engine/) (for Linux)
  - [lima+](https://github.com/lima-vm/lima) (alternative for macOS/Linux, integrates with Docker)

#### Setup

1. Clone the repository (if not already done):

   ```bash
   git clone https://github.com/y-miyazaki/go-common.git
   cd go-common
   ```

2. Create devcontainer

   ```bash
   mkdir -p env/common/tmp/gh
   touch env/common/tmp/.gitconfig
   cp -p .vscode/settings-example.json .vscode/settings.json
   cp -p env/example/.devcontainer/cursor/devcontainer.default.json .devcontainer/devcontainer.json
   ```

   The second `cp` replaces the tracked `.devcontainer/devcontainer.json` with the Grok Build (Cursor) example; do not commit that change. Other variants (`minimal*`) are in the same directory; see [the devcontainer rules](env/example/.devcontainer/CLAUDE.md).

3. Configure .gitconfig  
   The following excerpt is a locally mounted file; update values for your name and email.

   ```bash
   cat env/common/tmp/.gitconfig
   ```

   ```gitconfig:env/common/tmp/.gitconfig
   [user]
       name = Your Name
       email = your.email@example.com
   [init]
       defaultBranch = main
   [credential]
       helper = !gh auth git-credential
   [safe]
       directory = /workspace
   ```

4. Launch devcontainer from Grok Build  
   Open the command palette with `F1` or `Ctrl+Shift+P`, then run `Dev Containers: Open folder in Container` (or `Dev containers: Reopen in Container` / `Dev Containers: Rebuild Container`).

5. Download Go modules:

   ```bash
   go mod download
   ```

6. GitHub CLI login  
   After launching the devcontainer, run the following to log in to GitHub CLI. Skip if already logged in.

   ```bash
   gh auth login
   ```

7. Run the Gin example (example/gin1):

   It needs reachable MySQL, PostgreSQL, Redis, and S3-compatible servers, which the devcontainer does not start. Set these environment variables first; it exits if a required one is empty.

   | Variable                                                                                  | Required |
   | ----------------------------------------------------------------------------------------- | -------- |
   | `MYSQL_DBNAME`, `MYSQL_USERNAME`, `MYSQL_PASSWORD`, `MYSQL_SERVER`, `MYSQL_PORT`          | yes      |
   | `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DBNAME` | yes      |
   | `S3_REGION`, `S3_ID`, `S3_SECRET`, `REDIS_ADDR`                                           | yes      |
   | `S3_ENDPOINT`, `S3_TOKEN`, `REDIS_Username`, `REDIS_Password`                             | no       |

   The `example/mysql`, `example/postgres`, and `example/s3` programs read the variables with the matching prefix.

   ```bash
   cd example/gin1
   go run ./...
   # or from repo root
   # go run ./example/gin1
   ```

8. Test the server (default port 8080):
   ```bash
   curl http://localhost:8080/healthcheck
   ```

### Commands

#### Build and Test

```bash
# Batch verification (recommended)
bash ./scripts/go/validate.sh

# Specific directory only
bash ./scripts/go/validate.sh ./example/gin1/

# Individual execution (when necessary)
go build ./...
go test ./...
go test -cover ./...
```

#### Code Quality Check

```bash
# Batch verification (recommended)
bash ./scripts/go/validate.sh

# Individual execution (when necessary)
go mod tidy
go fmt ./...
go vet ./...
golangci-lint run
govulncheck ./...
```

#### Development Support

```bash
# Module organization
go mod tidy

# Update dependencies
go get -u ./...

# Debug execution (Delve)
dlv debug ./example/gin1

# Regenerate pkg/repository/mocks (settings: .mockery.yaml)
mockery
```

## Troubleshooting

### Common Issues

- **Git push returns 403 error**  
  Check if GitHub CLI authentication is set correctly. Use `gh auth status` to verify status, and re-run `gh auth login` if necessary.
- **devcontainer startup failure**  
  `devcontainer.json` runs the lifecycle scripts in `env/common/scripts/` with `/bin/bash`. Check the container creation log for errors and `[warn]` lines, which mark failed optional steps.
- **Dependency errors**  
  Run `go mod tidy` and ensure Go version is 1.27.4 or higher.
- **Lint errors**  
  Check output of `golangci-lint run` and fix pointed locations. Refer to configuration file `.golangci.yaml`.

### Getting Help

- **Documentation**  
  Refer to this README and documentation in each directory.
- **Issues**  
  Report issues via GitHub Issues.
- **Contribution**  
  Create pull requests.

## License

This project is licensed under the Apache License 2.0. See the [LICENSE](LICENSE) file for details.

## Note

- This project is under development, so APIs or structures may change.
- Security note: Use environment variables or secret management tools for sensitive information, avoid hardcoding.
- Utilize MCP Tools for support in AWS documentation search and context management.
