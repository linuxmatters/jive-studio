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
    lame=$(brew --prefix lame)
    ln -sf "$lame/lib/libmp3lame.a" codecs/
    platform=("--extra-cflags=-I$lame/include" --enable-videotoolbox --enable-encoder=h264_videotoolbox)
    jobs=$(sysctl -n hw.ncpu)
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
    --enable-protocol=file,pipe --enable-indev=lavfi \
    --enable-demuxer=wav,flac,mp3,mov,ogg,webvtt,ffmetadata,rawvideo,image_png_pipe,image_jpeg_pipe \
    --enable-muxer=wav,flac,mp3,ipod,opus,mp4,h264,rawvideo,pcm_s16le,pcm_f32le,streamhash,srt \
    --enable-parser=aac,h264,flac,mpegaudio,opus,png,mjpeg \
    --enable-decoder=aac,flac,mp3float,opus,h264,rawvideo,png,mjpeg,webvtt,movtext,pcm_s16le,pcm_s24le,pcm_s32le,pcm_f32le,pcm_u8 \
    --enable-encoder=aac,flac,libmp3lame,libopus,libx264,rawvideo,movtext,srt,pcm_s16le,pcm_f32le \
    --enable-filter=anullsrc,aresample,aformat,scale,format,setparams,trim,atrim \
    "${platform[@]}"
make -j"$jobs" ffmpeg ffprobe >compile.log
if [[ $(uname) == Linux ]] && ldd ffmpeg ffprobe | grep -E 'lib(x264|mp3lame|opus)\.so'; then
    echo 'The media tools must not depend on system codecs.' >&2
    exit 1
fi
mkdir -p ../bin
cp ffmpeg ffprobe ../bin/
cp COPYING.GPLv3 COPYING.LGPLv2.1 ../bin/
