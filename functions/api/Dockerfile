# Cross-compiles, so building for another architecture needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build
ARG TARGETARCH
RUN apt-get update && apt-get install -y --no-install-recommends git && rm -rf /var/lib/apt/lists/*
WORKDIR /src
# Build context is the repo root, .git included.
COPY . .
# The version comes from git because SAM's DockerBuildArgs only takes literals.
# Cache mounts keep hundreds of MB of Go caches out of each image.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo dev) \
    && CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -ldflags "-X main.Version=${VERSION}" -o /bootstrap ./functions/api

FROM public.ecr.aws/lambda/provided:al2023
COPY --from=public.ecr.aws/awsguru/aws-lambda-adapter:1.1.0 /lambda-adapter /opt/extensions/lambda-adapter
COPY --from=build /bootstrap /var/task/bootstrap
ENTRYPOINT ["/var/task/bootstrap"]
