<!-- ship-request: {"bump": "minor", "reason": "adds interactive OpenUI components, a handler and hx.ScriptIdiomorphFromCDN"} -->
## Unreleased (ungerik/openui-interaction)

### Added

- **`openui`: forms, buttons and state.** A program of a language model can now
  be used, not only looked at: variables, inputs, forms with validation rules,
  and buttons with `@Set`, `@Reset`, `@ToAssistant` and `@OpenUrl`. Try it with
  `go run ./openui/cmd/example-openui` and the team lunch.
  - `openui.Interactive` is the `Display` library with `Button`, `Buttons`,
    `Form`, `FormControl`, `Input`, `TextArea`, `Select`, `RadioGroup`,
    `CheckBoxGroup`, `SwitchGroup`, `Slider` and `DatePicker`.
  - `openui.NewHandler` takes the clicks and inputs of all interfaces at one
    path. It keeps programs and state in a `Store` of the application
    (`NewMemoryStore` for development), asks `Authorize` whose answer it is,
    refuses requests of other sites, and hands messages for the model to
    `OnMessage`. What a button does never reaches the browser, except for the
    address of a plain link.
  - `openui.Script` and `openui.SwapFrames` update the page in place, so that the
    focus, the cursor and what the user is typing are kept. They need htmx 2 and
    Idiomorph.
  - `Define` takes the new field types `Action`, `Field`, `Rules` and `Control`
    for clickable components and inputs of your own, and `DefineAction` adds
    actions of the application that a button can run.
  - `Library.WithURLs` decides which URLs a program may open. Without it, none.
    A refused one is reported with the new problem code `not-allowed`.
  - `openui.Labels` translates the few texts the package shows by itself.
- `hx.ScriptIdiomorphFromCDN` loads Idiomorph 0.9.0 with its integrity hash.
