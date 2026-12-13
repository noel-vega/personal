FROM golang:1.27 AS build
WORKDIR /app
COPY src/go.mod src/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY src/ .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -ldflags="-s -w" -o api .


FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app/api /api
EXPOSE 8080
ENTRYPOINT [ "/api" ]