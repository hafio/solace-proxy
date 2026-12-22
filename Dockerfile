# syntax=docker/dockerfile:1.6@sha256:ac85f380a63b13dfcefa89046420e1781752bab202122f8f50032edf31be0021
#
# solace-proxy image: a static Go binary on a scratch runtime, run as the
# numeric non-root user 65532. No shell, no package manager, no writable path.
#
# Build args (the dev scripts and the tag workflow pass them):
#   VERSION  the release tag, stamped into main.version
#   COMMIT   the git commit, stamped into main.commit
#
# The image holds three things: the CA bundle, the binary and /licenses (the
# project licence, the Go licence, the notice of the CA bundle and the licence
# and notice files of every linked module). The posture itself (read-only root, dropped capabilities) is
# set by the artifacts under deploy/.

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
# /licenses (design 13). The module list is what the toolchain says is linked
# into the binary for the target, so no module or version is written here. Each
# linked package's directory and its parents up to the module root are
# searched (a module can carry a nested third-party licence). A module with no
# licence file fails the build. The CA bundle's notice (MPL-2.0) is a file of
# the repository.
RUN set -eu; out=/staging/licenses; mkdir -p "$out/go"; \
    cp LICENSE "$out/LICENSE"; \
    cp "$(go env GOROOT)/LICENSE" "$out/go/LICENSE"; \
    mkdir -p "$out/ca-certificates"; \
    cp deploy/licenses/ca-certificates/NOTICE "$out/ca-certificates/NOTICE"; \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go list -deps \
        -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}} {{.Module.Dir}} {{.Dir}}{{end}}{{end}}' \
        ./cmd/solace-proxy > /tmp/linked; \
    test -s /tmp/linked; \
    while read -r mod root dir; do \
        if [ -z "$mod" ]; then continue; fi; \
        d="$dir"; \
        while :; do \
            for f in "$d"/LICEN[CS]E* "$d"/NOTICE* "$d"/COPYING* "$d"/PATENTS*; do \
                if [ -f "$f" ]; then \
                    mkdir -p "$out/$mod${d#"$root"}"; \
                    cp -f "$f" "$out/$mod${d#"$root"}/"; \
                fi; \
            done; \
            if [ "$d" = "$root" ]; then break; fi; \
            d="$(dirname "$d")"; \
        done; \
    done < /tmp/linked; \
    cut -d ' ' -f 1 /tmp/linked | sort -u | while read -r mod; do \
        if [ -z "$mod" ]; then continue; fi; \
        found=no; \
        for f in "$out/$mod"/LICEN[CS]E* "$out/$mod"/COPYING*; do \
            if [ -f "$f" ]; then found=yes; fi; \
        done; \
        if [ "$found" = no ]; then echo "error: module $mod ships no licence file; add its text before releasing" >&2; exit 1; fi; \
    done; \
    chmod -R a+rX "$out"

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
COPY --from=builder /staging/licenses/ /licenses/
USER 65532:65532
ENTRYPOINT ["/solace-proxy"]
CMD ["run", "--config", "/etc/solace-proxy/config.yaml"]
