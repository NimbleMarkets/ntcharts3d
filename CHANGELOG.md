# `ntcharts3d` CHANGELOG

Notable changes to [`ntcharts3d`](https://github.com/NimbleMarkets/ntcharts3d) are recorded here. Versions follow Semantic
Versioning; the API may change during the v0.x series.

## [0.6.1] - 2026-12-18

- Update the library and gallery to NT3D v0.16.1, which fixes a GPU panic
  when updating labels in bricked volumes. The library and both examples
  now use Bubble Tea v2.4.1.
- Open the double helix volume demo in gallery tab 6 from the browser's
  Volume link. Press `m` to switch renderers.
- Update both browser examples to Booba v0.15.0 with ntwebterm v0.6.3
  for more reliable startup and faster mouse tracking.
  Back up any custom files in `web/ghostty-web/` before running
  `task web-assets`. Booba now removes that legacy directory.

## [0.6.0] - 2026-12-16

- Add `VolumeSeries`, `NewVolumeSeries` and `Model.SetVolume` with NT3D v0.16.0.
  Normal builds include volume rendering, chart palettes and voxel picking.
  Plot scaling stays separate from the camera so projected positions match
  picks in perspective and orthographic views.
- Run `task volume -- --render-mode gpu` for the double helix. Press `m` to
  cycle WebGPU, software and wireframe. Wireframe shows the grid box.
  The optional `KeyMap.CycleRenderer` is unbound outside the demo by default.
- Segment scalar fields with thresholds, seed growth, spherical brushes,
  mask smoothing, connected components and nearest-neighbour label resampling.
- Sample scalar fields in world coordinates with the [volume package](volume/README.md).
  Read points, patches, orthogonal and oblique sections, or slabs. Measure
  gradients, percentiles, box statistics and radial profiles. Traverse bricks
  back to front for parallel projections.
- Fit a rigid transform to three landmarks and check each residual against
  the requested tolerance. Brick boundaries stay fixed as the view rotates.
- Use keyed literals for `Frame`, `Geometry`, `KeyMap`, `PickMsg` and `HoverMsg`
  after their field additions. Preview users can remove the volume build tag
  and sibling workspace. Registration JSON now uses unit-neutral `from`, `to`
  and `tolerance` keys. Section indices include hollow sections.

## [0.5.0] - 2026-12-15

Mouse drags now follow the pointer on both axes, wheel zoom and camera distance
limits are configurable, and close orthographic views no longer clip the scene.
The library now uses **nt3d v0.15.0**, **ntpicture v0.3.1**, **ntcanvas v0.3.1**,
**ntgpuimage v0.7.0**, and **Bubble Tea v2.3.0**. The browser demos build with
Go 1.26.8 and TinyGo 0.45.0 using **Booba v0.14.0** without a Bubble Tea
`replace`.

- **Behavior change: a horizontal drag now turns the scene with the pointer.**
  Dragging right used to move the camera right, so the scene slid left under
  the pointer. It now lowers the azimuth by 2° a column, matching the vertical
  drag, shift-drag pan, and `nt3d/widget` in `nt3d v0.15.0`. The orbit keys and
  `Orbit` are unchanged: they move the camera.
- Set the wheel's zoom step and the camera's distance limits with
  `WithInteraction` or `SetInteraction`. `Interaction{}` keeps the defaults: a
  step of 0.9 and distances from 0.15 to 100. The limits also apply to the zoom
  keys, `Zoom`, and `SetCamera`.
- Fixed: zooming in on an orthographic view no longer clips the scene. The
  camera's distance used to place the eye and its near plane as well as set the
  scale, so geometry facing the camera was cut away below a distance of about
  its own radius. Orthographic pictures at a distance of 1.75 or more, with the
  target at the origin, are byte-identical to before. Nearer than that, where
  the old camera could clip, lit surfaces can differ by one step in a color
  channel.
- Fixed: preserve unrelated series errors during `SetCamera`, ignore non-positive
  or non-finite `Zoom` factors, clear hover state on `Orbit` and `Zoom`, trim
  leading spaces when wrapping hover labels, and discard cached wireframe frames
  when dimensions change.
- Fixed: clip screen-space axis strokes in `float64` within viewport bounds,
  sanitize degenerate aspect ratios in `Camera.Matrix`, and keep shift-drag
  panning within representable camera targets.
- Browser demos now show a restart message after Bubble Tea exits across both Go
  and TinyGo runtimes and build with TinyGo 0.45.0 (`cmd/wasm-build` enforces
  TinyGo 0.45.0 or newer).
- Update to `nt3d v0.15.0`, `ntpicture v0.3.1`, `ntcanvas v0.3.1`,
  `ntgpuimage v0.7.0`, `charm.land/bubbletea/v2 v2.3.0`, and
  `golang.org/x/image v0.49.0`. Both browser examples use
  `nimbleterminal.dev/booba v0.14.0` without a Bubble Tea `replace`, and all
  modules pin `neomantra/ultraviolet` (`9b407e825b29`) for terminal rendering
  performance alongside `neomantra/wgpu` (`84bcc0aa131c`).

## [0.4.0] - 2026-11-27

Embedding a 3D chart in a Bubble Tea app is easier in v0.4.0. A parent can show
details for the hovered datum, reclaim the title and footer rows, and decide
which keys control the camera. The library now uses **nt3d v0.14.0**. The
gallery, two-chart dashboard, and transport diagnostic each run in the browser
with Go or TinyGo, using Booba v0.13.0 and its bundled ntwebterm v0.6.0.
[Try the demos](https://nimblemarkets.github.io/ntcharts3d/).

<details>
<summary>Embedding and interaction</summary>

- Handle `HoverMsg` when the hovered datum changes or clears. Use `ModelID`
  to route events in a dashboard, or call `Hover()` to read the current pick.
- Format a hover label with `Emphasis.Format`. Set `MaxWidth` and `MaxLines`
  to wrap it across up to four lines.
- Use `WithChrome` or `SetChrome` to give the title or footer row back to the
  plot. Read their full text with `Title()` and `Footer()` for use elsewhere.
- Rebind or disable keyboard actions with `KeyMap`. Call `Orbit` and `Zoom`
  to drive the camera from the parent.

</details>

<details>
<summary>Upgrading from v0.3.6</summary>

- Chart cameras still use `Alpha` and `Beta` in degrees. Custom renderers
  receive `Frame.Geometry` in series order, materials still use `Unlit`, and
  the chart retains its field of view and clipping distances.
- Use keyed literals for `Emphasis` and `EmphasisFrame`, which gained fields.
  The formatter is a function, so code using `==` on `Emphasis` or using it
  as a map key must use the relevant settings as its comparison or key.
- `SetCamera` rejects an unrepresentable placement. `SetSeriesTexture` rejects
  engine data maps supplied as color textures. Both preserve the previous value
  and report the error through `Model.Err()`.
- The `Texture` alias gains `NRGBAAt(x, y)` and `Sample(uv, repeat)`.
  `Palette.At` returns the first stop of a nonempty palette for NaN input.

| If you use | Use in v0.4.0 |
| --- | --- |
| Engine constant `nt3d.MaxVectors` | `nt3d.MaxArrows` (same 100,000-arrow limit) |
| Kitty override `NTPICTURE_KITTY` | `NT_KITTY` |
| tmux override `NTPICTURE_TMUX_PASSTHROUGH` | `NT_TMUX` |

</details>

## [0.3.6] - 2026-11-04

- Prevent continuous camera motion from starving presentation. Display completed
  camera frames while coalescing the latest pose; reject frames invalidated by
  scene, raster geometry, or renderer changes.
- Restore wgpu v0.34.5 and naga v0.20.4 to avoid Metal pipeline creation failures
  and unintended software fallback.

## [0.3.5] - 2026-11-04

- Update to `nt3d v0.8.1`, `ntpicture v0.1.5`, and `ntcanvas v0.1.4`.
- Migrate both examples and their asset tools from `github.com/NimbleMarkets/go-booba`
  to `nimbleterminal.dev/booba v0.12.1`, with its matching Bubble Tea WASM fork.
- Update Go GPU dependencies to `goffi v0.6.8`, `gputypes v0.8.2`,
  `naga v0.21.2`, and `wgpu v0.34.7`. Refresh dependency documentation.
- No public API changes.

## [0.3.4] - 2026-10-30

- Update to `nt3d v0.8.0`, `ntpicture v0.1.4`, `ntgpuimage v0.6.0`, and
  `ntcanvas v0.1.3`. The examples use `go-booba v0.10.7`.
- Update indirect dependencies to `naga v0.20.4` and `terminfo v1.3.0`.
  Preserve the examples' pinned Bubble Tea fork for browser builds.
- Refresh dependency documentation. No public API changes.

## [0.3.3] - 2026-10-28

- Update to `nt3d v0.7.0`, `ntgpuimage v0.5.0`, `ntpicture v0.1.2`, and
  `ntcanvas v0.1.2`. The examples use `go-booba v0.10.5`.
- Update Bubble Tea to v2.1.1 and ultraviolet to its latest revision. Preserve
  the examples' pinned Bubble Tea fork for browser builds.
- Build the demo site with TinyGo 0.44.0. Local browser measurements show
  modestly higher throughput, smaller WASM output, and substantially lower
  retained JS buffer memory with Boehm GC. No public API changes.

## [0.3.2] - 2026-10-19

- Update to `nt3d v0.3.1`, `ntpicture v0.1.1`, `ntgpuimage v0.4.0`, and
  `ntcanvas v0.1.1`. The examples use `go-booba v0.10.3`.
- Retain a dedicated software renderer across chart frames and snapshots instead
  of constructing one per render. With `nt3d v0.3.1` depth storage is reused, so a
  steady 640×320 software render avoids an 819,200-byte allocation per frame.
- `Close` now releases both the GPU and software renderers, is idempotent, and
  rejects queued software jobs after it runs. No public API changes.

## [0.3.1] - 2026-10-18

- Avoid per-pixel allocations when validating opaque RGBA and NRGBA textures.
  Update to `nt3d v0.2.0` for direct pixel copying into texture storage.
- Preserve opacity validation, cropped image bounds and stride, and independent
  texture ownership. No public API changes.

## [0.3.0]

- Use `nt3d v0.1.0` for rendering and `ntpicture v0.1.0` for terminal images.
  Dependencies now install as published Go modules. Requires Go 1.26.8.
- Add mipmaps and anisotropic texture filtering in GPU and software rendering.
  Filtering defaults to 4× and is configurable with `WithAnisotropy` and `SetAnisotropy`.
- Improve automatic Kitty/glyph switching, frame sizing, and cleanup on resize
  and shutdown. Add a multi-chart example with a shared terminal session.
- Preserve all surface triangles in software rendering and fix plot transforms
  for very large constant axis values.
- Update browser examples to go-booba v0.9.2, fixing Safari animation and grey
  placeholders during dragging.

### Breaking changes

- Replace `math3d` imports with `nimbleterminal.dev/nt3d/math`.
- Use `MaxPoints`, `MaxVectors`, `MaxMeshTriangles`, and `MaxMeshIndices` from
  `nimbleterminal.dev/nt3d` instead of this package.
- Replace `WithKittyID` with `WithImageIDAllocator`. Use `WithTerminalSession`
  to share terminal discovery, `PictureStatus` to inspect presentation, and
  execute `Dispose` before quitting to clean up terminal images.
- Rename terminal overrides to `NTPICTURE_KITTY` and `NTPICTURE_TMUX_PASSTHROUGH`.
- Custom renderers must return the exact requested frame dimensions.

## [0.2.2] - 2026-10-12

- Encode direct Kitty frames as zlib-compressed pixels by default, avoiding
  PNG filter work during camera movement. `WithKittyFormat` selects PNG or raw
  pixels when needed; shared-memory transport is unchanged.

- The demo site builds with TinyGo 0.43.0, which fixes garbage-collection
  roots lost across loop phis and aggregate escapes.

## [0.2.1] - 2026-10-01

- Add `Model.SetBackground` and `Model.Background` to change a chart's background color after creation.

## [0.2.0] - 2026-09-30

### Added

- `Model.Snapshot` draws the chart into an image of a chosen size without a
  terminal, on the GPU with a software fallback, and reports which drew it.
  Software snapshots draw every primitive rather than a sample.

### Changed

- Software frames for Kitty output are drawn at the plot's full size, no longer
  at 320×200 and enlarged. They are reduced while frames are slow, and only at
  their smallest do slow frames count toward the switch to wireframe.
- Custom meshes may have `MaxMeshTriangles` (932,067) faces per series, up from
  524,288, and as many vertices as indices, up from 262,144. A mesh that gives
  each face its own vertices, for flat shading, was held to 87,381 faces. The
  new limit is what WebGPU's guaranteed storage buffer binding holds.

## [0.1.0] - 2026-09-29

Initial release of Z-up 3D charts for Bubble Tea terminals and go-booba browser
applications.

### Added

- Named scatter, regular-grid surface, bar, line, and vector-field series in a
  shared scene, with custom geometry and renderer interfaces.
- WebGPU rendering with cached geometry and instanced points, bars, and arrows;
  software rasterization and terminal wireframe fallbacks.
- Orbit, pan, zoom, orthographic/perspective projection, idle rotation, picking,
  hover highlights, and labels.
- Numeric and categorical axes, fixed plot bounds with geometry clipping, plot
  proportions, back-plane grids, palettes, shared/fixed color domains, and image
  or text color legends.
- Textured terrain and flat surfaces with automatic north-up UVs, custom mesh
  UVs, immutable image snapshots, optional lighting, and bilinear sampling.
  `SetSeriesTexture` replaces imagery independently of geometry uploads.
- Configurable pixel-width lines and camera-facing arrowheads. `SetVectorField`
  supports magnitude coloring and normalized lengths; lines and arrows support
  clipping and picking.
- Kitty graphics, native/browser shared-memory transport, and glyph output
  through ntcharts and go-booba.
- Native and browser gallery scenes for scatter, Perlin surfaces, bars, textured
  maps, and a swirling vector field with analytic streamlines; a transport
  diagnostic; and a Go/TinyGo comparison demo site.
- Unit, race, and hardware GPU tests, Task-based development checks, and GitHub
  Actions workflows for Linux/macOS validation and demo deployment.

### Release notes

- The library requires Go 1.26.0 or newer; the examples require Go 1.26.8.
- Textures are opaque-only and have no mipmaps. Filtering and lighting operate
  on sRGB-encoded channel values without linear-light conversion.
- Lines are independent butt-capped segments without polyline joins. Arrows are
  screen-facing glyphs rather than cylinder/cone meshes.
- Large scenes may be subsampled in fallback modes. See the
  [API limits](API.md#limits-and-fallback) for details.

[0.6.1]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.3.6...v0.4.0
[0.3.6]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/NimbleMarkets/ntcharts3d/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/NimbleMarkets/ntcharts3d/releases/tag/v0.2.2
[0.2.1]: https://github.com/NimbleMarkets/ntcharts3d/releases/tag/v0.2.1
[0.2.0]: https://github.com/NimbleMarkets/ntcharts3d/releases/tag/v0.2.0
[0.1.0]: https://github.com/NimbleMarkets/ntcharts3d/releases/tag/v0.1.0
