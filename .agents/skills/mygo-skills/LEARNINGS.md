# Maintenance facts

- Use `ui.Watch` with a comparable key for the preferences a theme actually consumes. Publishing a new `*ui.Theme` also invalidates readers of `Context.Theme()`.
- Use `Tester.AccessByRole` to check the control's accessible name and role together with its state. A plain button with `Checked` is not a toggle button.
- `Tester.Image()` renders the last frame on the CPU. Acquire it once per frame and sample its pixels, including a frame before a transition settles.
