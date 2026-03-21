FROM golang:1.25 AS build
RUN adduser --disabled-password -u 10001 appuser

# Build binary from go source
WORKDIR /go/src
COPY src/go.mod src/go.sum ./
RUN go mod download
COPY src/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /go/bin/app -v ./cmd

FROM scratch
COPY --from=build /etc/passwd /etc/passwd
USER appuser
# Copy binary from build step
COPY --from=build /go/bin/app /go/bin/app
COPY --from=build /go/src/conf /conf
# Set startup options
ENTRYPOINT [ "/go/bin/app" ]