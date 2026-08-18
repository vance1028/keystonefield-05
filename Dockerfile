FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/sample-api ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/sample-api /sample-api
EXPOSE 8080
ENTRYPOINT ["/sample-api"]
