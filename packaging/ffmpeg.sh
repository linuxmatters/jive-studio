#!/usr/bin/env bash
set -euo pipefail

# Statigo's CLI omits rawvideo, ffmetadata and png_pipe. Build the same
# FFmpeg version as the Nix desktop, with the formats used by Studio.
mkdir -p build/ffmpeg
cd build/ffmpeg
version=9.0.2
curl -fsSL --retry 3 "https://ffmpeg.org/releases/ffmpeg-$version.tar.xz" -o source.tar.xz
echo '8c3850283eb25fa026482078a04051e0be17347b09ef81a0849bec15a96e002e  source.tar.xz' | shasum -a 256 -c -
tar xf source.tar.xz --strip-components=1

# Prefer the static codec libraries, without linking libc statically.
mkdir -p codecs
for codec in x264 opus; do
    ln -sf "$(pkg-config --variable=libdir "$codec")/lib$codec.a" codecs/
done
if [[ $(uname) == Darwin ]]; then
    # Homebrew's LAME 4.1 archive also needs mpg123. Build just the encoder.
    lame=$PWD/lame
    mkdir -p "$lame"
    curl -fsSL --retry 3 https://deb.debian.org/debian/pool/main/l/lame/lame_3.100.orig.tar.gz -o lame.tar.gz
    echo 'ddfe36cab873794038ae2c1210557ad34857a4b6bdc515785d1da9e175b1da1e  lame.tar.gz' | shasum -a 256 -c -
    tar xzf lame.tar.gz -C "$lame" --strip-components=1
    jobs=$(sysctl -n hw.ncpu)
    (
        cd "$lame"
        CFLAGS="-O2 -std=gnu11 -Wno-implicit-function-declaration" ./configure \
            --build=aarch64-apple-darwin --prefix="$lame/stage" \
            --disable-shared --disable-frontend --disable-decoder --disable-gtktest
        make -j"$jobs" install >compile.log
    )
    lame=$lame/stage
    ln -sf "$lame/lib/libmp3lame.a" codecs/
    platform=("--extra-cflags=-I$lame/include" --enable-videotoolbox --enable-encoder=h264_videotoolbox)
else
    ln -sf "/usr/lib/$(cc -dumpmachine)/libmp3lame.a" codecs/
    platform=()
    jobs=$(nproc)
fi
for library in codecs/*.a; do
    test -s "$library" || { echo "Missing static library: $library" >&2; exit 1; }
done
./configure --disable-autodetect --disable-network --disable-doc --disable-debug --disable-ffplay \
    --disable-everything --enable-gpl --enable-version3 --enable-zlib \
    --extra-ldflags="-L$PWD/codecs" --pkg-config-flags=--static \
    --enable-libmp3lame --enable-libopus --enable-libx264 \
    --enable-protocol=file,pipe,fd --enable-indev=lavfi \
    --enable-demuxer=wav,flac,mp3,mov,ogg,webvtt,ffmetadata,rawvideo,image_png_pipe,image_jpeg_pipe \
    --enable-muxer=wav,flac,mp3,ipod,opus,mp4,h264,rawvideo,pcm_s16le,pcm_f32le,streamhash,srt \
    --enable-parser=aac,h264,flac,mpegaudio,opus,png,mjpeg \
    --enable-decoder=aac,flac,mp3float,opus,h264,rawvideo,png,mjpeg,webvtt,movtext,pcm_s16le,pcm_s24le,pcm_s32le,pcm_f32le,pcm_u8 \
    --enable-encoder=aac,flac,libmp3lame,libopus,libx264,rawvideo,movtext,srt,pcm_s16le,pcm_f32le \
    --enable-filter=anullsrc,aresample,aformat,scale,format,setparams,trim,atrim \
    "${platform[@]}" || { tail -40 ffbuild/config.log; exit 1; }
make -j"$jobs" ffmpeg ffprobe >compile.log
if [[ $(uname) == Linux ]] && ldd ffmpeg ffprobe | grep -E 'lib(x264|mp3lame|opus)\.so'; then
    echo 'The media tools must not depend on system codecs.' >&2
    exit 1
fi
# Preview seeks through an already opened file, not a filename or a pipe.
dd if=/dev/zero bs=16384 count=3 2>/dev/null | ./ffmpeg -v error -f rawvideo \
    -pixel_format rgba -video_size 64x64 -framerate 30 -i pipe:0 -f lavfi -i anullsrc \
    -t 0.1 -c:v libx264 -pix_fmt yuv420p -c:a aac -y preview.mp4
./ffmpeg -nostdin -v error -xerror -ss 0.033333 -i fd: -map 0:v:0 -vf scale=768:432 \
    -pix_fmt rgba -f rawvideo pipe:1 <preview.mp4 >frame.rgba
test -s frame.rgba
./ffmpeg -nostdin -v error -xerror -ss 0.033333 -i fd: -map 0:a:0 -ac 2 -ar 48000 \
    -f f32le pipe:1 <preview.mp4 >audio.f32
test -s audio.f32
mkdir -p ../bin
cp ffmpeg ffprobe ../bin/
cp COPYING.GPLv3 COPYING.LGPLv2.1 ../bin/
