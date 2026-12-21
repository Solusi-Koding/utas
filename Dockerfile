# Stage 1: Build Svelte 5 frontend into backend/webdist/dist
FROM node:24-slim AS frontend
WORKDIR /src/frontend
RUN corepack enable && corepack prepare pnpm@10.24.0 --activate
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm run build

# Stage 2: Build Go single binary with embedded frontend
FROM golang:1.27-bookworm AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /src/backend/webdist/dist ./webdist/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/utas .

# Stage 3: Minimal runtime image with optional Real-ESRGAN CPU driver
FROM debian:trixie-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tzdata curl unzip libvulkan1 mesa-vulkan-drivers libgomp1 \
 && curl -fsSL -o /tmp/re.zip https://github.com/xinntao/Real-ESRGAN/releases/download/v0.2.5.0/realesrgan-ncnn-vulkan-20220424-ubuntu.zip \
 && mkdir -p /opt/realesrgan/models \
 && unzip -j /tmp/re.zip realesrgan-ncnn-vulkan -d /opt/realesrgan \
 && unzip -j /tmp/re.zip 'models/realesrgan-x4plus-anime.*' -d /opt/realesrgan/models \
 && chmod +x /opt/realesrgan/realesrgan-ncnn-vulkan \
 && rm /tmp/re.zip && apt-get purge -y curl unzip && apt-get autoremove -y && rm -rf /var/lib/apt/lists/*

ENV TZ=Asia/Jakarta APP_ENV=production APP_DEBUG=false PORT=8000 \
    REALESRGAN_BIN=/opt/realesrgan/realesrgan-ncnn-vulkan REALESRGAN_MODELS=/opt/realesrgan/models
WORKDIR /app
COPY --from=backend /out/utas ./utas
COPY backend/.env.example ./.env.example
COPY backend/docker/entrypoint.sh /usr/local/bin/entrypoint
RUN chmod +x ./utas /usr/local/bin/entrypoint && mkdir -p storage
VOLUME /app/storage
EXPOSE 8000
ENTRYPOINT ["entrypoint"]
