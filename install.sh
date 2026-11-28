#!/usr/bin/env bash
set -euo pipefail

REPO="tu-usuario/mi-app"
BRANCH="main"

BIN_DIR="$HOME/.local/bin"
APP_DIR="$HOME/.local/share/mi-app"
DESKTOP_DIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons"

LAUNCHER_PATH="$BIN_DIR/mi-app-launcher"
ICON_PATH="$ICON_DIR/mi-app.png"
DESKTOP_PATH="$DESKTOP_DIR/mi-app.desktop"

RAW_BASE="https://raw.githubusercontent.com/$REPO/$BRANCH"

mkdir -p "$BIN_DIR" "$APP_DIR" "$DESKTOP_DIR" "$ICON_DIR"

echo "Instalando launcher e ícono..."
curl -fsSL "$RAW_BASE/mi-app-launcher" -o "$LAUNCHER_PATH"
curl -fsSL "$RAW_BASE/mi-app.png" -o "$ICON_PATH"
chmod +x "$LAUNCHER_PATH"

cat <<EOF > "$DESKTOP_PATH"
[Desktop Entry]
Type=Application
Name=Mi App
Comment=Inicia Mi App y actualiza automáticamente desde GitHub Releases
Exec=$LAUNCHER_PATH
Icon=$ICON_PATH
Terminal=false
Categories=Utility;
StartupNotify=true
EOF

command -v kbuildsycoca6 >/dev/null 2>&1 && kbuildsycoca6 >/dev/null 2>&1 || true

echo "Descargando la última versión de la aplicación..."
"$LAUNCHER_PATH" &
echo "Instalación completada."