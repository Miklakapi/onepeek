# Built on the native platform, Go compiles for the others by itself.
FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm AS build
ARG TARGETOS TARGETARCH
ARG VERSION=devel
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags "-s -w -X github.com/Miklakapi/onepeek/internal/version.releaseVersion=$VERSION" \
    -o /out/onepeek ./cmd/onepeek
RUN bash scripts/third-party-notices.sh ./cmd/onepeek > /out/THIRD_PARTY_NOTICES.txt
RUN mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.source=https://github.com/Miklakapi/onepeek
COPY --from=build /out/onepeek /usr/local/bin/onepeek
COPY --from=build /out/THIRD_PARTY_NOTICES.txt /licenses/
COPY LICENSE /licenses/
# A new volume takes over the owner, so OnePeek can write there without root.
COPY --from=build --chown=nonroot:nonroot /out/data /data
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["onepeek"]
