#!/usr/bin/env bash
set -euo pipefail

DEST_DIR="${1:-$(pwd)}"
URL="https://www.spice-space.org/download/windows/spice-guest-tools/spice-guest-tools-latest.exe"
OUT="${DEST_DIR}/spice-guest-tools-latest.exe"

if [[ ! -x /usr/sbin/smbd ]]; then
  echo "Installation de Samba (requis pour le partage de dossier QEMU)..."
  if command -v apt-get >/dev/null 2>&1; then
    sudo apt-get update && sudo apt-get install -y samba
  elif command -v dnf >/dev/null 2>&1; then
    sudo dnf install -y samba
  elif command -v pacman >/dev/null 2>&1; then
    sudo pacman -S --noconfirm samba
  else
    echo "Erreur : installez le paquet 'samba' manuellement." >&2
    exit 1
  fi
else
  echo "Samba est déjà installé (/usr/sbin/smbd)."
fi

mkdir -p "$DEST_DIR"

echo "Téléchargement de spice-guest-tools (inclut spice-vdagent)..."
if command -v curl >/dev/null 2>&1; then
  curl -fL "$URL" -o "$OUT"
elif command -v wget >/dev/null 2>&1; then
  wget -O "$OUT" "$URL"
else
  echo "Erreur : curl ou wget est requis." >&2
  exit 1
fi

echo "Téléchargé : $OUT"
echo ""
echo "Étapes suivantes dans la VM Windows :"
echo "  1. Partage le dossier '$DEST_DIR' dans QEMU Launcher."
echo "  2. Dans Windows, ouvre l'Explorateur et va à : \\\\10.0.2.4\\qemu"
echo "  3. Lance spice-guest-tools-latest.exe (ou en silencieux : spice-guest-tools-latest.exe /S)"
