#!/usr/bin/env bash
set -euo pipefail

SOURCE_DIR="${SOURCE_DIR:-$(pwd)}"
DOCKERFILE_PATH="${SOURCE_DIR}/Dockerfile"
IMAGE_NAME="${IMAGE_NAME:-gputemps-builder:local}"
BINARY_IN_IMAGE="${BINARY_IN_IMAGE:-}"
OUTPUT_PATH="${1:-$(pwd)/bin/gputemps}"

if ! command -v docker >/dev/null 2>&1; then
  echo "Missing required command: docker" >&2
  exit 1
fi

if [[ ! -f "${DOCKERFILE_PATH}" ]]; then
  echo "Dockerfile not found: ${DOCKERFILE_PATH}" >&2
  exit 1
fi

container_id=""
cleanup() {
  if [[ -n "${container_id}" ]]; then
    docker rm -f "${container_id}" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

echo "Building image ${IMAGE_NAME} using ${DOCKERFILE_PATH}..."
docker build -t "${IMAGE_NAME}" -f "${DOCKERFILE_PATH}" "${SOURCE_DIR}"

mkdir -p "$(dirname "${OUTPUT_PATH}")"
container_id="$(docker create "${IMAGE_NAME}")"

if [[ -n "${BINARY_IN_IMAGE}" ]]; then
  docker cp "${container_id}:${BINARY_IN_IMAGE}" "${OUTPUT_PATH}"
else
  copied=0
  for candidate in /gputemps /usr/local/bin/gputemps /usr/local/bin/gpustat-exporter; do
    if docker cp "${container_id}:${candidate}" "${OUTPUT_PATH}" >/dev/null 2>&1; then
      BINARY_IN_IMAGE="${candidate}"
      copied=1
      break
    fi
  done
  if [[ "${copied}" -ne 1 ]]; then
    echo "Could not locate binary in container." >&2
    echo "Set BINARY_IN_IMAGE to the correct path, for example:" >&2
    echo "  BINARY_IN_IMAGE=/usr/local/bin/gpustat-exporter" >&2
    exit 1
  fi
fi

docker rm -f "${container_id}" >/dev/null 2>&1 || true
container_id=""
chmod +x "${OUTPUT_PATH}"

echo "Binary exported from ${BINARY_IN_IMAGE} to ${OUTPUT_PATH}"
