FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /server .
FROM alpine:3.21
RUN adduser -D app
COPY --from=build /server /server
USER app
ENTRYPOINT ["/server"]
