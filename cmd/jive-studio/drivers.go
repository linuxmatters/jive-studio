package main

import (
	"os"
	"runtime"
	"strings"
)

// The Linux Nix build supplies these paths at link time.
var mesaBin, gtkData, vaDrivers, vplDrivers string

// vaFolders are the driver folders of Debian, Fedora, openSUSE, Arch and the Flatpak runtime.
// The static libva knows only the folder of the computer that built it.
var vaFolders = []string{
	"/usr/lib/x86_64-linux-gnu/dri",
	"/usr/lib/x86_64-linux-gnu/GL/lib/dri",
	"/usr/lib/aarch64-linux-gnu/dri",
	"/usr/lib/aarch64-linux-gnu/GL/lib/dri",
	"/usr/lib64/dri-nonfree",
	"/usr/lib64/dri-freeworld",
	"/usr/lib64/dri",
	"/usr/lib/dri",
}

func configureDesktop() {
	if runtime.GOOS != "linux" {
		return
	}
	if mesaBin == "" {
		setDefault("LIBVA_DRIVERS_PATH", strings.Join(vaFolders, ":"))
		return
	}
	path := mesaBin
	if current := os.Getenv("PATH"); current != "" {
		path += ":" + current
	}
	_ = os.Setenv("PATH", path)
	data := os.Getenv("XDG_DATA_DIRS")
	if data == "" {
		data = "/usr/local/share:/usr/share"
	}
	_ = os.Setenv("XDG_DATA_DIRS", gtkData+":"+data)

	if os.Getenv("TAILOR_NIXOS_DRIVERS") == "0" {
		return
	}
	if info, err := os.Stat("/run/opengl-driver/lib"); err != nil || !info.IsDir() {
		return
	}
	setDefault("LIBVA_DRIVERS_PATH", vaDrivers)
	if vplDrivers != "" {
		setDefault("ONEVPL_SEARCH_PATH", vplDrivers)
	}
}

func setDefault(name, value string) {
	if _, set := os.LookupEnv(name); !set {
		_ = os.Setenv(name, value)
	}
}
