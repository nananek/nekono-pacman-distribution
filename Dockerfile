# syntax=docker/dockerfile:1.7

# nekono-pacman-broker: distroless image published as
#   ghcr.io/nananek/nekono-pacman-broker:latest
#
# The broker is a static Go binary on distroless/static. The only reason the
# image is not *only* the Go binary is that it must spawn an ephemeral QEMU
# builder VM (and make its cloud-init seed ISO): qemu-system-x86_64, qemu-img,
# xorriso and their shared libraries are copied into the distroless rootfs.
# No shell or package manager ends up in the final image.

ARG GOLANG_IMAGE=golang:1.27-bookworm
ARG DISTROLESS_IMAGE=gcr.io/distroless/static@sha256:15f8637509792e05b97d83451b0b6ccfa4abd548f997e406ac1e72c87fe1fa78

FROM ${GOLANG_IMAGE} AS gobuild
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN set -eu; \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
      -o /out/nekono-pacman-broker ./cmd/nekono-pacman-broker; \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
      -o /out/nekono-pacman-builder ./cmd/nekono-pacman-builder

# Arch gives us the same qemu/xorriso versions the builder VM users expect.
FROM archlinux:latest AS tools
RUN pacman -Syu --noconfirm --needed qemu-system-x86 qemu-img xorriso
RUN set -eux; \
    mkdir -p /out/rootfs/usr/local/bin /out/rootfs/etc/ssl /out/rootfs/tmp; \
    chmod 1777 /out/rootfs/tmp; \
    for bin in /usr/bin/qemu-system-x86_64 /usr/bin/qemu-img /usr/bin/xorriso; do \
      cp --parents -a "$bin" /out/rootfs; \
      ldd "$bin" | awk '{for (i=1; i<=NF; i++) if ($i ~ /^\//) print $i}' | sort -u | while read -r lib; do \
        mkdir -p "/out/rootfs$(dirname "$lib")"; \
        cp -L --parents -a "$lib" /out/rootfs; \
      done; \
    done; \
    # Dynamic loader path expected by Arch binaries.
    mkdir -p /out/rootfs/lib64; \
    cp -L /usr/lib/ld-linux-x86-64.so.2 /out/rootfs/lib64/ld-linux-x86-64.so.2; \
    # QEMU firmware / module data.
    for d in /usr/lib/qemu /usr/share/qemu /usr/share/seabios /usr/share/edk2; do \
      if [ -e "$d" ]; then cp -a --parents "$d" /out/rootfs; fi; \
    done; \
    # CA certificates for Go HTTP (download base image, GitHub etc.).
    if [ -d /etc/ssl/certs ]; then cp -a --parents /etc/ssl/certs /out/rootfs; fi; \
    if [ -e /etc/ca-certificates ]; then cp -a --parents /etc/ca-certificates /out/rootfs; fi

FROM ${DISTROLESS_IMAGE}
LABEL org.opencontainers.image.title="nekono-pacman-broker" \
      org.opencontainers.image.description="SSH typed-tool broker for nekono-pacman-distribution; spawns ephemeral QEMU builder VMs" \
      org.opencontainers.image.source="https://github.com/nananek/nekono-pacman-distribution" \
      org.opencontainers.image.licenses="0BSD"

COPY --from=tools /out/rootfs/ /
COPY --from=gobuild /out/nekono-pacman-broker /usr/local/bin/nekono-pacman-broker
COPY --from=gobuild /out/nekono-pacman-builder /usr/local/bin/nekono-pacman-builder
COPY deploy/broker/egress-allowlist.txt /etc/nekono-pacman-broker/egress-allowlist.txt

ENV HOME=/tmp \
    NEKONO_BROKER_STATE_DIR=/var/lib/nekono-pacman-broker \
    NEKONO_BROKER_SSH_ADDR=127.0.0.1:2222 \
    NEKONO_BUILDER_BIN=/usr/local/bin/nekono-pacman-builder \
    NEKONO_BUILDER_IMAGE=/var/lib/nekono-pacman-broker/Arch-Linux-x86_64-cloudimg.qcow2 \
    NEKONO_BUILDER_WORK_DIR=/var/lib/nekono-pacman-broker/run \
    NEKONO_BROKER_REPO_DIR=/work \
    NEKONO_EGRESS_ALLOWLIST=/etc/nekono-pacman-broker/egress-allowlist.txt \
    NEKONO_QEMU_BIN=/usr/bin/qemu-system-x86_64 \
    NEKONO_QEMU_IMG_BIN=/usr/bin/qemu-img \
    NEKONO_XORRISO_BIN=/usr/bin/xorriso

# Root inside the container is needed only to open /dev/kvm owned by root:kvm.
# Compose drops every capability and enables no-new-privileges; the container
# is not privileged and does not mount the Docker socket. If your host makes
# /dev/kvm group-accessible, override user: "65532:65532" and add the kvm GID.
USER 0:0

EXPOSE 2222
ENTRYPOINT ["/usr/local/bin/nekono-pacman-broker"]
