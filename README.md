# Clamshell

Clamshell is a library of Go(lang) functions for the board game <a
href="https://en.wikipedia.org/wiki/Go_(game)">Go</a>, also known as Igo
(囲碁), Baduk (바둑), Weiqi (围棋).

For more about Otrego community, check out our [community
page](https://github.com/otrego/community/).

## Code of Conduct

In Otrego, we highly value developing a positive and supportive community. If
you would like to participate in the Otrego Community, please read our [Code of
Conduct](CODE_OF_CONDUCT.md).

## Getting Started

For getting started with Clamshell (or other Otrego repositories) and the
technologies we use (Git, Go, docker, etc..), check out our [Contributing guide
on the Otrego Community
Page](https://github.com/otrego/community/blob/master/CONTRIBUTING.md).

### Building and Testing

Clamshell is a plain Go module and needs Go 1.22 or newer. To build everything
and run all the unit tests:

```shell
go build ./...
go test ./...
```

Before sending a change, please also run the checks that CI runs:

```shell
gofmt -l .        # should print nothing
go vet ./...
go test -race ./...
```

### Layout

| Path | Contents |
| --- | --- |
| `go/board` | Board state: placing stones, captures, ko |
| `go/color`, `go/point`, `go/move` | Basic types |
| `go/movetree` | Game trees and tree paths |
| `go/sgf`, `go/prop` | SGF parsing and serialization |
| `go/bbox`, `snapshot` | Cropping and flattened board snapshots |
| `go/problems` | Turning positions in a game into problems |
| `katago`, `katalyze` | KataGo analysis engine wrapper and the problem finder built on it |
| `storage` | File storage used by `katalyze` |

### Installing KataGo

Some of our tools and libraries rely on
[KataGo](https://github.com/lightvector/KataGo) for analysis.

For details about installing and running KataGo, check out our [KataGo guide at
our Community Page](https://github.com/otrego/community/blob/master/katago.md)
