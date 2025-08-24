#!/bin/sh
if command -v systemctl >/dev/null 2>&1; then
  rm -f /run/reprepro-api-was-active || true
  systemctl daemon-reload || true
fi
