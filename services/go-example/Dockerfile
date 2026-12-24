FROM golang:1.25-bookworm AS build

WORKDIR /src

COPY go.mod ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app .

FROM debian:bookworm-slim AS server

ARG PORT=8080
ARG USER=app
ARG USER_GROUP=sandbox
ARG USER_ID=327

ENV PORT=${PORT}
EXPOSE ${PORT}

RUN apt-get -qq update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -qqy --no-install-recommends ca-certificates tini \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd -r ${USER_GROUP} && useradd --no-log-init -r -u ${USER_ID} -g ${USER_GROUP} ${USER}

COPY --from=build --chown=${USER}:${USER_GROUP} /out/app /home/${USER}/app
RUN chmod 550 /home/${USER}/app

USER ${USER}:${USER_GROUP}
WORKDIR /home/${USER}

ENTRYPOINT ["tini", "--"]
CMD ["./app"]
