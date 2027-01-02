# Built on the runner's own kind of processor, for any other.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN go vet ./... && go test ./...
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags=-s -o /claims-demo .

# Nothing but the program.
FROM scratch
COPY --from=build /claims-demo /claims-demo
USER 2000:2000
EXPOSE 8080
ENTRYPOINT ["/claims-demo"]
