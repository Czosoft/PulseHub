FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod .
COPY internal ./internal
COPY cmd/hub ./cmd/hub
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /hub ./cmd/hub

FROM scratch
COPY --from=build /hub /hub
COPY --chown=10001:10001 deploy/volume/ /data/
USER 10001:10001
ENTRYPOINT ["/hub"]
