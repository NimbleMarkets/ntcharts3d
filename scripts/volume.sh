#!/usr/bin/env bash
# Test the experimental renderer without changing the published module pins.
set -euo pipefail
cd "$(dirname "$0")/.."
engine=${NT3D_DIR:-../nt3d}
if [[ -z ${NT3D_DIR:-} && ! -f $engine/volume.go ]]; then
    engine=../nt3d/.claude/worktrees/volumes
fi
if [[ ! -f $engine/volume_pick.go ]]; then
    echo 'Set NT3D_DIR to the nt3d volumes checkout.' >&2
    exit 1
fi
scratch=$(mktemp -d)
trap 'rm -f "$scratch/go.work" "$scratch/go.work.sum"; rmdir "$scratch"' EXIT
export GOWORK="$scratch/go.work"
root=$PWD
engine=$(cd "$engine" && pwd)
(cd "$scratch" && go work init "$root" "$engine")
case ${1:-demo} in
    demo) go run -tags nt3dvolumes,webgpu ./examples/volume "${@:2}" ;;
    test) go test -tags nt3dvolumes -race ./... ;;
    gpu) go test -tags nt3dvolumes,webgpu -count=1 -run '^TestGPUVolumeSeries$' . ;;
    *) echo 'Usage: bash scripts/volume.sh [demo [--png] | test | gpu]' >&2; exit 2 ;;
esac
