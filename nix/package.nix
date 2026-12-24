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
  inherit (pkgs.stdenv.hostPlatform) isLinux system;
  radv = system == "x86_64-linux";
  crispasr = import ./crispasr.nix { inherit pkgs; };
  runtime = import ./lib/go-ebitengine-runtime.nix { inherit pkgs; } ++ [
    pkgs.gtk3
    pkgs.vulkan-loader
  ];
  desktopFlags =
    pkgs.lib.optionals isLinux [
      "-X main.mesaBin=${pkgs.mesa-demos}/bin"
      "-X main.gtkData=${pkgs.gtk3}/share/gsettings-schemas/${pkgs.gtk3.name}:${pkgs.adwaita-icon-theme}/share"
      "-X main.vaDrivers=/run/opengl-driver/lib/dri${pkgs.lib.optionalString radv ":${pkgs.intel-media-driver}/lib/dri"}"
    ]
    ++ pkgs.lib.optional radv "-X main.vplDrivers=${pkgs.vpl-gpu-rt}/lib";
in
pkgs.buildGoModule {
  pname = "jive-studio";
  inherit version;
  src = self;
  # go mod vendor omits Statigo's C headers and static library.
  proxyVendor = true;
  vendorHash = "sha256-kqv1w/wmc0lM0O1eKm7B34Ba+eycwv7ziTIaMvs2lNA=";
  postPatch = ''
    mkdir -p third_party
    ln -sfnT ${ffmpeg-statigo} third_party/ffmpeg-statigo
  '';
  subPackages = [ "cmd/jive-studio" ];
  tags = [ "crispasr" ] ++ pkgs.lib.optional radv "radv";
  nativeBuildInputs = [
    pkgs.pkg-config
  ]
  ++ pkgs.lib.optionals isLinux [
    pkgs.copyDesktopItems
    pkgs.addDriverRunpath
  ];
  buildInputs = [
    soxr
    crispasr
  ]
  ++ pkgs.lib.optional radv pkgs.vulkan-headers;
  preBuild = ''
    export CGO_LDFLAGS="$(<${crispasr}/lib/ldflags)"
  '';
  passthru = {
    inherit
      ffmpeg-statigo
      soxr
      crispasr
      desktopFlags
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
    bash packaging/notices.sh "$out/share/doc/jive-studio" ${crispasr}/share/doc/crispasr
    cp ${soxr.src} "$out/share/doc/jive-studio/${soxr.src.name}"
  '';
  # Studio loads GTK, graphics and audio libraries at runtime.
  env.NIX_LDFLAGS = pkgs.lib.optionalString isLinux "-rpath ${pkgs.lib.makeLibraryPath runtime}";
  dontPatchELF = true;
  postFixup = pkgs.lib.optionalString isLinux ''
    addDriverRunpath "$out/bin/jive-studio"
  '';
  meta.mainProgram = "jive-studio";
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ]
  ++ desktopFlags;
}
