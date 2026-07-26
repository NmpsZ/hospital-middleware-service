FROM golang:1.24-alpine AS build

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go build -o /bin/middleware ./cmd/app
RUN go build -o /bin/hospital-a-mock ./cmd/hospital-a-mock

FROM alpine:3.20
RUN adduser -D appuser
USER appuser
COPY --from=build /bin/middleware /bin/middleware
COPY --from=build /bin/hospital-a-mock /bin/hospital-a-mock
EXPOSE 8080
CMD ["/bin/middleware"]
