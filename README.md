# AI by Hand App (Go + Fyne)
This is currently a Pet project.
Inspired in [AI By Hand](https://www.youtube.com/watch?v=1oqYLaLRsB4&list=PL0cq-CiC5QhuyQQ-Qi5Qr5e5Rbzrn7beY)
Interactive desktop workbook for math and computer science exercises built with Go and [Fyne](https://fyne.io/).
![ai_by_hand_app.png](./docs/ai_by_hand_app.png)


## Running

```bash
go run .
```

## Testing

```bash
go test ./...
```

## Project Structure

- `main.go` — Entry point that wires up registered sections.
- `internal/section/section.go` — Common `Section` interface for adding new topics.
- `internal/ui/app.go` — Main window shell with sidebar navigation.
- `internal/sections/dotproduct/` — **Section 1: Dot Product**
  - `data.go` — Exercise definitions (up to 17 exercises, vectors of length 1–3).
  - `exercise.go` — Vector validation and step-by-step multiply-accumulate logic.
  - `diagram.go` — Custom Fyne widget rendering vector `a`, vector `b`, and the `a · b` result cell with active step highlighting.
  - `view.go` — Interactive exercise UI (answer input, validation, step controls, and progress tracking).
- `internal/sections/matmul/` — **Section 2: Matrix Multiplication**
  - `data.go` — Curated exercises from `1×1` up to `3×3` (row scaling, outer/inner products, identity, non-commutativity, rectangular matrices).
  - `exercise.go` — Matrix validation, product calculation, and per-cell dot-product steps.
  - `diagram.go` — Interactive workbook diagram (`A` left, `B` top, `A · B` at intersection) with clickable cells and row/column highlighting.
  - `view.go` — Interactive exercise UI with cell-by-cell checking and step-by-step walkthrough.
- `internal/sections/linearlayer/` — **Section 3: Linear Layer**
  - `data.go` — Progressive exercises (`1→1` up to `3→3`), including `y = WX + b` with zero, positive, and negative biases.
  - `exercise.go` — Weight/bias/input validation and per-neuron `[W | b] · [X | 1]` calculation steps.
  - `diagram.go` — Combined augmented-matrix diagram (`[W | b] · [X | 1] = y`) and fully-connected neural network circle graph (`X` → `y`) with interactive selection and active-edge highlighting.
  - `view.go` — Interactive UI with per-neuron checking, auto-advance, and step-by-step walkthrough.

## Extending

- **Add more Dot Product exercises (up to 17):** edit `DefaultExercises()` in `internal/sections/dotproduct/data.go`.
- **Add a new section:** implement `section.Section` in a new package under `internal/sections/` and register it in `main.go`.
