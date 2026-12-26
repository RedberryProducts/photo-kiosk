# syntax=docker/dockerfile:1

FROM node:24-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
ARG VITE_REVERB_APP_KEY
ARG VITE_REVERB_HOST
ARG VITE_REVERB_PORT
ARG VITE_REVERB_SCHEME
RUN npm run build

# Face recognition loads ONNX Runtime, a C library, through cgo, so the app
# is built and run on glibc rather than Alpine's musl.
FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/app .

# Local Compose builds use the same binary and assets. Face models are optional
# and can be installed into the shared storage volume with faces:install.
FROM golang:1.27-bookworm AS local
WORKDIR /app
COPY --from=build /out/app ./app
COPY public ./public
COPY --from=assets /src/public/build ./public/build
RUN mkdir -p storage/app/private storage/app/public
ENV SERVER_HOST=0.0.0.0 SERVER_PORT=8000
ENTRYPOINT ["./app"]

# The models and the library are downloaded at build time, outside storage,
# so a volume mounted on storage doesn't hide them.
FROM build AS faces
ENV ONNXRUNTIME_LIB=/opt/faces/libonnxruntime.so \
    FACES_MODELS=/opt/faces/models
RUN /out/app faces:install

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata wget \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system app && useradd --system --gid app app
WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=faces /opt/faces /opt/faces
COPY --chown=app:app public ./public
COPY --from=assets --chown=app:app /src/public/build ./public/build
COPY --chown=app:app storage ./storage
USER app
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    ONNXRUNTIME_LIB=/opt/faces/libonnxruntime.so \
    FACES_MODELS=/opt/faces/models
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8000/up >/dev/null || exit 1
CMD ["./app"]
