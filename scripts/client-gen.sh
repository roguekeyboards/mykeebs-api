#!/usr/bin/env bash
set -euo pipefail

# Generates a TypeScript client from api/openapi.yaml, by default into the
# gitignored ts-client/ with no version stamp. CLIENT_GEN_VERSION and
# CLIENT_GEN_OUT_DIR set the package.json version and output dir.

cd "$(dirname "${BASH_SOURCE[0]}")/.."

OUT_DIR="${CLIENT_GEN_OUT_DIR:-ts-client}"
GENERATOR_IMAGE="openapitools/openapi-generator-cli:v7.24.0"
ADDITIONAL_PROPS="npmName=@roguekeyboards/mykeebs-api-client,supportsES6=true"
if [ -n "${CLIENT_GEN_VERSION:-}" ]; then
  ADDITIONAL_PROPS="${ADDITIONAL_PROPS},npmVersion=${CLIENT_GEN_VERSION}"
fi

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"

docker run --rm \
  --user "$(id -u):$(id -g)" \
  -v "$PWD:/local" \
  "$GENERATOR_IMAGE" generate \
  -i "/local/api/openapi.yaml" \
  -g typescript-fetch \
  -o "/local/$OUT_DIR" \
  --git-user-id roguekeyboards \
  --git-repo-id mykeebs-api \
  --additional-properties="$ADDITIONAL_PROPS"

echo "Generated TypeScript client at $OUT_DIR/"
