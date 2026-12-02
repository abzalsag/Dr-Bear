FROM node:24-alpine AS web
WORKDIR /src
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /drbear ./cmd/api

FROM alpine:3.22
WORKDIR /app
COPY --from=api /drbear /app/drbear
COPY --from=web /src/dist/ /app/public/
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/app/drbear"]
