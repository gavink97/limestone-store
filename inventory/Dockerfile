ARG VERSION="0.0.1"
ARG DATE="2026-11-26"
ARG GO_VERSION=1.26-alpine
ARG CGO=0

FROM --platform=$BUILDPLATFORM golang:$GO_VERSION AS go
WORKDIR /app
COPY go.mod go.sum ./

RUN : \
&& go mod download \
#&& apk add --no-cache zig ca-certificates \
&& :

FROM go AS build
ARG TARGETARCH="arm64"
WORKDIR /app

COPY . .

RUN : \
&& if [ "$TARGETARCH" = "arm64" ]; \
    then \
        CGO_ENABLED=${CGO} \
        GOOS=linux \
        GOARCH=${TARGETARCH} \
        #CC="zig cc -target aarch64-linux-musl" \
        go build -o /limestone-inventory; \
    elif [ "$TARGETARCH" = "amd64" ]; \
        then \
            CGO_ENABLED=${CGO} \
            GOOS=linux \
            GOARCH=${TARGETARCH} \
            #CC="zig cc -target x86_64-linux-musl" \
            #CXX="zig c++ -target x86_64-linux-musl"\
            go build -o /limestone-inventory; \
    else \
        echo Invalid Target Architecture: $TARGETARCH; \
fi \
&& chmod +x /limestone-inventory \
&& adduser --disabled-password -u 10001 nonroot \
&& :

FROM scratch AS deploy
ARG VERSION
ARG DATE
WORKDIR /

COPY --from=build /limestone-inventory ./limestone-inventory
COPY --link --from=build /etc/passwd /etc/passwd

USER nonroot
ENV HOST=0.0.0.0 \
   PORT=5002

EXPOSE 5002

ENTRYPOINT ["./limestone-inventory"]

LABEL vendor=gavink \
      ink.gav.is-beta=True\
      ink.gav.is-production=False \
      ink.gav.version=$VERSION \
      ink.gav.release-date=$DATE
