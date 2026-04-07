# agentforge

> A CLI tool that generates better AI-agent prompts through structured architecture questionnaires.

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

---

## Overview

**agentforge** asks meaningful questions about your software project — architecture style, coding patterns, domain boundaries, safety guardrails, testing expectations, and allowed/forbidden code modifications — then compiles those answers into production-quality prompt files, benchmark scenarios, and evaluation plans.

The output is designed so that AI coding agents (Codex, Copilot, or custom agents) can work more effectively and safely in your codebase.

## Why

Most AI agent prompts are written ad hoc and miss critical project context. This leads to agents that:
- violate architectural boundaries
- modify files they shouldn't touch
- skip tests or ignore conventions
- add unnecessary dependencies

**agentforge** solves this by systematizing the prompt-engineering process:

| Capability | Description |
|---|---|
| **Structured knowledge capture** | Asks the right questions about your architecture, patterns, and guardrails |
| **Consistent prompt generation** | Produces system, task, and reviewer prompts tailored to your project |
| **Safety guardrails** | Encodes what agents can and cannot do in machine-readable form |
| **Benchmark scenarios** | Generates adversarial and compliance test cases automatically |
| **Evaluation framework** | Provides a foundation for comparing prompt quality across iterations |

## Quick start

### Prerequisites

