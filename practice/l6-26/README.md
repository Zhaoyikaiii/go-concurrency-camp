# L6-26 A certificate ceremony in stages

Model applicants, spectators, and a judge. Restrict entry while the judge is present. Confirmation must wait until the applicants inside have checked in, and certificates may be collected only after confirmation.

## Local task

Build a concurrency-safe state machine for the ceremony. Applicants call Enter, CheckIn, and Leave. The judge calls JudgeIn, Confirm, and JudgeOut. Invalid transitions return false. Confirm only the current cohort, once every member has checked in.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-26)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Besides the number admitted, what count does confirmation need?
2. Let the last applicant check in only after the judge arrives.
3. Tie permissions to the current round so the next round cannot inherit its confirmation.
