# desart — Design Document

## Quick Start
```bash
go build
./desart snapshot
./desart restore desart.yaml
```

## Overview

**desart** is an open-source developer environment snapshot and restore CLI tool.

Its purpose is to help developers **capture their local development environment configuration** and **recreate it on another machine** with minimal manual effort.

This tool is designed for:

* onboarding new developers
* migrating to a new machine
* recreating reproducible bug environments
* syncing work and personal machines
* maintaining environment consistency across teams

---

## Problem Statement

Developers frequently spend significant time setting up their local development environment.

Typical setup includes:

* programming language runtimes
* package managers
* development CLI tools
* editor extensions
* shell configuration
* service dependencies

This process is repetitive, error-prone, and difficult to standardize.

desart aims to solve:

> **“Recreate my exact development environment in one command.”**

---

## Goals

### Primary Goals

* Snapshot local development environment
* Export snapshot into human-readable YAML
* Restore environment on another machine
* Validate compatibility before restore
* Support plugin/provider-based extensions
* Encourage open-source community contributions

### Non-Goals (MVP)

* Secret value backup
* Full dotfile synchronization
* Container image backup
* Binary application state backup
* Cloud IDE support

---

## Core Use Cases

### 1. New Laptop Setup

```bash
desart snapshot
desart restore desart.yaml
```

---

### 2. Team Onboarding

A lead developer shares:

```bash
team-desart.yaml
```

New developers restore with:

```bash
desart restore team-desart.yaml
```

---

### 3. Reproducible Development Setup

Teams can version control environment snapshots:

```bash
.git/desart.yaml
```

---

## Technology Stack

## Language

### Go

Go is the recommended language for desart because it provides:

* cross-platform static binaries
* fast CLI performance
* easy installation
* strong ecosystem for CLI tools
* excellent open-source adoption

---

## Libraries

### CLI Framework

* **Cobra**
* **Viper**

### Serialization

* `gopkg.in/yaml.v3`

### System Execution

* `os/exec`

### Logging

* `log/slog`

---

## High-Level Architecture

```text
CLI Layer
   ↓
Command Handler
   ↓
Provider Registry
   ↓
System Inspectors
   ↓
Snapshot Serializer
```

---

## Project Structure

```text
desart/
├── cmd/
│   ├── root.go
│   ├── snapshot.go
│   ├── restore.go
│   ├── validate.go
│   └── diff.go
│
├── internal/
│   ├── snapshot/
│   ├── restore/
│   ├── registry/
│   └── providers/
│       ├── python/
│       ├── go/
│       ├── node/
│       ├── docker/
│       └── vscode/
│
├── pkg/
│   └── models/
│
├── docs/
├── examples/
├── README.md
├── CONTRIBUTING.md
└── ROADMAP.md
```

---

## Core Commands

### Snapshot

Creates a snapshot of current machine.

```bash
desart snapshot
```

Output:

```bash
desart.yaml
```

---

### Restore

Restores environment from snapshot.

```bash
desart restore desart.yaml
```

---

### Dry Run Restore

Preview planned changes.

```bash
desart restore --dry-run desart.yaml
```

---

### Validate

Checks whether the snapshot is compatible with the current machine.

```bash
desart validate desart.yaml
```

---

### Diff

Compares two snapshots.

```bash
desart diff old.yaml new.yaml
```

Example output:

```text
+ python 3.12
- node 18
+ docker
```

---

## Snapshot File Format

YAML is used for readability and version control friendliness.

Example:

```yaml
version: 1

system:
  os: linux
  shell: zsh

languages:
  python:
    version: "3.12.2"
    package_manager: pip
    packages:
      - poetry
      - pipenv

  go:
    version: "1.24"

tools:
  - docker
  - kubectl
  - terraform
  - git

editor:
  vscode:
    extensions:
      - ms-python.python
      - golang.go

env:
  files:
    - .env.example
```

---

## Provider-Based Design

desart follows a plugin/provider architecture.

Each environment component is implemented as a provider.

This makes it easy for open-source contributors to extend.

---

## Provider Interface

```go
type Provider interface {
    Name() string
    Snapshot() (any, error)
    Restore(config any) error
    Validate(config any) error
}
```

---

## Initial Providers (MVP)

### Runtime Providers

* Python
* Go
* Node.js

---

### Tool Providers

* Docker
* Git
* kubectl

---

### Editor Providers

* VS Code extensions

---

## Detection Strategy

Providers use native system commands.

### Python

```bash
python --version
pip list
```

---

### Go

```bash
go version
```

---

### VS Code

```bash
code --list-extensions
```

---

### Docker

```bash
docker --version
```

---

## Restore Strategy

Restore must always be safe and predictable.

### Step 1: Plan

```bash
desart restore --dry-run
```

Example:

```text
Will install:
- Go 1.24
- Docker
- VS Code extension: golang.go
```

---

### Step 2: Apply

```bash
desart restore --apply
```

---

## Cross-Platform Support

### Phase 1

* Linux
* macOS

---

### Phase 2

* Windows
* PowerShell
* winget
* Chocolatey

---

## Security Design

desart must **never snapshot sensitive values**.

### Allowed

```yaml
env:
  files:
    - .env.example
```

---

### Not Allowed

```yaml
password: abc123
api_key: xyz
```

Secrets should never be stored.

Only metadata or file references.

---

## Open Source Contribution Model

This project should be easy for contributors.

Recommended labels:

* `good-first-issue`
* `help-wanted`
* `provider-request`
* `bug`
* `feature`

---

## Suggested Contribution Areas

* Java provider
* Rust provider
* JetBrains plugin provider
* tmux provider
* shell aliases provider
* dotfiles integration

---

## MVP Milestone Plan

### Milestone 1

CLI skeleton

* cobra
* root commands
* YAML output

---

### Milestone 2

Snapshot providers

* Python
* Go
* Docker
* VS Code

---

### Milestone 3

Restore engine

* dry-run
* apply
* validation

---

### Milestone 4

Diff engine

* snapshot comparison
* change reports

---

## Long-Term Vision

desart can evolve into:

> **Developer workstation as code**

Potential roadmap:

* team templates
* GitHub Action integration
* onboarding packs
* cloud VM restore
* devcontainer support
* dotfile sync
* plugin marketplace

---

## Success Metrics

* GitHub stars
* external contributors
* provider plugins added
* active downloads
* adoption in team onboarding

---

## Proposed Tagline

> **Snapshot your dev setup. Restore anywhere.**
