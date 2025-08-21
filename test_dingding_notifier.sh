#!/bin/bash

# 测试钉钉通知器镜像的脚本

echo "Building docker image..."
docker build -t dingding_notifier:test .

echo "Running test container with sample data..."
docker run --rm \
  -e WEBHOOK_URL="https://oapi.dingtalk.com/robot/send?access_token=test_token" \
  -e SECRET_TOKEN="test_secret" \
  -e STATUS="Succeeded" \
  -e PROJECT_NAME="hbe-charge" \
  -e JOB_NAME="hbe-charge-pipeline" \
  -e APPS_TO_BUILD="backend" \
  -e COMMIT_ID="abc123" \
  -e COMMIT_MESSAGE="Test commit" \
  -e COMMIT_AUTHOR="lins" \
  -e DURATION="5m" \
  -e BUILD_USER="tekton" \
  dingding_notifier:test