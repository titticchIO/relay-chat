#!/usr/bin/env sh

set -e

IMAGE_NAME="relay-chat-frontend-dev"

docker build -f Dockerfile.frontend --target dev -t "$IMAGE_NAME" .
docker run -it --rm -v "$(pwd):/src" -u "$(id -u):$(id -g)" --network host --workdir /src/webui "$IMAGE_NAME" /bin/bash