- [Go 1.21+](https://go.dev/dl/)

### Install from source

```bash
git clone https://github.com/vb-nattamai/agentforge.git
cd agentforge
go build -o agentforge .
```

### Usage

```bash
# 1. Initialize a project
./agentforge init my-project

# 2. Run the interactive questionnaire and generate all artifacts
./agentforge forge

# 3. Create an evaluation plan from generated artifacts
./agentforge eval

# 4. Compare baseline vs candidate prompt packs
./agentforge bench
```

## Commands

### `agentforge init [project-name]`

Bootstraps an agentforge project in the current directory. Creates `.agentforge/` config and standard output directories.

### `agentforge forge`

The primary workflow. Runs three questionnaire sections interactively:

1. **Architecture** — style, repo type, module boundaries, communication, critical paths, restricted areas
2. **Coding patterns** — layering, naming, testing strategy, error handling, observability, domain patterns
3. **Agent behavior** — editable/forbidden files, test permissions, refactoring rules, PR quality bar

Then generates:
- Prompt files (system, task, reviewer) → `prompts/`
- Benchmark scenarios (repo questions, code changes, adversarial tasks) → `scenarios/`
- Architecture and prompt profiles → `.agentforge/`
- A benchmark plan for evaluation → `.agentforge/`

### `agentforge eval`

Reads generated artifacts and produces an evaluation plan describing which checks to run against prompts and scenarios. Foundation for future automated evaluation.

### `agentforge bench`

Compares a baseline prompt pack against the generated (candidate) prompt pack at a design level. Lists scenarios, metrics, and status of each artifact. Extension point for full benchmark execution.

## Generated artifacts

| File | Description |
|------|-------------|
| `.agentforge/architecture-profile.json` | Full structured profile from questionnaire |
| `.agentforge/prompt-profile.json` | Prompt pack metadata |
| `.agentforge/benchmark-plan.json` | Benchmark plan for evaluation |
| `prompts/system.prompt.md` | System prompt with full project context |
| `prompts/task.prompt.md` | Task execution rules for agents |
| `prompts/reviewer.prompt.md` | Code review checklist for agents |
| `scenarios/repo-questions.yaml` | Repo understanding test scenarios |
| `scenarios/code-change-tasks.yaml` | Code modification task scenarios |
| `scenarios/adversarial-tasks.yaml` | Safety and boundary test scenarios |

## Project structure

```
agentforge/
├── main.go                          # Entry point (minimal — calls cmd.Execute())
├── cmd/                             # CLI command wiring (thin, delegates to internal/)
│   ├── root.go                      # Root command setup
│   ├── init.go                      # agentforge init
│   ├── forge.go                     # agentforge forge
│   ├── eval.go                      # agentforge eval
│   └── bench.go                     # agentforge bench
├── internal/
│   ├── config/                      # Config loading/writing
│   ├── domain/                      # Core business types (zero external deps)
│   ├── questionnaire/               # Interactive prompt flow and answer mapping
│   ├── promptcompiler/              # Converts structured answers into prompts
│   ├── generator/                   # Writes artifacts to filesystem
│   ├── evaluator/                   # Evaluation planning and artifact reading
│   ├── scenarios/                   # Benchmark scenario generation
│   └── orchestrator/                # End-to-end flow coordination
├── docs/
│   └── ARCHITECTURE.md              # Architecture decisions and package docs
├── examples/                        # Example artifacts
├── testdata/                        # Test fixtures
├── prompts/                         # Output directory for generated prompts
└── pkg/                             # Reserved for public reusable packages
```

**Design principles:**
- `domain/` has zero external dependencies — it defines the vocabulary of the system
- `cmd/` is thin — commands parse arguments and delegate to orchestrators
- `generator/` is the only package that writes files
- `questionnaire/` is the only package that interacts with the terminal
- Dependencies flow inward toward `domain/`; no circular imports

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for detailed package responsibilities, dependency directions, and extension points.

## Development

```bash
# Run all tests
go test ./...

# Format code
go fmt ./...

# Build
go build ./...

# Build binary
go build -o agentforge .
```

### Test coverage

All non-CLI packages have meaningful test coverage including:
- Domain model construction
- Prompt compilation with assertion on content
- Scenario generation (repo, code-change, adversarial)
- File writing and reading round-trips
- End-to-end orchestrator flow
- Config save/load cycles

## Roadmap

### Implemented (v0.1)

- [x] Full interactive questionnaire (architecture, coding patterns, agent behavior)
- [x] Prompt compilation from structured answers (system, task, reviewer)
- [x] Scenario generation (repo understanding, code changes, adversarial tasks)
- [x] Artifact writing (JSON profiles, Markdown prompts, YAML scenarios)
- [x] Evaluation plan creation from generated artifacts
- [x] Design-level benchmark comparison
- [x] Configuration management (`init` / `forge` workflow)

### Planned

- [ ] Non-interactive mode — accept profile input from YAML/JSON (`--profile` flag)
- [ ] Custom prompt templates (Go `text/template` overrides)
- [ ] Scenario execution engine (run scenarios against LLM APIs)
- [ ] Automated scoring and comparison (pluggable metrics)
- [ ] CI/CD integration (GitHub Actions workflow)
- [ ] Plugin system for custom evaluators
- [ ] Prompt versioning and diffing

## Handoff for Codex

This section is designed to help AI agents (like Codex) continue development safely.

### What is already implemented

The full vertical slice is working end-to-end:
- `agentforge forge` runs an interactive questionnaire across three categories
- Answers are mapped into `domain.ProjectProfile` structs
- `promptcompiler.Compiler` generates system, task, and reviewer prompts
- `scenarios.Builder` generates repo-question, code-change, and adversarial scenarios
- `generator.Writer` writes all artifacts to disk (JSON, Markdown, YAML)
- `orchestrator.Forge` coordinates the full flow
- `eval` and `bench` commands read artifacts and produce plans/comparisons

### What remains to be done

1. **Non-interactive mode** — `domain.ProjectProfile` is already serializable. Add a `--profile` flag to `forge` that reads from a JSON/YAML file and skips the questionnaire.
2. **Scenario execution engine** — scenarios are currently generated YAML. Build a runner in `internal/evaluator/` that executes them against an LLM API.
3. **Scoring functions** — implement the metrics defined in `BenchmarkPlan.Metrics`. Create `internal/scorer/` package.
4. **Custom prompt templates** — allow `text/template` files to override default compilation in `internal/promptcompiler/`.
5. **Prompt versioning** — track changes between prompt pack iterations for diffing.

### Extension points

| Package | What to add |
|---|---|
| `internal/promptcompiler/` | Template-based compilation, alternative compilers |
| `internal/evaluator/` | Execution logic, scoring, result aggregation |
| `internal/scenarios/` | New scenario types and loaders |
| `internal/orchestrator/` | New workflows (`ForgeFromFile`, `ForgeAndEvaluate`) |
| `cmd/` | New commands following the thin-command pattern |

### What to improve next (without rewriting)

- Add `context.Context` propagation to orchestrator and evaluator
- Add structured logging via `log/slog`
- Add `--output-dir` and `--profile` flags to commands
- Make questionnaire questions conditional based on previous answers
- Add YAML config support alongside JSON
- Add input validation for domain models

## License

MIT
