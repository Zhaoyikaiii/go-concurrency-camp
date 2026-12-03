# Exercise packs and grading

English · [Simplified Chinese](exercise-format.zh-CN.md)

## Add a Go exercise

The built-in pack uses the `go/v1` format. Give each exercise a directory such as `practice/l8-01/`, corresponding to ID `L8-01` and level 8. IDs must be unique across all packs. Add the exercise to the English and Chinese versions of the appropriate chapter under `exercises/`. Use a heading such as `### L8-01 Title` and link to the brief in the same language.

| File | Contents |
| --- | --- |
| `README.md` | Start with `# L8-01 Title` and the goal. Put the acceptance requirements under `## Local task` and three numbered hints under `## Hints`. See [the L1-01 brief](../practice/l1-01/README.md). |
| `README.zh-CN.md` | Use the same ID and a Chinese title, separated by a full-width space. Follow the goal with the local task and three numbered hints under the headings used in [the Chinese L1-01 brief](../practice/l1-01/README.zh-CN.md). |
| `exercise.go` | Starter answer defining the exercise interface. The camp copies this file to the working answer when a learner first opens it. |
| `exercise_test.go` | Required acceptance tests. They should pass for a correct implementation. |
| Other `*_test.go` files | Optional extra tests or benchmarks. Register each file individually. |

The grader copies the submitted answer, registered exercise materials, `practice/go.mod`, and registered `practice/internal/check/` helpers to a temporary directory and runs `go test`. Race mode adds `-race`. The result is associated with the exact bytes submitted. Tests can access resources available to the local user.

## Register grading material

After committing and reviewing the briefs and tests, run the following commands. Replace `<commit>` with the reviewed revision. Paths are relative to `practice/`.

```sh
python tools/update_grading.py --commit <commit> l8-01/README.md l8-01/README.zh-CN.md l8-01/exercise_test.go
go test ./internal/camp -run 'TestCatalogMatchesAllIndexedExercises|TestShippedGradingManifest'
```

List each file explicitly when changing common helpers or adding benchmarks. The script reads files from the specified Git commit and calculates SHA-256 with LF line endings. Review and commit `internal/camp/grading.sha256`, then rebuild. Running exercises and restoring revisions works offline.

## Add an exercise format

The entry point registers supported `camp.ExerciseProvider` instances with `camp.NewRegistry`. The built-in provider is `camp.GoExercises()`. Each provider implements four operations.

1. `Format` declares a versioned format ID, distinct local filenames for the brief, editable answer, and main test, and whether the format supports race detection.
2. `MatchesRoot` identifies the exercise pack. `Discover(root, language)` returns IDs, levels, titles, goals, acceptance criteria, hints, and directories in the requested language. IDs can contain letters, digits, hyphens, and underscores. The registry normalizes them to uppercase.
3. `VerifyReference` verifies and reads briefs and test materials for the tutor and read-only viewer.
4. `Prepare` takes the submitted bytes, verifies and fixes the grading inputs for this run, and returns an `Assessment`. Its `Digest` changes when the answer or grading rules change. `Run` executes those inputs, reports status, individual cases, and output, and respects context cancellation.

`Run`, `ReadResult`, SQLite revisions, and restores share the exercise definition. The plain-text provider in `internal/camp/provider_test.go` demonstrates discovery, saving results, detecting stale results, and restoring a revision.

## Maintain the training tool

| Code | Responsibility |
| --- | --- |
| `internal/tui`, `internal/cli` | Terminal UI, key bindings, and command-line entry points. |
| `internal/ide` | Open files at a line and column and prepare question drafts in supported agents. |
| `internal/camp` | Define exercise formats and grading, manage working files, and restore answers. `main.go` registers enabled formats. |
| `internal/history`, `internal/ent/schema` | Read and write answer revisions, test results, and logs in SQLite using Ent models. |
| `internal/tutor` | Assemble verified learning material and call the configured AI service. |

Run `make test` from the repository root to test the main module. Run `make check` to run both tests and `go vet ./...`. After editing the exercise bank, `make check-catalog` checks the index and grading manifest.

Run `make generate` after editing the Ent schema. This runs `go generate ./internal/ent` with Go 1.25.11, the toolchain used for the checked-in Ent v0.14.5 code. Go may download that toolchain on first use.

## Translate interface text

Add both translations to the `messages` map in `internal/i18n/messages.go`. Group dot-separated keys by feature, for example `history.kind.restore`. Application code looks up text with `i18n.Text("history.kind.restore")`. Preserve the corresponding Go format arguments when translating a message with placeholders.
