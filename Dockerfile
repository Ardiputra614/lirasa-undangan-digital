# Satu binary: React di-build (Node) lalu di-embed ke Go. Image akhir ~20 MB, tanpa shell, non-root.
FROM node:22-alpine AS web
WORKDIR /src
COPY package.json package-lock.json* pnpm-lock.yaml* ./
RUN npm install --no-audit --no-fund
COPY . .
RUN node scripts/tokens.mjs && node scripts/build.mjs all

FROM golang:1.23-alpine AS go
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
COPY --from=web /src/server/web/files ./server/web/files
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/undangan-niskala main.go

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=go /out/undangan-niskala /undangan-niskala
ENV APP_ENV=production AUTO_MIGRATE=true
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/undangan-niskala", "-skip-build"]
