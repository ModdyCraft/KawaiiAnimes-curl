package main

import (
	"bytes"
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
	repo       = "ModdyCraft/KawaiiAnimes-curl"
	branch     = "main"
	iconName   = "kawaii-animes.png"
	appDirName = "kawaii-animes"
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
		fmt.Fprintln(os.Stderr, "Error obteniendo directorio home:", err)
		os.Exit(1)
	}

	appDir := filepath.Join(homeDir, ".local", "share", appDirName)
	iconDir := filepath.Join(homeDir, ".local", "share", "icons")
	iconPath := filepath.Join(iconDir, iconName)
	versionFile := filepath.Join(appDir, "version.txt")

	if err := os.MkdirAll(appDir, 0755); err != nil {
		fmt.Fprintln(os.Stderr, "Error creando directorio de la app:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(iconDir, 0755); err != nil {
		fmt.Fprintln(os.Stderr, "Error creando directorio de íconos:", err)
		os.Exit(1)
	}

	syncIcon(iconPath)
	checkAndUpdateAppImage(appDir, versionFile)
	launchAppImage(appDir)
}

func isAppImage(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".appimage")
}

func syncIcon(iconPath string) {
	iconURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", repo, branch, iconName)
	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := client.Get(iconURL)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return
	}
	defer resp.Body.Close()

	newBytes, err := io.ReadAll(resp.Body)
	if err != nil || len(newBytes) == 0 {
		return
	}

	currentBytes, err := os.ReadFile(iconPath)
	if err == nil && bytes.Equal(currentBytes, newBytes) {
		return // El ícono local ya coincide con el del repositorio
	}

	tmpIcon := iconPath + ".tmp"
	if err := os.WriteFile(tmpIcon, newBytes, 0644); err != nil {
		return
	}
	_ = os.Rename(tmpIcon, iconPath)
}

func checkAndUpdateAppImage(appDir, versionFile string) {
	client := &http.Client{Timeout: 4 * time.Second}
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "KawaiiAnimes-Launcher")

	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return
	}
	defer resp.Body.Close()

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return
	}

	var downloadURL, assetName string
	for _, asset := range release.Assets {
		if isAppImage(asset.Name) {
			downloadURL = asset.BrowserDownloadURL
			assetName = asset.Name
			break
		}
	}

	if release.TagName == "" || downloadURL == "" || assetName == "" {
		return
	}

	installedBytes, _ := os.ReadFile(versionFile)
	installedTag := strings.TrimSpace(string(installedBytes))
	finalFile := filepath.Join(appDir, assetName)

	// Si el tag coincide y el archivo existe, no hace falta redescargar
	if release.TagName == installedTag {
		if _, err := os.Stat(finalFile); err == nil {
			return
		}
	}

	tmpFile := filepath.Join(appDir, ".download_"+assetName+".part")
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

	// Borrar versiones anteriores del .appimage
	entries, err := os.ReadDir(appDir)
	if err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if !entry.IsDir() && isAppImage(name) && name != assetName {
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
		fmt.Fprintln(os.Stderr, "No se pudo leer el directorio de la app:", err)
		os.Exit(1)
	}

	var targetApp string
	for _, entry := range entries {
		if !entry.IsDir() && isAppImage(entry.Name()) {
			targetApp = filepath.Join(appDir, entry.Name())
			break
		}
	}

	if targetApp == "" {
		fmt.Fprintln(os.Stderr, "No hay ningún archivo .appimage instalado en", appDir)
		os.Exit(1)
	}

	_ = os.Chmod(targetApp, 0755)
	args := append([]string{targetApp}, os.Args[1:]...)
	if err := syscall.Exec(targetApp, args, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, "Error al ejecutar el AppImage:", err)
		os.Exit(1)
	}
}
