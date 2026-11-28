# KawaiiAnimes-curl

Instalador y lanzador con actualización automática para **Kawaii Animes** en Linux. Este proyecto facilita la integración en el escritorio mediante un launcher nativo en Go que verifica y descarga automáticamente las últimas versiones desde GitHub Releases.

*Desarrollado manualmente con la asistencia del creador de la aplicación original.*

---

## Requisitos previos

Antes de instalar, asegúrate de contar con las siguientes herramientas básicas en tu distribución Linux:

* **`curl`**: Para descargar el script de instalación, el launcher y el ícono.
* **`bash`**: Intérprete de comandos para ejecutar el instalador.
* **FUSE (`fuse2` o `fuse3`)**: Necesario en la mayoría de distribuciones para ejecutar archivos `.AppImage`.

---

## Instalación rápida

Abre tu terminal y ejecuta el siguiente comando:

```bash
curl -fsSL [https://raw.githubusercontent.com/ModdyCraft/KawaiiAnimes-curl/main/install.sh](https://raw.githubusercontent.com/ModdyCraft/KawaiiAnimes-curl/main/install.sh) | bash

```

### ¿Qué hace este comando?

1. Descarga el binario `launcher-kawaii-animes` en `~/.local/bin/`.
2. Descarga el ícono oficial en `~/.local/share/icons/icon.png`.
3. Crea el acceso directo en `~/.local/share/applications/Kawaii Animes.desktop` (disponible en las categorías **Multimedia** e **Internet**).
4. Actualiza la caché del menú de aplicaciones en entornos compatibles (como KDE Plasma).

---

## Primer uso y actualizaciones automáticas

1. Abre el menú de aplicaciones de tu escritorio y busca **Kawaii Animes** (también puedes buscar palabras clave como *anime*, *streaming* o *series*).
2. **En el primer inicio**, el launcher detectará que aún no tienes la aplicación descargada, obtendrá automáticamente la última versión desde **GitHub Releases** en `~/.local/share/kawaii-animes/` y la iniciará.
3. **En cada inicio posterior**, el launcher comprobará si existe una nueva versión disponible, la descargará, eliminará las versiones antiguas automáticamente y ejecutará la aplicación actualizada.

---

## Desinstalación

Puedes desinstalar la aplicación de cualquiera de estas dos formas:

### Opción 1: Desde el menú de aplicaciones

1. Busca **Kawaii Animes** en tu menú de aplicaciones.
2. Haz **clic derecho** sobre el ícono y selecciona **Desinstalar**.

### Opción 2: Desde la terminal

Ejecuta el siguiente comando para eliminar todos los archivos instalados:

```bash
rm -rf "$HOME/.local/share/kawaii-animes" \
       "$HOME/.local/bin/launcher-kawaii-animes" \
       "$HOME/.local/share/icons/icon.png" \
       "$HOME/.local/share/applications/Kawaii Animes.desktop"

```

---

## Solución de problemas frecuentes

* **El AppImage no abre al iniciar por primera vez:** Verifica que tengas instalado el soporte para AppImage en tu distribución (por ejemplo, `fuse2` en Arch/EndeavourOS o `fuse` / `libfuse2` en Debian/Ubuntu/Fedora).
* **No aparece en el menú inmediatamente:** Cierra sesión y vuelve a entrar, o ejecuta `kbuildsycoca6` (en KDE Plasma) / `update-desktop-database ~/.local/share/applications` en la terminal.

```