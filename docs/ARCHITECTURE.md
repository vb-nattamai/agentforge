# Architecture

This document describes the architecture of agentforge, the design decisions behind it, and where to extend the project.

## Package responsibilities

### `cmd/`

CLI command wiring only. Each file defines one cobra command, parses arguments, and delegates to orchestrators or services in `internal/`. Commands do not contain business logic.

### `internal/domain/`

Core business types: `ProjectProfile`, `ArchitectureProfile`, `CodingProfile`, `AgentBehavior`, `PromptArtifact`, `PromptPack`, `ScenarioArtifact`, `BenchmarkPlan`, `EvaluationPlan`.

This package has **zero dependencies** on CLI frameworks, filesystem, or external libraries. It defines the vocabulary of the system.

### `internal/questionnaire/`

Handles interactive terminal prompts using the Survey library. Maps raw user answers into `domain.ProjectProfile`. This is the only package that depends on a terminal interaction library.

### `internal/promptcompiler/`

Converts a `domain.ProjectProfile` into a `domain.PromptPack`. Contains the logic for generating system, task, and reviewer prompts. Pure function of inputs → outputs with no I/O.

### `internal/scenarios/`

Generates `domain.ScenarioArtifact` slices from a `domain.ProjectProfile`. Produces repo understanding, code change, and adversarial task scenarios. Pure function with no I/O.

### `internal/generator/`

Handles all filesystem writes. Takes domain artifacts and writes them to disk as JSON, YAML, or Markdown files. This is the **only package that writes files**.

### `internal/evaluator/`

Reads previously generated artifacts from disk and creates evaluation plans. Foundation for future automated evaluation and scoring.

### `internal/orchestrator/`

Coordinates multi-step workflows. The `Forge` function orchestrates: compile prompts → build scenarios → write all artifacts. Depends on promptcompiler, scenarios, and generator.

### `internal/config/`

Config file loading and saving. Manages `.agentforge/agentforge.json`.

## Dependency direction

```
cmd/
 └── orchestrator/
      ├── promptcompiler/  → domain/
      ├── scenarios/       → domain/
      └── generator/       → domain/

cmd/
 └── evaluator/           → domain/, generator/
 └── questionnaire/       → domain/
 └── config/
```

Dependencies flow **inward toward domain**. Domain depends on nothing. CLI depends on everything but contains no logic. Orchestrator coordinates middle-layer packages.

There are no circular dependencies. Each package has a single clear responsibility.

## Why this structure

1. **Domain isolation** — business types are independent of infrastructure, making them easy to test and reuse.
2. **Thin CLI layer** — cobra commands are trivially readable; all logic lives in testable packages.
3. **Single responsibility** — each package does one thing. Prompt compilation doesn't write files. The generator doesn't compile prompts. The questionnaire doesn't know about files.
4. **Testability** — promptcompiler, scenarios, and orchestrator work with in-memory data structures and temp directories. No mocks needed for core logic.
5. **Extension without rewrite** — new prompt templates, scenario types, or evaluation strategies can be added without changing existing packages.

## Extension points

### Adding new prompt formats

Add a new compiler in `internal/promptcompiler/` that implements different formatting logic. The `Compiler` struct can be extended or a new struct can be created alongside it.

### Adding scenario types

Add new builder methods in `internal/scenarios/builder.go` or create additional builders for specialized scenario categories.

### Implementing automated evaluation

Add execution logic in `internal/evaluator/`. The `Planner` reads existing plans; add an `Executor` that runs scenarios against an LLM API and collects results.

### Adding scoring and metrics

Create `internal/scorer/` to implement the metrics defined in `BenchmarkPlan.Metrics`. The bench command can then call the scorer after execution.

### Non-interactive mode

The `internal/orchestrator.Forge` function already accepts a `*domain.ProjectProfile` — it doesn't care where the profile came from. To support non-interactive mode:
1. Add a YAML/JSON profile loader in `internal/config/`
2. Add a `--profile` flag to the forge command
3. Skip the questionnaire when a profile file is provided

### Custom prompt templates

Allow users to provide Go `text/template` files that override default compilation. Load templates in `internal/promptcompiler/` and fall back to built-in logic.

## Handoff for Codex

### Already implemented

- Full questionnaire flow (architecture, coding patterns, agent behavior)
- Prompt compilation (system, task, reviewer prompts)
- Scenario generation (repo questions, code changes, adversarial tasks)
- Artifact writing (JSON profiles, Markdown prompts, YAML scenarios)
- Evaluation plan creation
- Design-level benchmark comparison
- Project configuration

### Remaining work

1. **Non-interactive mode** — load `ProjectProfile` from file; orchestrator already supports it
2. **Scenario execution** — run scenarios against LLM APIs; add to `internal/evaluator/`
3. **Scoring** — implement metrics; create `internal/scorer/`
4. **Custom templates** — template-based prompt compilation in `internal/promptcompiler/`
5. **CI integration** — GitHub Actions workflow for automated forge + eval
6. **Prompt versioning** — track diffs between prompt pack iterations

### What should be improved next

- Propagate `context.Context` through orchestrator and evaluator
- Add structured logging via `log/slog`
- Add `--output-dir` and `--profile` flags
- Make questionnaire questions conditional based on previous answers
- Add validation for domain models (e.g., ensure project name is non-empty)
