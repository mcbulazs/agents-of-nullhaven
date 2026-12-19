FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
# vite.config.ts builds to ../internal/web/dist/app
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/web/dist/app ./internal/web/dist/app
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tokenworks ./cmd/tokenworks

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/tokenworks /tokenworks
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/tokenworks"]
CMD ["serve"]
