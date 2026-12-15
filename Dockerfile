FROM node:24-slim AS ui
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web ./
RUN npm run build

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /omnivault ./cmd/omnivault

FROM gcr.io/distroless/static-debian12
COPY --from=build /omnivault /usr/local/bin/omnivault
COPY --from=ui /web/dist /app/web
VOLUME ["/app/data"]
EXPOSE 8088
ENTRYPOINT ["/usr/local/bin/omnivault", "-port", "8088", "-data", "/app/data/shards", "-index", "/app/data/index.json", "-ui", "/app/web"]
