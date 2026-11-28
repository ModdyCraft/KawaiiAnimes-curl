package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	repo       = "tu-usuario/mi-app"
	appDirName = "mi-app"
)

type Release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func main() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error obteniendo home:", err)
		os.Exit(1)
	}

	appDir := filepath.Join(homeDir, ".local", "share", appDirName)
	versionFile := filepath.Join(appDir, "version.txt")

	if err := os.MkdirAll(appDir, 0755); err != nil {
		fmt.Fprintln(os.Stderr, "Error creando directorio:", err)
		os.Exit(1)
	}

	checkAndUpdate(appDir, versionFile)
	launchAppImage(appDir)
}

func checkAndUpdate(appDir, versionFile string) {
	client := &http.Client{Timeout: 4 * time.Second}
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AppImage-AutoUpdater")

	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return // Sin conexión o error en la API: continúa con la versión local
	}
	defer resp.Body.Close()

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return
	}

	var downloadURL, assetName string
	for _, asset := range release.Assets {
		if strings.HasSuffix(asset.Name, ".AppImage") {
			downloadURL = asset.BrowserDownloadURL
			assetName = asset.Name
			break
		}
	}

	if release.TagName == "" || downloadURL == "" {
		return
	}

	installedBytes, _ := os.ReadFile(versionFile)
	installedTag := strings.TrimSpace(string(installedBytes))

	if release.TagName == installedTag {
		return // Ya está actualizado
	}

	tmpFile := filepath.Join(appDir, ".download_"+assetName+".part")
	finalFile := filepath.Join(appDir, assetName)

	if err := downloadFile(downloadURL, tmpFile); err != nil {
		_ = os.Remove(tmpFile)
		return
	}

	if err := os.Chmod(tmpFile, 0755); err != nil {
		_ = os.Remove(tmpFile)
		return
	}

	if err := os.Rename(tmpFile, finalFile); err != nil {
		_ = os.Remove(tmpFile)
		return
	}

	// Borrar todas las versiones anteriores de .AppImage
	entries, err := os.ReadDir(appDir)
	if err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, ".AppImage") && name != assetName {
				_ = os.Remove(filepath.Join(appDir, name))
			}
		}
	}

	_ = os.WriteFile(versionFile, []byte(release.TagName+"\n"), 0644)
}

func downloadFile(url, dest string) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status HTTP inesperado: %s", resp.Status)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	written, err := io.Copy(out, resp.Body)
	if err != nil {
		return err
	}
	if written == 0 {
		return fmt.Errorf("archivo descargado vacío")
	}
	return nil
}

func launchAppImage(appDir string) {
	entries, err := os.ReadDir(appDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "No se pudo leer el directorio:", err)
		os.Exit(1)
	}

	var targetApp string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".AppImage") {
			targetApp = filepath.Join(appDir, entry.Name())
			break
		}
	}

	if targetApp == "" {
		fmt.Fprintln(os.Stderr, "No hay ningún archivo .AppImage instalado en", appDir)
		os.Exit(1)
	}

	// Reemplaza el proceso actual de Go con el AppImage pasando todos los argumentos
	args := append([]string{targetApp}, os.Args[1:]...)
	if err := syscall.Exec(targetApp, args, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, "Error al ejecutar el AppImage:", err)
		os.Exit(1)
	}
}
