<!-- ship-request: {"bump": "patch", "reason": "shadcn charts accept missing values"} -->
## Unreleased (ungerik/chart-gaps)

### Added

- shadcn `Chart` shows a gap for a missing value, written as `math.NaN()` in
  `ChartSeries.Values`, in every chart kind. The category stays on the axis,
  the styled tooltip shows "–" and the data table for screen readers an empty
  cell. A NaN failed the render before; infinities still do.

### Fixed

- Line and area charts with no categories no longer emit an empty or invalid
  SVG path.
