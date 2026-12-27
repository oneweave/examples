FROM node:lts-bookworm-slim AS server

ARG PORT=8080
ARG USER=app
ARG USER_GROUP=sandbox
ARG USER_ID=327

ENV NODE_ENV=production \
    PORT=${PORT}

EXPOSE ${PORT}

RUN apt-get -qq update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -qqy --no-install-recommends ca-certificates tini \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd -r ${USER_GROUP} && useradd --no-log-init -r -u ${USER_ID} -g ${USER_GROUP} ${USER}

WORKDIR /home/${USER}

COPY --chown=${USER}:${USER_GROUP} package.json server.js ./

USER ${USER}:${USER_GROUP}

ENTRYPOINT ["tini", "--"]
CMD ["node", "server.js"]
