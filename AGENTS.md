# advent-of-code-2026

## Layout

- One directory per day, named `day-NN` (zero-padded).
- Each day is fully self-contained, with its own `go.mod` (module name matches the directory, e.g. `day-01`). There is no root module. Copy-pasting code between days is fine.
- The language may change partway through the year, so don't assume Go for later days.
- Each day has a minimal `README.md`: a link to the puzzle and how to run it.

## Commits

- Prefix commit messages with `day <nn>: ` (zero-padded), e.g. `day 01: add input parsing`.

## Notes

- `NOTES.md` in the day's directory is where I distill the puzzle into the important bits, sketch diagrams, etc. It is gitignored. Never commit it.

## Puzzle input and text

- AoC asks that puzzle text and personal puzzle inputs not be redistributed. This repo is public.
- Puzzle input is personal to my AoC account. Save it as `input.txt` in the day's directory. It is gitignored. Never commit it.
- Verbatim puzzle text goes in `PUZZLE.md` in the day's directory, copied from `https://adventofcode.com/2026/day/N`. It is gitignored. Never commit it.
