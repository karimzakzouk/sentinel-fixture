FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /fixture .

FROM alpine:3.20
ARG GIT_REV=unknown
LABEL org.opencontainers.image.source="https://github.com/karimzakzouk/sentinel-fixture"
LABEL org.opencontainers.image.revision="$GIT_REV"
COPY --from=build /fixture /usr/local/bin/fixture
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/fixture"]
