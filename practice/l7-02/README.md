# L7-02 A concurrent file server

GoPL 8.2 asks for a concurrent FTP server that can change directories, list files, and transfer files. Use temporary local directories to explore per-session state.

## Local task

Each Session starts at the root. CD changes to a relative directory within the virtual filesystem. Get reads a file in that directory. Sessions can work concurrently, and operations on a closed session return an error.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-02)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Store the shared file tree separately from each session's current directory.
2. Check that the target is a directory before changing the session state.
3. Read identically named files concurrently from two sessions. Check that both the path and the closed state belong to the individual session.
