FROM golang:1.27.1-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN GOPROXY=https://proxy.golang.org go mod download
COPY internal ./internal
ARG SERVICE
COPY ${SERVICE} ./${SERVICE}
RUN go build -trimpath -o /server ./${SERVICE}

FROM debian:bookworm-slim
RUN mkdir /data && chown 10001 /data
WORKDIR /data
COPY --from=build /server /server
USER 10001
ENTRYPOINT ["/server"]
