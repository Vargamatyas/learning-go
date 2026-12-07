FROM docker.io/golang:latest AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /splitdim .

FROM scratch
COPY --from=build /splitdim /splitdim
COPY static /static
ENTRYPOINT ["/splitdim"]
