package main

import "os"

// The Linux Nix build supplies these paths at link time.
var mesaBin, gtkData, vaDrivers, vplDrivers string

func configureDesktop() {
	if mesaBin == "" {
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
	if _, set := os.LookupEnv("LIBVA_DRIVERS_PATH"); !set {
		_ = os.Setenv("LIBVA_DRIVERS_PATH", vaDrivers)
	}
	if _, set := os.LookupEnv("ONEVPL_SEARCH_PATH"); !set && vplDrivers != "" {
		_ = os.Setenv("ONEVPL_SEARCH_PATH", vplDrivers)
	}
}
