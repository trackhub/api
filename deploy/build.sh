#!/bin/bash

set -e

# @TODO network isolation

TAG=$(date +%F)_$(date +%s)
BUILD_PATH=builds/$TAG
REGISTRY="${REGISTRY:-localhost:5000}"
IMAGE_NAME="${REGISTRY}/trackhub-api:${TAG}"
NAMESPACE="trackhub"

echo "Build path $BUILD_PATH"

BUILD_BRANCH=master

git clone -b "$BUILD_BRANCH" https://github.com/trackhub/api.git "$BUILD_PATH"

echo "Building base image trackhub-api-web"
podman build --tag=trackhub-api-web "$BUILD_PATH/docker/web/"

echo "Building container image $IMAGE_NAME"
podman build -t "$IMAGE_NAME" -f "$BUILD_PATH/docker/web/prod/Dockerfile" "$BUILD_PATH"

echo "Pushing image to registry $REGISTRY"
podman push --tls-verify=false "$IMAGE_NAME"

echo "Applying k3s manifests"
kubectl -n "$NAMESPACE" apply -f "$BUILD_PATH/deploy/k8s/"

echo "Updating deployment image to $IMAGE_NAME"
kubectl -n "$NAMESPACE" set image deployment/trackhub-api trackhub-api="$IMAGE_NAME"
kubectl -n "$NAMESPACE" rollout status deployment/trackhub-api

echo "Deployment complete: $IMAGE_NAME"
