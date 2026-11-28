#!/usr/bin/env bash
set -euo pipefail

REPO="ModdyCraft/KawaiiAnimes-curl"
BRANCH="main"
ICON_FILE="kawaii-animes.png"

BIN_DIR="$HOME/.local/bin"
APP_DIR="$HOME/.local/share/kawaii-animes"
DESKTOP_DIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons"

LAUNCHER_PATH="$BIN_DIR/launcher-kawaii-animes"
ICON_PATH="$ICON_DIR/$ICON_FILE"
DESKTOP_PATH="$DESKTOP_DIR/Kawaii Animes.desktop"

RAW_BASE="https://raw.githubusercontent.com/$REPO/$BRANCH"

mkdir -p "$BIN_DIR" "$APP_DIR" "$DESKTOP_DIR" "$ICON_DIR"

echo "Descargando launcher e ícono desde $REPO ($BRANCH)..."
curl -fsSL "$RAW_BASE/launcher-kawaii-animes" -o "$LAUNCHER_PATH"
curl -fsSL "$RAW_BASE/$ICON_FILE" -o "$ICON_PATH"
chmod +x "$LAUNCHER_PATH"

cat <<EOF > "$DESKTOP_PATH"
[Desktop Entry]
Type=Application
Name=Kawaii Animes
GenericName=Reproductor y catálogo de Anime
Comment=Inicia Kawaii Animes y busca actualizaciones en GitHub Releases
Exec=$LAUNCHER_PATH
Icon=$ICON_PATH
Terminal=false
Categories=AudioVideo;Video;Network;
Keywords=anime;animes;kawaii;streaming;series;video;multimedia;ver anime;capitulos;episodios;otaku;
StartupNotify=true
Actions=Uninstall;

[Desktop Action Uninstall]
Name=Desinstalar
Exec=/bin/sh -c 'rm -rf "$APP_DIR" "$LAUNCHER_PATH" "$ICON_PATH" "$DESKTOP_PATH"; command -v kbuildsycoca6 >/dev/null 2>&1 && kbuildsycoca6 >/dev/null 2>&1 || true'
EOF

command -v kbuildsycoca6 >/dev/null 2>&1 && kbuildsycoca6 >/dev/null 2>&1 || true

echo ""
echo "✔ Kawaii Animes se instaló correctamente."
echo "  Búscalo en tu menú de aplicaciones (Multimedia / Internet) como 'Kawaii Animes'."
echo "  Al abrirlo por primera vez descargará automáticamente la última versión."