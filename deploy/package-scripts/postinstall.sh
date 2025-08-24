#!/bin/sh
if command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload || true
  if [ -f /run/reprepro-api-was-active ]; then
    # Service was active before upgrade; restart it now
    systemctl restart reprepro-api || true
    rm -f /run/reprepro-api-was-active || true
  fi
fi
