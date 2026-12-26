FROM docker.io/library/golang:1.26-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
RUN case "$(dpkg --print-architecture)" in \
        amd64) arch=x64; sha=bb169b7e374731730d2ae406fb39de7be4b315f413a9132efe896261c31bb503 ;; \
        arm64) arch=aarch64; sha=81a46251dd90da4122f4b9ceb4433f836fbc79ee1eddffca7c09033af81a1939 ;; \
        *) exit 1 ;; \
    esac \
 && curl -fsSL "https://github.com/microsoft/onnxruntime/releases/download/v1.32.0/onnxruntime-linux-$arch-1.32.0.tgz" -o /tmp/ort.tgz \
 && echo "$sha  /tmp/ort.tgz" | sha256sum -c - \
 && mkdir /ort && tar -xzf /tmp/ort.tgz -C /ort --strip-components=1
COPY cmd/ cmd/
COPY internal/ internal/
ARG VERSION=dev
ARG REVISION
RUN go tool templ generate ./internal/webui/ \
 && pkg=github.com/chmouel/liseur-sync/internal/buildinfo \
 && CGO_ENABLED=1 go build -trimpath \
    -ldflags="-s -w -X $pkg.Version=$VERSION -X $pkg.Revision=$REVISION" \
    -o /out/liseur-sync ./cmd/liseur-sync

FROM docker.io/library/debian:trixie-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates ffmpeg libstdc++6 libgomp1 \
 && rm -rf /var/lib/apt/lists/* \
 && install -d -o 65532 -g 65532 -m 0700 /data
COPY --from=build /ort/lib/libonnxruntime.so.1.32.0 /usr/local/lib/libonnxruntime.so
COPY --from=build /out/liseur-sync /usr/local/bin/liseur-sync
USER 65532:65532
ENV HOME=/data TMPDIR=/data LISEUR_CACHE_DIR=/data/cache \
    LISEUR_CONFIG=/data/liseur-sync.toml LISEUR_ORT_LIB=/usr/local/lib/libonnxruntime.so
EXPOSE 8585
ENTRYPOINT ["/usr/local/bin/liseur-sync"]
CMD ["serve"]
