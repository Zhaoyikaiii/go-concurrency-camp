# L3-03 Overlap production and consumption

Split serial message retrieval and processing into stages so the consumer can start while the producer fetches the next message.

## Local task

Process passes each get(i) result to consume. One producer retrieves n items sequentially and one consumer processes them in order. The two stages can overlap.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-03)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Must you fetch every item before processing the first?
2. Make the second retrieval wait for the first consumption.
3. Closing the channel tells the consumer stage there are no more inputs.
