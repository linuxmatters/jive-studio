{ pkgs, self, ... }:
let
  version =
    if builtins.pathExists ./version then pkgs.lib.trim (builtins.readFile ./version) else "0.1.0";

  statigoSrc = pkgs.fetchFromGitHub {
    owner = "linuxmatters";
    repo = "ffmpeg-statigo";
    rev = "be64a644da808f433d03b56b24b7d094ec39f3c5";
    hash = "sha256-U+QYeX6ws02k1kQp8vsxM9K1lmv2IUGsg3RFLGz9aFQ=";
  };
  statigoVersion = "8.1.3.0";
  inherit (pkgs.stdenv.hostPlatform.go) GOOS GOARCH;
  libffmpeg = pkgs.fetchurl {
    url = "https://github.com/linuxmatters/ffmpeg-statigo/releases/download/lib-${statigoVersion}/ffmpeg-${GOOS}-${GOARCH}.tar.gz";
    hash =
      {
        x86_64-linux = "sha256-5mOdqEufHJHEF3ZVipeo3D/zSLR233HLWCs4crtq9dQ=";
        aarch64-linux = "sha256-iWIkrPz+h1Dq01ngBKlOzthRkJcZd66p7FcZnsHlsJ0=";
        aarch64-darwin = "sha256-KizEPBWeU001vbw+ptslIXMXzAXSvxEw35XAXgJmX18=";
      }
      .${pkgs.stdenv.hostPlatform.system};
  };
  ffmpeg-statigo = pkgs.runCommand "ffmpeg-statigo-${statigoVersion}" { } ''
    mkdir "$out"
    cp -r ${statigoSrc}/* "$out/"
    chmod u+w "$out/lib"
    tar -xzf ${libffmpeg} -C "$out/lib"
  '';
  soxr = pkgs.soxr.overrideAttrs (old: {
    cmakeFlags = old.cmakeFlags ++ [
      "-DBUILD_SHARED_LIBS=OFF"
      "-DWITH_OPENMP=OFF"
      "-DWITH_LSR_BINDINGS=OFF"
      "-DBUILD_TESTS=OFF"
      "-DBUILD_EXAMPLES=OFF"
      "-DCMAKE_POSITION_INDEPENDENT_CODE=ON"
    ];
  });
  runtime = import ./lib/go-ebitengine-runtime.nix { inherit pkgs; };
  inherit (pkgs.stdenv.hostPlatform) isLinux system;
  # Adapted from Jive Visualiser 69d8c1a. Statigo loads GPU drivers at runtime.
  vaDrivers =
    "/run/opengl-driver/lib/dri"
    + pkgs.lib.optionalString (system == "x86_64-linux") ":${pkgs.intel-media-driver}/lib/dri";
  videoDrivers = pkgs.lib.optionalString isLinux ''
    if [[ -d /run/opengl-driver/lib && ''${TAILOR_NIXOS_DRIVERS-} != 0 ]]; then
      export LD_LIBRARY_PATH="''${LD_LIBRARY_PATH:+$LD_LIBRARY_PATH:}/run/opengl-driver/lib:${pkgs.vulkan-loader}/lib"
      export LIBVA_DRIVERS_PATH="''${LIBVA_DRIVERS_PATH-${vaDrivers}}"
      ${pkgs.lib.optionalString (system == "x86_64-linux") ''
        export ONEVPL_SEARCH_PATH="''${ONEVPL_SEARCH_PATH-${pkgs.vpl-gpu-rt}/lib}"
      ''}
    fi
  '';
  crispasr =
    platform: hash:
    pkgs.stdenv.mkDerivation rec {
      pname = "libcrispasr-${platform}";
      version = "0.8.61";
      src = pkgs.fetchurl {
        url = "https://github.com/CrispStrobe/CrispASR/releases/download/v${version}/${pname}.tar.gz";
        inherit hash;
      };
      nativeBuildInputs = pkgs.lib.optional isLinux pkgs.autoPatchelfHook;
      buildInputs =
        pkgs.lib.optional isLinux pkgs.stdenv.cc.cc.lib
        ++ pkgs.lib.optional (platform == "linux-x86_64-vulkan") pkgs.vulkan-loader;
      installPhase = ''
        mkdir -p "$out/share/doc/crispasr"
        cp -r include lib "$out/"
        cp LICENSE THIRD_PARTY_NOTICES.txt "$out/share/doc/crispasr/"
      '';
    };
  cpu =
    {
      x86_64-linux = crispasr "linux-x86_64" "sha256-AaQWsreTMPbh6CyG3/sBE7yk8C3KpBslZYFbjgkBUFw=";
      aarch64-linux = crispasr "linux-arm64" "sha256-6ivHUUQK3r2WmMIUB5QgCzC6XDE3t2CWnp4yM5UyDY8=";
      aarch64-darwin = crispasr "macos-arm64" "sha256-toHc1sgRl98ant7i+DMbCUxESh4GpF8ML6Jlu/7etzg=";
    }
    .${system};
  gpu = crispasr "linux-x86_64-vulkan" "sha256-4TNwpXoBIlVYKvIzFGy6Q/hrJqDaEWmNeAFQqvim+rE=";
  # Deny socket(2) in the Linux recogniser, not in the model downloader.
  offline = pkgs.runCommand "offline.bpf" { } ''
    ${pkgs.python3}/bin/python - "$out" <<'PY'
    import struct, sys
    with open(sys.argv[1], "xb") as f:
        for insn in [(32,0,0,0), (21,0,1,${
          if GOARCH == "amd64" then "41" else "198"
        }), (6,0,0,0x50001), (6,0,0,0x7fff0000)]:
            f.write(struct.pack("HBBI", *insn))
    PY
  '';
  common = {
    inherit version;
    src = self;
    # go mod vendor omits Statigo's C headers and static library.
    proxyVendor = true;
    vendorHash = "sha256-/ZMs4wI2eIpv/rs0gIbdoG29UC3pwJJ6lwTta+i9R4Y=";
    postPatch = ''
      mkdir -p third_party
      ln -sfnT ${ffmpeg-statigo} third_party/ffmpeg-statigo
    '';
  };
  recogniser = pkgs.buildGoModule (
    common
    // {
      pname = "jive-studio-transcribe";
      src = pkgs.lib.fileset.toSource {
        root = ../.;
        fileset = pkgs.lib.fileset.unions [
          ../go.mod
          ../go.sum
          ../cmd/transcribe
          ../internal/media
          ../internal/transcription
        ];
      };
      subPackages = [ "cmd/transcribe" ];
      tags = [ "crispasr" ];
      nativeBuildInputs = [ pkgs.pkg-config ];
      buildInputs = [
        soxr
        cpu
      ];
      env.NIX_LDFLAGS = "-rpath ${cpu}/lib" + pkgs.lib.optionalString isLinux " --enable-new-dtags";
    }
  );
  transcribe = pkgs.writeShellScript "jive-studio-transcribe" ''
    set -eu
    export OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
    ${pkgs.lib.optionalString isLinux ''
      offline=(${pkgs.util-linux}/bin/setpriv --no-new-privs --seccomp-filter ${offline})
    ''}
    ${pkgs.lib.optionalString (system == "x86_64-linux") ''
      icd=/run/opengl-driver/share/vulkan/icd.d/radeon_icd.x86_64.json
      if [[ $1 == gpu ]]; then
        if [[ -r "$icd" && ":''${VK_DRIVER_FILES-$icd}:" == *":$icd:"* ]] &&
          devices=$(VK_DRIVER_FILES="$icd" "''${offline[@]}" ${pkgs.coreutils}/bin/env -u DISPLAY -u WAYLAND_DISPLAY ${pkgs.vulkan-tools}/bin/vulkaninfo --summary 2>/dev/null) &&
          [[ $devices == *DRIVER_ID_MESA_RADV* ]]; then
          ${pkgs.gawk}/bin/awk -F ' = ' '/deviceName/ { name=$2; n++ } END { if (n == 1) print name }' <<<"$devices"
        fi
        exit 0
      fi
      if [[ -n "''${JIVE_STUDIO_ASR_GPU-}" && $1 == prepare ]]; then
        export VK_DRIVER_FILES="$icd" LD_LIBRARY_PATH="${gpu}/lib"
      fi
    ''}
    [[ $1 != gpu ]] || exit 0
    exec ${pkgs.lib.optionalString isLinux ''"''${offline[@]}"''} ${recogniser}/bin/transcribe "$@"
  '';
in
pkgs.buildGoModule (
  common
  // {
    pname = "jive-studio";
    subPackages = [ "cmd/jive-studio" ];
    nativeBuildInputs = [
      pkgs.pkg-config
      pkgs.makeWrapper
    ]
    ++ pkgs.lib.optional isLinux pkgs.copyDesktopItems;
    buildInputs = [ soxr ];
    passthru = {
      inherit
        ffmpeg-statigo
        soxr
        transcribe
        videoDrivers
        ;
    };
    desktopItems = pkgs.lib.optional isLinux (
      pkgs.makeDesktopItem {
        name = "jive-studio";
        desktopName = "Jive Studio";
        icon = "jive-studio";
        startupWMClass = "jive-studio";
        exec = "jive-studio %F";
        categories = [
          "AudioVideo"
          "Audio"
          "AudioVideoEditing"
        ];
      }
    );
    postInstall = ''
      ${pkgs.lib.optionalString isLinux ''
        install -Dm644 pages/icon.svg "$out/share/icons/hicolor/scalable/apps/jive-studio.svg"
      ''}
      wrapProgram "$out/bin/jive-studio" \
        --set JIVE_STUDIO_TRANSCRIBE ${transcribe} \
        ${pkgs.lib.optionalString isLinux "--prefix PATH : ${pkgs.zenity}/bin --run ${pkgs.lib.escapeShellArg videoDrivers}"}
      bash packaging/notices.sh "$out/share/doc/jive-studio" ${cpu}/share/doc/crispasr
      cp ${soxr.src} "$out/share/doc/jive-studio/${soxr.src.name}"
    '';
    # Ebitengine loads these libraries at runtime, so keep them on the search path.
    env.NIX_LDFLAGS = pkgs.lib.optionalString pkgs.stdenv.hostPlatform.isLinux "-rpath ${pkgs.lib.makeLibraryPath runtime}";
    dontPatchELF = true;
    meta.mainProgram = "jive-studio";
    ldflags = [
      "-s"
      "-w"
      "-X main.version=${version}"
    ];
  }
)
