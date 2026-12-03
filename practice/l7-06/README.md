# L7-06 A cancellable same-host crawler and offline mirror

Extend a deduplicated traversal to restrict the host, rewrite internal links, and make HTTP requests cancellable. Build a graph using a local test site and a fake parser.

## Local task

Mirror starts at an absolute URL. Its injected fetch function returns absolute links. Fetch each page on the starting host once. Return an offline adjacency list, preserving discovery order, replacing same-host links with URL paths, and dropping external links. On cancellation, propagate the context to in-flight requests and return an error. Test URLs have no query parameters.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-06)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Distinguish how often a link occurs on a page from how often its destination is fetched.
2. Claim a URL before enqueueing it. Filter links against the starting host.
3. Pass the caller's context to fetch and wait for all work you started before returning.
