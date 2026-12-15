# pr-preflight in a container. It needs git (it reads the clone with it) and,
# for check --run, the docker CLI plus the host's Docker socket.
#
#   docker run --rm -v "$PWD":/repo pr-preflight check /repo
#   docker run --rm -v "$PWD":/repo -v /var/run/docker.sock:/var/run/docker.sock pr-preflight check --run /repo
# The build stage runs on the builder's own platform and cross-compiles, so
# the arm64 image doesn't need Go running under QEMU.
FROM --platform=$BUILDPLATFORM golang:1.23-bookworm AS build
ARG VERSION=dev
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /pr-preflight ./cmd/pr-preflight

FROM alpine:3.20
LABEL org.opencontainers.image.source=https://github.com/kundan121/pr-preflight
LABEL org.opencontainers.image.licenses=MIT
RUN apk add --no-cache git docker-cli \
 && git config --system --add safe.directory '*'
COPY --from=build /pr-preflight /usr/local/bin/pr-preflight
COPY LICENSE /usr/share/doc/pr-preflight/LICENSE
WORKDIR /repo
ENTRYPOINT ["pr-preflight"]
