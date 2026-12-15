# Image for recording docs/demo.gif: vhs plus git, which pr-preflight needs.
#   docker build -t pr-preflight-vhs docs/demo
#   docker run --rm -v "$PWD":/src -w /src pr-preflight-vhs docs/demo/demo.tape
FROM ghcr.io/charmbracelet/vhs:v2.0.0
RUN apt-get update && apt-get install -y --no-install-recommends git && rm -rf /var/lib/apt/lists/*
