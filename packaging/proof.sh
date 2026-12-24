#!/usr/bin/env bash
# Temporary. Transcribe, play and take screenshots inside the Flatpak.
set -uxo pipefail
id=sh.linuxmatters.jive-studio
out=$PWD/proof; mkdir -p "$out" "$HOME/Episode"
export XDG_RUNTIME_DIR; XDG_RUNTIME_DIR=$(mktemp -d); chmod 700 "$XDG_RUNTIME_DIR"
pulseaudio --daemonize --exit-idle-time=-1 --load="module-null-sink sink_name=test" --load=module-native-protocol-unix -n
pactl info | head -20
espeak-ng -v en-gb -w "$HOME/Episode/alan.wav" "I took the last train from Bristol to the coast on Friday night, and a brass band got on at the next station."
espeak-ng -v en-us -w "$HOME/Episode/mark.wav" "Did they play anything that you knew, or was it the same tune every time you went through a tunnel?"
models=$HOME/.var/app/$id/config/jive-studio/models; mkdir -p "$models"
curl -fsSL --retry 3 -o "$models/cohere-transcribe-2-nano-q8_0.gguf" https://huggingface.co/cstr/cohere-transcribe-2.0-nano-GGUF/resolve/e6ea048e799a67d0d41085ccb48d72f34a6aaecb/cohere-transcribe-2-nano-q8_0.gguf
printf nano > "$models/active"
time flatpak run --user "$id" --studio-worker prepare nano en "$HOME/Episode/out" "$HOME/Episode/alan.wav" "$HOME/Episode/mark.wav" > "$out/worker.txt" 2>&1
echo "worker exit $?" | tee -a "$out/worker.txt"; grep -E 'Heard|Transcription:|exit' "$out/worker.txt"
flatpak run --user --command=sh "$id" -c 'ls /usr/lib/*/libgtk-3.so.0 /usr/lib/*/libatomic.so.1; command -v glxinfo; ls /usr/share/glib-2.0/schemas | grep -i gtk; cat /etc/asound.conf /usr/share/alsa/alsa.conf.d/*pulse* 2>/dev/null | head; ls -d "$HOME/Episode"; env | grep -E "PULSE|LIBVA"' > "$out/runtime.txt" 2>&1; cat "$out/runtime.txt"
flatpak run --user "$id" "$HOME/Episode/alan.wav" "$HOME/Episode/mark.wav" > "$out/app.log" 2>&1 &
sleep 12; import -window root "$out/1-recordings.png"
w=$(xdotool search --onlyvisible --name '^Jive Studio$' | head -1)
xdotool windowfocus --sync "$w" mousemove 1080 732 sleep 0.5 mousedown 1 sleep 0.2 mouseup 1
sleep 15; import -window root "$out/3-project.png"
timeout 8 parec --device=test.monitor --format=s16le --rate=48000 --channels=1 > "$out/sound.raw" &
sleep 1; xdotool windowfocus --sync "$w" key space; sleep 4; import -window root "$out/4-playing.png"
pactl list sink-inputs > "$out/playing.txt"; sleep 4
python3 -c 'import array,sys; a=array.array("h",open(sys.argv[1],"rb").read()); print("samples",len(a),"peak",max(map(abs,a),default=0))' "$out/sound.raw" | tee "$out/peak.txt"
rm "$out/sound.raw"; find "$HOME/Episode" "$HOME/.var/app/$id" -name '*.jive' | tee "$out/projects.txt"
pactl list sink-inputs > "$out/sound.txt"; grep -E 'Sink Input|application.name|Corked|media.name' "$out/sound.txt"
flatpak kill "$id"; sleep 2
flatpak run --user "$id" >> "$out/app.log" 2>&1 &
w=$(timeout 60 xdotool search --sync --onlyvisible --name '^Jive Studio$' | head -1); sleep 4
xdotool windowfocus --sync "$w" key ctrl+o; sleep 5; import -window root "$out/2-dialogue.png"
cat "$out/app.log"; flatpak kill "$id"; true
