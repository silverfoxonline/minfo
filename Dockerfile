ARG BDINFO_VERSION=v1.0.8
ARG GO_VERSION=1.26.1
ARG APP_VERSION=dev
ARG ALPINE_VERSION=3.24
ARG ALPINE_REPO=https://dl-cdn.alpinelinux.org/alpine/v3.24
ARG FFMPEG_PKG=ffmpeg=8.1.2-r0
ARG GOPROXY=https://goproxy.cn,direct
ARG MKBRR_REPO=https://github.com/mirrorb/mkbrr.git
ARG MKBRR_REF=main

# 构建 WebUI
FROM --platform=$BUILDPLATFORM node:20-alpine AS webui
ARG APP_VERSION=dev
WORKDIR /app
COPY webui/package.json ./
RUN npm install --no-audit --no-fund
COPY webui .
ENV VITE_APP_VERSION=$APP_VERSION
RUN npm run build

# 构建 Go 后端
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
ARG APP_VERSION=dev
ARG GOPROXY
WORKDIR /src
COPY go.mod ./
COPY *.go ./
COPY cmd ./cmd
COPY internal ./internal
COPY --from=webui /app/dist ./webui/dist
ARG TARGETOS
ARG TARGETARCH
ENV CGO_ENABLED=0
ENV GOPROXY=$GOPROXY
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -buildvcs=false -ldflags="-s -w -X minfo/internal/version.Version=${APP_VERSION}" -o /out/minfo ./cmd/minfo

# 获取官方 BDInfoCLI-ng 发布包
FROM --platform=$BUILDPLATFORM alpine:${ALPINE_VERSION} AS bdinfo-build
ARG BDINFO_VERSION
ARG TARGETARCH
RUN apk add --no-cache ca-certificates wget
RUN set -eux; \
    case "$TARGETARCH" in \
        amd64) \
            asset="bdinfo-linux-x64.tar.gz"; \
            checksum="2506edbb923f348a8da661cb43a2c9cd536a964007a62c4aabbd6404a6d8358d" \
            ;; \
        arm64) \
            asset="bdinfo-linux-arm64.tar.gz"; \
            checksum="ddc0e507d38252b1aa0e5cd79ca3d33fe8287eba6a6316475d16aabf4b639068" \
            ;; \
        *) echo "unsupported TARGETARCH=$TARGETARCH" >&2; exit 1 ;; \
    esac; \
    url="https://github.com/Audionut/BDInfoCLI-ng/releases/download/${BDINFO_VERSION}/${asset}"; \
    wget -O /tmp/bdinfo.tar.gz "$url"; \
    echo "${checksum}  /tmp/bdinfo.tar.gz" | sha256sum -c -; \
    mkdir -p /out/bdinfo; \
    tar -xzf /tmp/bdinfo.tar.gz -C /out/bdinfo; \
    executable="$(find /out/bdinfo -type f -name bdinfo | head -n 1)"; \
    test -n "$executable"; \
    mv "$executable" /out/bdinfo/BDInfo; \
    chmod +x /out/bdinfo/BDInfo

# 构建 BD 元数据 helper
FROM alpine:${ALPINE_VERSION} AS media-helper-build
WORKDIR /src
RUN apk add --no-cache build-base
COPY tools/bdsub_probe.c ./tools/bdsub_probe.c
RUN mkdir -p /out && \
    cc -O2 -Wall -Wextra -std=c11 ./tools/bdsub_probe.c -o /out/bdsub

# 从源码构建 mkbrr
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS mkbrr
ARG MKBRR_REPO
ARG MKBRR_REF
ARG GOPROXY
ARG TARGETOS
ARG TARGETARCH
RUN apk add --no-cache git ca-certificates
RUN git clone --depth 1 --branch "$MKBRR_REF" "$MKBRR_REPO" /src/mkbrr
WORKDIR /src/mkbrr
ENV CGO_ENABLED=0
ENV GOPROXY=$GOPROXY
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/mkbrr .

# 最终运行环境 (Alpine)
FROM alpine:${ALPINE_VERSION} AS runtime
ARG ALPINE_REPO
ARG FFMPEG_PKG
RUN set -eux; \
    printf '%s\n%s\n' "${ALPINE_REPO}/main" "${ALPINE_REPO}/community" > /etc/apk/repositories; \
    apk add --no-cache \
        ca-certificates \
        gcompat \
        libstdc++ \
        zlib \
        "$FFMPEG_PKG" \
        mediainfo \
        fontconfig \
        font-noto-cjk \
        kmod \
        libgdiplus \
        libplacebo \
        vulkan-loader \
        mesa-vulkan-swrast \
        oxipng \
        pngquant \
        util-linux \
        tzdata

COPY --from=build /out/minfo /usr/local/bin/minfo
COPY --from=bdinfo-build /out/bdinfo/BDInfo /usr/local/bin/bdinfo
COPY --from=media-helper-build /out/bdsub /usr/local/bin/bdsub
COPY --from=mkbrr /out/mkbrr /usr/local/bin/mkbrr

RUN chmod +x /usr/local/bin/minfo /usr/local/bin/bdinfo /usr/local/bin/bdsub /usr/local/bin/mkbrr

ENV LANG=C.UTF-8
ENV LC_ALL=C.UTF-8
ENV PORT=28080
ENV DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1

EXPOSE 28080
ENTRYPOINT ["/usr/local/bin/minfo"]

# 本地调试环境 (Go + Delve + 运行依赖)
FROM golang:${GO_VERSION}-alpine AS debug
ARG ALPINE_REPO
ARG FFMPEG_PKG
RUN set -eux; \
    printf '%s\n%s\n' "${ALPINE_REPO}/main" "${ALPINE_REPO}/community" > /etc/apk/repositories; \
    apk add --no-cache \
        ca-certificates \
        "$FFMPEG_PKG" \
        mediainfo \
        fontconfig \
        font-noto-cjk \
        kmod \
        libgdiplus \
        libplacebo \
        vulkan-loader \
        mesa-vulkan-swrast \
        oxipng \
        pngquant \
        util-linux \
        tzdata
RUN GOBIN=/usr/local/bin go install github.com/go-delve/delve/cmd/dlv@latest

COPY --from=runtime /usr/local/bin/bdinfo /usr/local/bin/bdinfo
COPY --from=runtime /usr/local/bin/bdsub /usr/local/bin/bdsub
COPY --from=runtime /usr/local/bin/mkbrr /usr/local/bin/mkbrr

RUN chmod +x /usr/local/bin/dlv /usr/local/bin/bdinfo /usr/local/bin/bdsub /usr/local/bin/mkbrr

ENV LANG=C.UTF-8
ENV LC_ALL=C.UTF-8
ENV PORT=28080
ENV GOCACHE=/tmp/go-build
ENV GOROOT=/usr/local/go
ENV PATH=/usr/local/go/bin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
ENV DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1

WORKDIR /opt/minfo
EXPOSE 28080 2345
CMD ["dlv", "dap", "--listen=:2345"]

# 默认最终镜像保持为运行环境，避免 `docker build .` 误落到 debug stage。
FROM runtime AS final
