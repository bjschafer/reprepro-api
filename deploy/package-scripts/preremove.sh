#!/bin/sh
if command -v systemctl >/dev/null 2>&1; then
  if systemctl is-active --quiet reprepro-api; then
    touch /run/reprepro-api-was-active || true
  fi
  systemctl stop reprepro-api || true
fi
