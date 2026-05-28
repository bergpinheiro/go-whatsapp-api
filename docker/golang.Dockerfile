############################
# STEP 1 build executable binary
############################
FROM golang:1.25-alpine3.23 AS builder
RUN apk add --no-cache gcc musl-dev gcompat
WORKDIR /whatsapp

# Cache dependencies — only re-downloads when go.mod/go.sum change
COPY ./src/go.mod ./src/go.sum ./
RUN go mod download

# Copy source and build
COPY ./src .
COPY ./docs/openapi.yaml ./docs/openapi.yaml
RUN go build -ldflags="-w -s" -o /app/whatsapp

############################
# STEP 1b Lottie sticker converter (Node on same Alpine as runtime)
############################
FROM alpine:3.23 AS lottie
RUN apk add --no-cache nodejs npm
WORKDIR /lottie
COPY tools/lottie-converter/package.json ./
RUN npm install --omit=dev
COPY tools/lottie-converter/convert.mjs ./

#############################
## STEP 2 build a smaller image
#############################
FROM alpine:3.23
RUN apk add --no-cache ffmpeg libwebp-tools poppler-utils tzdata su-exec nodejs

# BusyBox adduser rejects uid == gid when that gid already exists as a group; use distinct ids.
# Host bind mounts (if entrypoint cannot chown): chown -R 20001:20000 storages statics
ARG APP_UID=20001
ARG APP_GID=20000
RUN addgroup -g "${APP_GID}" gowa && \
	adduser -D -u "${APP_UID}" -G gowa -h /app gowauser

ENV TZ=UTC
WORKDIR /app

# Copy compiled from builder.
COPY --from=builder /app/whatsapp /app/whatsapp
COPY --from=lottie /lottie /app/tools/lottie-converter
COPY docker/entrypoint.sh /entrypoint.sh
RUN sed -i 's/\r$//' /entrypoint.sh && chmod +x /entrypoint.sh && chown -R gowauser:gowa /app

ENV MEDIA_LOTTIE_CONVERTER_SCRIPT=/app/tools/lottie-converter/convert.mjs

# Root only for entrypoint (ownership fix on volumes); process becomes gowauser.
USER root
ENTRYPOINT ["/entrypoint.sh"]
CMD [ "rest" ]