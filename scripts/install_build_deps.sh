#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

sudo apt-get update
sudo apt-get install -y --no-install-recommends \
    gcc \
    pkg-config \
    libegl-dev \
    libffi-dev \
    libvulkan-dev \
    libwayland-dev \
    libx11-dev \
    libx11-xcb-dev \
    libxcursor-dev \
    libxfixes-dev \
    libxkbcommon-dev \
    libxkbcommon-x11-dev
