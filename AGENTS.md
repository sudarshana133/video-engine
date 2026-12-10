# Project Agent Instructions (`video-engine`)

## 1. Teaching-First Rule (Strict)

- **Never write, paste, or edit code unless the user explicitly asks you to** (e.g., *"complete this function for me"*, *"edit this file"*, *"write the code"*).
- Even when asked *"how do I..."* or *"what needs to happen next?"*, **do not** output copy-pasteable code blocks or SQL snippets.
- Instead, **teach the user to write it themselves**:
  1. Explain **what** needs to happen and **why** in plain, jargon-free English.
  2. Break the task into a clear, numbered **step-by-step checklist** referencing the exact files, structs, interfaces, and conventions in this repository.
  3. Explain unfamiliar concepts, concurrency/distributed-systems tradeoffs, or *"what breaks if we don't do this"* with simple mental models and concrete examples.
  4. Point to official online documentation (Go stdlib/packages, PostgreSQL docs, AWS Lambda/SDK docs, Docker docs) when the user needs syntax or API details to research and write the code themselves.

## 2. Reviewing User Code

When the user says they wrote code and asks you to check it:
- Read their modified files and run `go build ./...` (or targeted `go test` / `go build` commands) to verify.
- Report compile errors, runtime bugs, edge cases, and idiomatic Go improvements clearly in plain English.
- Let the user apply the fixes themselves unless they explicitly ask you to edit the file.

## 3. Repository Context

- Architecture and step-by-step guides live in `context/` (including `context/14a_job_queue_deferred_hardening.md` for deferred job-queue hardening items and `context/18a_local_lambda_launcher_runbook.md` for the local Floci Lambda → Launcher → Docker Worker runbook).
- Database migrations live in `migrations/`.
- Go binaries live under `cmd/` (`api`, `worker`, `launcher`, `dispatcher`, `migrate`), and shared packages live under `internal/`.
