#
# The image of reporter-connector, built from the root of this repo, where
# go.mod is:
#
#	docker build -f reporter/Dockerfile -t reporter-connector \
#	    --build-arg REVISION=$(git rev-parse --short HEAD) \
#	    --build-arg BUILT=$(date -u +%Y-%m-%dT%H:%MZ) .
#
#	It answers its api under /api/v1 on the port PORT names, 8080 here. It
#	does not start without PGP_PASSPHRASE, the passphrase of the file of the
#	systems.
#

#
# stage: build
#
#	Pinned to the go directive of go.mod. The image sets GOTOOLCHAIN=local, so
#	it cannot fetch the toolchain go.mod asks for; a base that is too old
#	stops at `go mod download`. Raising the go line means raising this too.
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
#
#	CGO_ENABLED=0: the reporter links no C library, so the binary is static
#	and carries no libc with it.
ENV CGO_ENABLED=0 GO111MODULE=on GOOS=linux
# the revision and the time of the build, which /api/v1/version answers
#
#	Passed by the build: git cannot be read in here. Without them the binary
#	answers "unknown" for both.
ARG REVISION=unknown
ARG BUILT=unknown
RUN go build \
	-ldflags="-X github.com/treporting/connector/reporter/routers.revision=${REVISION} \
		-X github.com/treporting/connector/reporter/routers.built=${BUILT}" \
	-o /bin/server ./reporter

#
# stage: the image
#
#	Pinned to a fixed release. The binary is static, so this could be any
#	small base.
FROM alpine:3.24

WORKDIR /app
COPY --from=builder /bin/server .
# set the timezone and install CA certificates
RUN apk --no-cache add ca-certificates tzdata
ENV PORT=8080
# tells Docker which network port your container listens on
EXPOSE 8080
CMD ["/app/server"]
