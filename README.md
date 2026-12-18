# ntcharts3d - Nimble Terminal 3D Charts

<p>
    <a href="https://github.com/NimbleMarkets/ntcharts3d/actions/workflows/go.yml"><img src="https://github.com/NimbleMarkets/ntcharts3d/actions/workflows/go.yml/badge.svg" alt="Build Status"></a>
    <a href="https://github.com/NimbleMarkets/ntcharts3d/actions/workflows/pages.yml"><img src="https://github.com/NimbleMarkets/ntcharts3d/actions/workflows/pages.yml/badge.svg" alt="Deploy to GitHub Pages Status"></a>
    <a href="https://github.com/NimbleMarkets/ntcharts3d/tags"><img src="https://img.shields.io/github/tag/NimbleMarkets/ntcharts3d.svg" alt="Latest Release"></a>
    <a href="https://pkg.go.dev/github.com/NimbleMarkets/ntcharts3d?tab=doc"><img src="https://godoc.org/github.com/NimbleMarkets/ntcharts3d?status.svg" alt="GoDoc"></a>
    <a href="https://github.com/NimbleMarkets/ntcharts3d/blob/main/CODE_OF_CONDUCT.md"><img src="https://img.shields.io/badge/Contributor%20Covenant-2.1-4baaaa.svg"  alt="Code Of Conduct"></a>
</p>

3D charts for Bubble Tea terminals and booba browser applications.

<p align="center"><a href="https://nimblemarkets.github.io/ntcharts3d"/><b>Browser demos</b></a> (<a href="./examples/gallery/main.go">source</a>)<br><a href="https://nimblemarkets.github.io/ntcharts3d"/><img src="examples/gallery/demo.gif" alt="gallery demo" width="75%"/></a></p>

```go
import "github.com/NimbleMarkets/ntcharts3d"
```

One `ntcharts3d.Model` combines named scatter, surface, bar, line, vector-field, volume, or custom series
with a shared camera. Charts support orbit, pan, zoom, picking, color legends,
hover highlights, fixed axis and color ranges, plot proportions, and in-chart
axis labels with optional back-plane grids.
Rendering uses `nimbleterminal.dev/nt3d` for WebGPU, software, and wireframe.
`nimbleterminal.dev/ntpicture` owns terminal sessions, image transport, and glyph output.
The chart module remains `github.com/NimbleMarkets/ntcharts3d`.

The [volume package](volume/README.md) samples and segments scalar grids in
world coordinates. It supports oblique sections, slab projections, regional
statistics and progressive brick traversal using only the Go standard library.

