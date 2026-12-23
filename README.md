# BatDB

A lightweight key-value database written from scratch in Go.

## About

BatDB is a personal project built as part of the
[Boot.dev](https://www.boot.dev/) backend development course.

Huge shoutout to Boot.dev, btw, for creating quality educational
content in a world full of AI slop. And no, I wasn't paid to say that.

> The name BatDB was inspired by a joke I heard from
> [ThePrimeagen](https://www.youtube.com/@ThePrimeagen)
> about the first commit being parentless.
> Since this is my first project, it's parentless too.
> Just like Batman. Maybe i killed the joke by explaining, well.

The goal is to gain a deeper understanding of database internals
by building a key-value database from scratch, using only the Go
standard library.

The project explores data structures, serialization, file systems,
indexing and performance optimization.

| Operation | Description                        |
| --------- | ---------------------------------- |
| Set       | Store or overwrite a key-value pair |
| Get       | Retrieve a value by key            |
| Delete    | Remove a key-value pair            |
| Exists    | Check whether a key exists         |
| Count     | Return the total number of keys    |

## Getting Started

### Prerequisites

- Go

Developed and tested with `go1.27.5-X:nodwarf5` on Linux (amd64).
I use Arch, btw.

Compatibility with earlier Go versions has not been verified.

### Clone the repository

```bash
git clone https://github.com/rasmusskriver/Personal-Project-1.git
cd Personal-Project-1
```

### Run tests

```bash
go test ./...
```

## Roadmap and Status

BatDB is currently in early development.

The high-level plan for the project, in order:

|  #  | Step                     | Status |
| :-: | ------------------------ | :----: |
|  1  | In-memory storage engine |   ✅   |
|  2  | Command-line interface   |   ❌   |
|  3  | Persistent storage       |   ❌   |
|  4  | Performance optimization |   ❌   |
|  5  | Concurrency support      |   ❌   |
|  6  | Crash recovery           |   ❌   |
|  7  | Network access           |   ❌   |
