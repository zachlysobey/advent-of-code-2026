# advent-of-code-2026

## Layout

- One directory per day, named `day-NN` (zero-padded).
- Each day is fully self-contained, with its own `go.mod` (module name matches the directory, e.g. `day-01`). There is no root module. Copy-pasting code between days is fine.
- The language may change partway through the year, so don't assume Go for later days.
- Each day has a minimal `README.md`: a link to the puzzle and how to run it.

## Who writes the code

**I write the solutions. Claude does not.** This is a puzzle-solving hobby, and the solving is the point.

- Starting a new day means scaffolding only: `go.mod`, `README.md`, `PUZZLE.md`, `input.txt`, and a `main.go` that is just hello world (see the "Scaffold day 1" commit).
- Don't write solution code, run a solution, or report a puzzle answer unless I explicitly ask.
- Don't pre-emptively "verify" with a throwaway solver either; that's solving it.
- Helping with `NOTES.md` is fine when I ask (distilling the puzzle, tables, diagrams). Discussing approaches is fine when I raise them. Offer, don't act.
- If it's unclear whether I want help with code, ask.

## Commits

- Prefix commit messages with `day <nn>: ` (zero-padded), e.g. `day 01: add input parsing`.

## Notes

- `NOTES.md` in the day's directory is where I distill the puzzle into the important bits, sketch diagrams, etc. It is gitignored. Never commit it.

## Puzzle input and text

- AoC asks that puzzle text and personal puzzle inputs not be redistributed. This repo is public.
- Puzzle input is personal to my AoC account. Save it as `input.txt` in the day's directory. It is gitignored. Never commit it.
- Verbatim puzzle text goes in `PUZZLE.md` in the day's directory, copied from `https://adventofcode.com/2026/day/N`. It is gitignored. Never commit it.
