# syntax=docker/dockerfile:1.6@sha256:ac85f380a63b13dfcefa89046420e1781752bab202122f8f50032edf31be0021
#
# solace-proxy image: a static Go binary on a scratch runtime, run as the
# numeric non-root user 65532. No shell, no package manager, no writable path.
#
# Build args (the dev scripts and the tag workflow pass them):
#   VERSION  the release tag, stamped into main.version
#   COMMIT   the git commit, stamped into main.commit
#
# The /licenses copy is added by a later work order (WO-17a).

# ---- Stage 1: build the static binary ----------------------------------------

# Pinned tag@digest (the multi-arch index digest the human recorded on
# 2026-12-19 with `docker buildx imagetools inspect golang:1.27.5-alpine`).
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder
ENV GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG COMMIT=unknown
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
        -trimpath -ldflags "-s -w -X main.version=$VERSION -X main.commit=$COMMIT" \
        -o /solace-proxy ./cmd/solace-proxy

# ---- Dev-stack stage: the fake broker (WO-09, design 13) ---------------------
# Used only by the dev stack (`--target fakebroker`). It sits before the
# runtime stage on purpose: the runtime stage stays last, so a build without
# --target yields the product image.
FROM builder AS fakebroker-build
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
        -trimpath -ldflags "-s -w" -o /fakebroker ./tools/fakebroker

FROM scratch AS fakebroker
COPY --from=fakebroker-build /fakebroker /fakebroker
USER 65532:65532
ENTRYPOINT ["/fakebroker"]

# ---- Final stage: scratch runtime --------------------------------------------
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /solace-proxy /solace-proxy
USER 65532:65532
ENTRYPOINT ["/solace-proxy"]
CMD ["run", "--config", "/etc/solace-proxy/config.yaml"]
