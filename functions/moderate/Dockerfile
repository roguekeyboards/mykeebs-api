# Cross-compiles, so building for another architecture needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build
ARG TARGETARCH
WORKDIR /src
# Build context is the repo root (see template.yaml Metadata.DockerContext).
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -tags lambda.norpc -o /bootstrap ./functions/moderate

# No web adapter: S3 invokes this function directly with its event.
FROM public.ecr.aws/lambda/provided:al2023
COPY --from=build /bootstrap /var/task/bootstrap
ENTRYPOINT ["/var/task/bootstrap"]
