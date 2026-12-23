FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kindle-daily ./cmd/kindle-daily
RUN mkdir /out/data /out/editions

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/kindle-daily /usr/local/bin/kindle-daily
COPY --from=build --chown=nonroot:nonroot /out/data /data
COPY --from=build --chown=nonroot:nonroot /out/editions /editions
ENV KINDLE_DAILY_DB=/data/kindle-daily.db KINDLE_DAILY_EDITIONS=/editions
ENTRYPOINT ["/usr/local/bin/kindle-daily"]
