FROM python:3.15-slim-bookworm AS server

ARG PORT=8080
ARG USER=app
ARG USER_GROUP=sandbox
ARG USER_ID=327

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PORT=${PORT}

EXPOSE ${PORT}

RUN apt-get -qq update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -qqy --no-install-recommends ca-certificates tini \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd -r ${USER_GROUP} && useradd --no-log-init -r -u ${USER_ID} -g ${USER_GROUP} ${USER}

WORKDIR /home/${USER}

COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

COPY --chown=${USER}:${USER_GROUP} app.py ./

USER ${USER}:${USER_GROUP}

ENTRYPOINT ["tini", "--"]
CMD ["python", "app.py"]
