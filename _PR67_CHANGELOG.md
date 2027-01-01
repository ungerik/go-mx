<!-- ship-request: {"bump": "minor", "reason": "adds interactive OpenUI components, a handler and hx.ScriptIdiomorphFromCDN"} -->
## Unreleased (ungerik/openui-interaction)

### Added

- **Forms and buttons in `openui`.** Users can now fill in a form, change a
  calculation with a slider and send a follow-up message from an interface
  written by a language model. Try **Help me plan a team lunch** with
  `go run ./openui/cmd/example-openui`. Existing `Display()` programs work as before.
  - Use [`openui.Interactive()`](openui/README.md#forms-buttons-and-state) for
    both the model prompt and `openui.NewHandler`. The handler checks access,
    saves each answer in your `Store` and calls `OnMessage` for messages to
    the model. Use `NewMemoryStore()` for development.
  - `@Set` and `@Reset` update variables without calling the model.
    `@ToAssistant` sends a message with the form values. `@OpenUrl` requires
    approval from `Library.WithURLs`. A refused URL disables the button and
    produces a `not-allowed` problem.
  - `openui.Script()` and `openui.SwapFrames` use htmx 2 and Idiomorph to update
    the interface in place while preserving unsent edits.
  - Build custom controls with `Action`, `Field`, `Rules` and `Control`. Register
    application actions with `DefineAction` and translate validation messages
    and notices with `Labels`.
- `hx.ScriptIdiomorphFromCDN` loads Idiomorph 0.9.0 with its integrity hash.
