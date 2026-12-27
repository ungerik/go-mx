<!-- ship-request: {"bump": "minor", "reason": "adds missing values to shadcn charts"} -->
## Unreleased (ungerik/chart-gaps)

### Added

- shadcn `Chart` shows a gap for a missing value, written as `math.NaN()` in
  `ChartSeries.Values`, in every chart kind. The category stays on the axis,
  the styled tooltip shows "–" and the data table for screen readers an empty
  cell. A NaN failed the render before; infinities still do.
