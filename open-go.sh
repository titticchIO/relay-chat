#!/usr/bin/env sh

set -e

IMAGE_NAME="relay-chat-backend-dev"
DB_VOLUME="relay-chat-db"
STORAGE_VOLUME="relay-chat-storage"

docker build -f Dockerfile.backend --target dev -t "$IMAGE_NAME" .
docker volume create "$DB_VOLUME" >/dev/null
docker volume create "$STORAGE_VOLUME" >/dev/null
docker run -it --rm \
	-v "$(pwd):/src" \
	-v "$DB_VOLUME:/data" \
	-v "$STORAGE_VOLUME:/src/storage" \
	--network host \
	--workdir /src \
	-e CFG_DB_FILENAME=/data/relay-chat.db \
	"$IMAGE_NAME" /bin/bash