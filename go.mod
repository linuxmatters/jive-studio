module github.com/linuxmatters/jive-studio

go 1.27.4

toolchain go1.27.5

replace github.com/linuxmatters/ffmpeg-statigo => ./third_party/ffmpeg-statigo

replace github.com/hajimehoshi/dialog => ./third_party/dialog

require (
	github.com/go-playground/locales v0.14.2
	github.com/go-text/typesetting v0.3.5
	github.com/godbus/dbus/v5 v5.2.4
	github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0
	github.com/guigui-gui/guigui v0.2.0-alpha.0.20261213083211-215086d5f85d
	github.com/hajimehoshi/dialog v0.0.0-20260703050910-dfca0e7cf198
	github.com/hajimehoshi/ebiten/v2 v2.11.0-alpha.0.20261105142445-ab7a373dc140
	github.com/linuxmatters/ffmpeg-statigo v0.0.0
	github.com/ncruces/go-sqlite3 v0.39.0
	github.com/nicksnyder/go-i18n/v2 v2.7.0
	golang.org/x/image v0.47.0
	golang.org/x/sys v0.51.0
	golang.org/x/text v0.44.0
)

require (
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/oto/v3 v3.5.1 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/hajimehoshi/iro v0.4.0 // indirect
	github.com/jfreymuth/pulse v0.1.3 // indirect
	github.com/ncruces/go-sqlite3-wasm/v6 v6.8.35500 // indirect
	github.com/ncruces/julianday v1.0.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sync v0.25.0 // indirect
)

tool github.com/nicksnyder/go-i18n/v2/goi18n
