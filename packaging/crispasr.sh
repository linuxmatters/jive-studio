#!/usr/bin/env bash
set -euo pipefail

out=${1:?usage: bash packaging/crispasr.sh PREFIX [SOURCE_ARCHIVES]}
mkdir -p "$out"/{lib,include,share/doc/crispasr} build
out=$(cd "$out" && pwd)
# Keep upstream Go tools out of Studio's ./... package selection.
work=$PWD/build/.crispasr
mkdir "$work" "$work/src"
while read -r name rev hash dest; do
    archive=${2:-$work}/$name.tar.gz
    if [[ -z ${2:-} ]]; then
        curl -fsSL --retry 3 "https://api.github.com/repos/CrispStrobe/$name/tarball/$rev" -o "$archive"
    fi
    echo "$hash  $archive" | shasum -a 256 -c -
    tar -xzf "$archive" --strip-components=1 -C "$work/src/$dest"
done < packaging/crispasr.sources
# Do not spend seconds on one quiet passage when the decoder repeats itself.
patch -d "$work/src" -p1 < packaging/crispasr-loops.patch

case "$(uname -s)/$(uname -m)" in
    Linux/x86_64)
        flags=(-DGGML_AVX2=ON -DGGML_FMA=ON -DGGML_F16C=ON -DGGML_AVX512=OFF -DGGML_BMI2=OFF)
        if [[ ${GGML_VULKAN:-OFF} == ON ]]; then
            # Resolve the loader on first use, not when the desktop starts.
            patch -d "$work/src" -p1 < packaging/ggml-vulkan.patch
            flags+=(-DGGML_VULKAN=ON)
        fi
        ;;
    Linux/aarch64) flags=(-DGGML_CPU_ARM_ARCH=armv8.2-a+dotprod+fp16) ;;
    Darwin/arm64)
        # Keep the toolchain's deployment target. GGML uses Metal APIs added in macOS 12.
        flags=(-DGGML_METAL=ON -DGGML_METAL_EMBED_LIBRARY=ON
            -DGGML_BLAS=ON -DGGML_BLAS_VENDOR=Apple)
        ;;
    *) echo "Unsupported recognition target" >&2; exit 1 ;;
esac
if [[ $(uname -s) == Linux ]]; then
    # Cohere probes cblas.h independently of the core and GGML BLAS switches.
    flags+=(-DGGML_BLAS=OFF -DCRISPASR_MEL_BLAS=OFF -DCRISPASR_CPU_BLAS=OFF -DCBLAS_INCLUDE_DIR:STRING=OFF)
fi

cd "$work"
# Ask CMake for the complete static dependency list of a consumer, without building it.
printf '\n%s\n' 'add_executable(studio-link EXCLUDE_FROM_ALL src/crispasr_c_api.cpp)' \
    'target_link_libraries(studio-link PRIVATE crispasr-lib)' >> src/CMakeLists.txt
cmake -G 'Unix Makefiles' -S src -B obj -DCMAKE_BUILD_TYPE=Release -DCMAKE_POSITION_INDEPENDENT_CODE=ON \
    -DBUILD_SHARED_LIBS=OFF -DGGML_BACKEND_DL=OFF -DGGML_NATIVE=OFF -DGGML_STATIC=OFF \
    -DCRISPASR_BUILD_TESTS=OFF -DCRISPASR_BUILD_EXAMPLES=OFF -DCRISPASR_BUILD_SERVER=OFF \
    -DCRISPASR_WITH_ESPEAK_NG=OFF -DCRISPASR_OPUS=OFF -DCRISPASR_AMR=OFF \
    -DGGML_OPENMP=OFF -DCMAKE_DISABLE_FIND_PACKAGE_OpenMP=ON "${flags[@]}"
cmake --build obj --target crispasr-lib --parallel "${CMAKE_BUILD_PARALLEL_LEVEL:-4}"

doc=$out/share/doc/crispasr
install -m644 src/include/crispasr_session.h "$out/include/"
install -m644 src/LICENSE src/THIRD_PARTY_NOTICES.txt "$doc/"
install -m644 src/ggml/LICENSE "$doc/LICENSE.ggml"
install -m644 src/third_party/c2pa-audio/LICENSE "$doc/LICENSE.c2pa"
install -m644 src/third_party/c2pa-audio/third_party/uecc/LICENSE.txt "$doc/LICENSE.uecc"

cd obj
awk '{for (i=1; i<=NF; i++) if (substr($i, 1, 1) != "/" && $i ~ /\.a$/) print $i}' CMakeFiles/studio-link.dir/link.txt > archives
if [[ $(uname -s) == Darwin ]]; then
    libtool -static -o libcrispasr.a -filelist archives
    echo '-lc++ -framework Accelerate -framework Foundation -framework Metal -framework MetalKit -framework AudioToolbox -framework CoreAudio -framework CoreFoundation' > "$out/lib/ldflags"
else
    awk 'BEGIN {print "create libcrispasr.a"} {print "addlib", $0} END {print "save"; print "end"}' archives | ar -M
    echo '-lstdc++ -lm -ldl -lpthread' > "$out/lib/ldflags"
fi
install -m644 libcrispasr.a "$out/lib/"
