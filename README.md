# Go-Reloaded

A command-line text completion and auto-correction tool written in Go.
It reads an input text file, applies a set of formatting and transformation
rules, and writes the corrected result to an output file.

---

## Features

| Rule | Example |
|---|---|
| `(hex)` — convert hex word to decimal | `1E (hex)` → `30` |
| `(bin)` — convert binary word to decimal | `10 (bin)` → `2` |
| `(up)` — uppercase previous word | `go (up)` → `GO` |
| `(low)` — lowercase previous word | `SHOUTING (low)` → `shouting` |
| `(cap)` — capitalize previous word | `bridge (cap)` → `Bridge` |
| `(up, N)` / `(low, N)` / `(cap, N)` — apply to previous N words | `so exciting (up, 2)` → `SO EXCITING` |
| Punctuation spacing | `there ,and BAMM !!` → `there, and BAMM!!` |
| Grouped punctuation | `thinking ... You` → `thinking... You` |
| Single quotes | `' awesome '` → `'awesome'` |
| `a` → `an` before vowels and `h` | `a amazing` → `an amazing` |

---

## File Structure

```
go-reloaded/
├── goreloaded.go      # Entry point — reads input, writes output
├── process.go         # All text transformation logic
├── process_test.go    # Unit tests for every rule
├── sample.txt         # Example input file
├── go.mod
└── README.md
```

---

## Usage

```bash
go run . <input_file> <output_file>
```

**Example:**
```bash
$ go run . sample.txt result.txt
$ cat result.txt
```

---

## Run Tests

```bash
go test ./...
```

---

## Authors

- Youssef Hazem
- Ali Hesham
