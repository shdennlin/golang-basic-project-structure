# syntax=docker/dockerfile:1.7
FROM golang:1.24.2-bookworm AS build_stage

# setup environment
ARG work_dir=/app
RUN mkdir -p ${work_dir}/src
WORKDIR ${work_dir}/src

# build code
ENV GO111MODULE=on
ENV GOPATH=${work_dir}

RUN mkdir -p -m 0700 ~/.ssh && ssh-keyscan -t rsa github.com >> ~/.ssh/known_hosts
COPY go.mod go.mod
COPY go.sum go.sum
RUN --mount=type=ssh,id=main go mod download
COPY . ${work_dir}/src
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o cmd/backend/main cmd/backend/main.go

# In this last stage, we start from a fresh Alpine image, to reduce the image size and not ship the Go compiler in our production artifacts.
# FROM alpine:3.19.1
FROM debian:bookworm-slim
ARG work_dir=/app
WORKDIR ${work_dir}
RUN mkdir -p ${work_dir} && mkdir -p ${work_dir}/configs

# Set environment variable for configuration file
ENV CONFIG_FILE=${work_dir}/config/config.yaml

# copy binary into image
COPY --from=build_stage ${work_dir}/src/cmd/backend/main ${work_dir}/main

EXPOSE 8500
EXPOSE 8510-8599
# entrypoint
COPY build/entrypoint.sh ${work_dir}/entrypoint.sh
ENV WORK_DIR ${work_dir}
ENTRYPOINT ["./entrypoint.sh"]
CMD ""
