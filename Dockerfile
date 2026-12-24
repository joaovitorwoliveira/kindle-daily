FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kindle-daily ./cmd/kindle-daily
COPY config/newspaper.toml config/newspaper.toml
RUN /out/kindle-daily ai > /out/chosen && sort -o /out/ai /out/chosen

FROM debian:13-slim AS programs
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl
RUN mkdir /programs
COPY --from=build /out/ai /tmp/ai
RUN if grep -qx claude /tmp/ai; then \
        curl -fsSL https://claude.ai/install.sh -o /tmp/claude.sh \
        && bash /tmp/claude.sh 2.1.357 \
        && cp -L /root/.local/bin/claude /programs/claude; \
    fi
RUN if grep -qx antigravity /tmp/ai; then \
        curl -fsSL https://antigravity.google/cli/install.sh -o /tmp/agy.sh \
        && bash /tmp/agy.sh \
        && cp -L /root/.local/bin/agy /programs/agy; \
    fi
RUN if grep -qx codex /tmp/ai; then \
        curl -fsSL https://chatgpt.com/codex/install.sh -o /tmp/codex.sh \
        && CODEX_NON_INTERACTIVE=1 sh /tmp/codex.sh --release 0.180.0 \
        && cp -L /root/.local/bin/codex /programs/codex; \
    fi

FROM debian:13-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 65532 --no-create-home --home-dir /login reader \
    && install -d -o reader -g reader /data /editions /login /config
COPY --from=programs /programs/ /usr/local/bin/
COPY --chmod=644 config/newspaper.toml /config/newspaper.toml
COPY --from=build /out/kindle-daily /usr/local/bin/kindle-daily
ENV HOME=/login \
    KINDLE_DAILY_DB=/data/kindle-daily.db \
    KINDLE_DAILY_EDITIONS=/editions \
    KINDLE_DAILY_CONFIG=/config/newspaper.toml \
    KINDLE_DAILY_PROFILE=/config/profile.md \
    AGY_CLI_FORCE_FILE_TOKEN_STORAGE=true \
    AGY_CLI_DISABLE_AUTO_UPDATE=true \
    DISABLE_AUTOUPDATER=1
USER reader
ENTRYPOINT ["/usr/local/bin/kindle-daily"]
