---
title: shadcn for go-mx
---

# The `shadcn` package

A Go port of [shadcn/ui](https://ui.shadcn.com), built on go-mx's `html`
primitives. shadcn/ui ships React components; go-mx renders HTML on the server
with no client runtime, so this is a *port*, not a wrapper: the markup and
Tailwind classes are reproduced in Go, and behavior React delegates to Radix is
re-expressed with web-platform primitives (native `<dialog>`, the Popover API,
CSS Anchor Positioning, native form controls) plus small inline scripts only
where the platform has no equivalent.

See every component rendered live next to its Go source in the
**[component gallery](gallery/)**.

For animated components and effects on the same tokens (marquees, shimmering
buttons, text that animates in), see the
**[Magic UI port](magicui/)**, `shadcn/magicui`.

```go
import "unger.software/go-mx/shadcn"

shadcn.Button(shadcn.ButtonDefault, shadcn.SizeDefault, "Sign in")
```

This documentation follows the [Diátaxis](https://diataxis.fr) framework.

## Tutorial

New to the package? Start here.

- **[Build your first shadcn page](tutorial.html)** — from an empty module to a
  styled sign-in card served over HTTP, including the Tailwind v4 setup the
  components require.

## How-to guides

Task-oriented recipes for things you'll actually need.

- **[shadcn how-to guides](how-to.html)** — production Tailwind v4 setup,
  overriding classes, wiring htmx, confirm dialogs, button styling on links,
  translating built-in labels, and static HTML export.

## Reference

The complete component reference lives in the package README, kept next to the
code so it can't drift:

- **[shadcn package reference](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md)**
  — every component's signature, variants, and React-to-Go mapping across all
  tiers (structural, interactive, floating, modal, composite, post-restructure,
  and chat/agent UIs).
- **[`Cn`, `clsx`, `twmerge`, `cva`](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md#cn--the-class-merging-helper)**
  — the class-handling helpers the components build on.
- **[Full API on pkg.go.dev](https://pkg.go.dev/unger.software/go-mx/shadcn)**

## Explanation

Why the port works the way it does — the design rationale for replacing Radix
with web-platform primitives:

- **[AlertDialog: native `<dialog>` instead of Radix](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md#alertdialog-native-dialog-instead-of-radix)**
- **[Tier 3 floating components: Popover API + CSS Anchor Positioning](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md#tier-3-components)**
- **[CSS pseudo-element indicators on void inputs](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md#css-pseudo-element-indicators-on-void-inputs)**
- **[Why server-rendered HTML at all](../why-go-mx.html)**