[VolumeSeries](API.md#volume-series) displays a
scalar grid with chart axes, a color legend and voxel picking. Run `task volume`
for the interactive double helix. Press `m` to switch between WebGPU,
software and wireframe, or start with `task volume -- --render-mode software`.
WebGPU and software render the samples. Wireframe shows the grid box.
Use `NewVolumeSeries` or `Model.SetVolume` in a normal Go build.

Install the latest tagged release:

```sh
go get github.com/NimbleMarkets/ntcharts3d@latest
```

See the [changelog](CHANGELOG.md), [API guide](API.md),
[gallery instructions](examples/gallery/README.md),
[transport diagnostic](examples/transport/README.md), and [demo site](web/README.md).

## Run locally

```sh
bash scripts/bootstrap-deps.sh  # download published module dependencies
go test -race ./...
cd examples/gallery
go run .
# Shared memory requires a compatible local terminal:
go run . -medium shm
```

The gallery has scatter, surface, bar, textured map, vector-field, and volume tabs.
Choose **Volume** on the browser demo page or press `6` in the gallery for
the double helix. Press `m` to switch renderers.
Run `go -C examples/gallery run . -tab 4 -rotate=false` from the root to try the
map: `t` swaps imagery, `f` toggles flat/terrain, and `l` toggles lighting. Press `v` to switch legend modes,
`g` to switch Kitty/glyph output, `o` to switch projection, and `b` for grid lines. Use PNG over SSH.
Run with `-tab 5 -rotate=false` for swirling arrows and streamlines: `n` normalizes
lengths, `s` toggles streamlines, and `w` changes stroke widths.
Terrain textures use 4× anisotropic filtering by default. Try
`go -C examples/gallery run . -tab 4 -anisotropy 16` for more detail at shallow
angles, or `-anisotropy 1` for mipmapping alone.
See the gallery instructions for browser builds and all controls.

Run `go run ./examples/multichart` (or `task multichart`) for two independently
controlled charts sharing one terminal session. Without `WithTerminalSession`,
each chart creates its own session and may issue its own Kitty probe. See the
[multi-chart demo](examples/multichart/README.md) for message routing and cleanup.

## Development tasks

Install [Task](https://taskfile.dev/docs/installation), then run tasks from the
repository root. `task` builds the library and native examples into `bin/`.

| Command | Purpose |
| --- | --- |
| `task list` | List all tasks |
| `task deps` | Download dependencies for all three modules |
| `task ci` | Check formatting, modules, race tests, vet, and native/WASM builds |
| `task test-gpu` | Run hardware GPU tests without the race detector |
| `task bench` / `task fuzz` | Run chart/terminal benchmarks or fuzz targets |
| `task gallery -- -render-mode software` | Run the gallery with flags |
| `task multichart -- -render-mode software` | Run two charts sharing terminal discovery |
| `task transport -- -medium shm` | Run the transport diagnostic with flags |
| `task go-tidy` | Update module files in all three modules |
| `task build-web` | Compile both WASM examples and generate browser assets |
| `task serve-gallery` / `task serve-transport` | Serve generated browser examples |
| `task build-wasm-site` / `task serve-wasm-site` | Build and serve the Go/TinyGo demo page |
| `task clean` | Remove compiled outputs, keeping browser assets |

Builds and CI check module files without updating them.
`task build-web` generates the browser assets bundled with booba v0.15.0,
including Kitty shared-memory support. No local terminal asset overlay is needed.

GitHub Actions runs `task ci` on Linux and macOS for pushes and pull requests.
Hardware GPU tests run separately with `task test-gpu`. WASM compilation does
not verify browser rendering. A separate Pages workflow builds the gallery, multichart dashboard, and transport diagnostic with
Go and TinyGo and deploys from `main`. See the [demo site instructions](web/README.md).
The Pages gallery uses Kitty shared memory with the bundled terminal assets.

## Dependencies

The library and examples require Go 1.26.8. Dependencies resolve as published
Go modules: `ntpicture v0.3.1`, `nt3d v0.16.1`, `ntgpuimage v0.7.0`, and
`ntcanvas v0.3.1`. NTCharts is no longer a dependency.

Run `task deps` to download dependencies for all three modules.
Use `GOWORK=off task ci` to check the published pins when working with a local Go workspace.

The gallery's `ntcharts3d => ../..` replacement uses this repository directly.
All modules pin `neomantra/ultraviolet` at `9b407e825b29` for terminal rendering performance and `neomantra/wgpu` at `84bcc0aa131c`.
Both examples use `nimbleterminal.dev/booba v0.15.0` and `charm.land/bubbletea/v2 v2.4.1` directly without a Bubble Tea `replace`.
The bundled ntwebterm v0.6.3 assets support browser shared memory.

The bundled ntwebterm graphics fixes restore frame updates in Safari and
prevent grey placeholder cells while dragging. Regenerate browser assets
with `task web-assets` after changing the booba pin.

## Ownership

- ntcharts3d: series, chart frames, axes, palettes, clipping, picking, hover, and layout.
- nt3d: geometry validation, shared math and textures, GPU/software/wireframe rendering.
- ntpicture: explicit terminal sessions, encoding, placement IDs, and presentation lifecycle.
- ntcanvas: terminal wireframe surfaces through nt3d.
- ntgpuimage: GPU execution and readback through nt3d (directly in the transport diagnostic).
- booba and the browser terminal: WASM hosting and Kitty image display.

The chart uses nt3d's frame/render interfaces directly. Its custom `Renderer`,
`Frame`, picking, and camera controls remain chart APIs; `nt3d/widget` is not
embedded. This preserves data-space surface-vertex picking, bar values, and
chart viewport behavior without coupling the generic widget to chart metadata.

Use `nimbleterminal.dev/nt3d/math` (package `nt3dmath`) directly for `Vec3`,
`Mat4`, `Ray`, and `AABB`; the local `math3d` package has been removed. Chart
primitive types still forward to engine types. Use nt3d directly for
`MaxPoints`, `MaxArrows`, `MaxMeshTriangles`, and `MaxMeshIndices`; the chart
exports have been removed. Transport options now use
`nimbleterminal.dev/ntpicture`. Replace `WithKittyID` with
`WithImageIDAllocator`; share `WithTerminalSession` between charts on one
connection. Execute `Dispose()` before quitting, then `Close()` after the event
loop exits. Terminal overrides are now `NT_KITTY=supported` (or
`unsupported`) and `NT_TMUX=true` (or `false`); sessions
snapshot these variables when created. See [lifecycle details](API.md#terminal-session-and-cleanup).

Extracted from ntcharts `wgpu-shared-memory` at `2ed8872`.
MIT license; existing copyright notices are preserved.
