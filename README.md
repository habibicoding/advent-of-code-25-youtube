# Advent of Code 2025

Solutions for [Advent of Code](https://adventofcode.com/) 2025, written in **Go**.

Make sure you also check out the [Blog Posts](https://habibi-coding.com/blog/advent-of-code-2025/overview.html) and my
YouTube tutorial series: [Advent of Code 2025 in GO](https://www.youtube.com/watch?v=JmwBzal5gAc&list=PLjuEK3Ez60n05Vdklc9G9hh3WCsMH2MEd).

This repository contains my implementations for the daily puzzles, organized in a simple and practical structure for
solving, testing, and running Advent of Code challenges.

## Project Goals

- Solve Advent of Code 2025 puzzles in Go
- Keep solutions readable and easy to maintain
- Provide a consistent structure across days
- Experiment with different algorithms and data structures where useful

## Requirements

- Go 1.25+

## Project Structure

- `cmd/` — entry points and runnable commands
- `internal/` — puzzle solutions, helpers, and shared logic
- `go.mod` — Go module definition

## Usage

Run the project with:

```bash 
go run ./cmd/...
```

If the project is organized per day or per puzzle, you can run a specific command from the appropriate package inside
`cmd/`.

## Development

Common commands:

```bash 
go test ./... 

go run ./cmd/... 

go build ./...
```

## Notes

- Each puzzle solution is expected to live in its own package or file structure under `internal/`
- Supporting utilities can be shared when they help avoid duplication
- The repository is intended as a learning and problem-solving workspace, not just a final-answer archive

## License

See [`LICENSE.txt`](LICENSE.txt) for license details.