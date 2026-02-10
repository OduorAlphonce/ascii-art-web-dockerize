#!/usr/bin/env bash
set -e // In case one step fails, exit immediately

IMAGE_NAME="ascii-art-web"
IMAGE_TAG="1.0"
PORT=8080

echo "🔨 Building Docker image..."
docker build -t ${IMAGE_NAME}:${IMAGE_TAG} .

echo "🚀 Running container on port ${PORT}..."
docker run --rm -p ${PORT}:8080 ${IMAGE_NAME}:${IMAGE_TAG}
