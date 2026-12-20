{ pkgs, self, ... }:
let
  version =
    if builtins.pathExists ./version then
      pkgs.lib.trim (builtins.readFile ./version)
    else if self.sourceInfo ? shortRev then
      "0.0.0-${self.sourceInfo.shortRev}"
    else
      "dev";

  statigoSrc = pkgs.fetchFromGitHub {
    owner = "linuxmatters";
    repo = "ffmpeg-statigo";
    rev = "be64a644da808f433d03b56b24b7d094ec39f3c5";
    hash = "sha256-U+QYeX6ws02k1kQp8vsxM9K1lmv2IUGsg3RFLGz9aFQ=";
  };
  statigoVersion = "8.1.3.0";
  inherit (pkgs.stdenv.hostPlatform.go) GOOS GOARCH;
  libffmpeg = pkgs.fetchurl {
    url = "https://github.com/linuxmatters/ffmpeg-statigo/releases/download/lib-${statigoVersion}/ffmpeg-embedded-${GOOS}-${GOARCH}.tar.gz";
    hash =
      {
        x86_64-linux = "sha256-Ivgz8maWg1tVveqV1grQre28OFYlVkofTllIqf07VrI=";
        aarch64-linux = "sha256-xSesjQIQO1Z6VNrWmVvOAwhqkaQ+E0qaoTusmnVAb3A=";
        aarch64-darwin = "sha256-Onbh/iopZy80y598KN/pXROTCiOWdPIanQgzd7y/pW4=";
      }
      .${pkgs.stdenv.hostPlatform.system};
  };
  ffmpeg-statigo = pkgs.runCommand "ffmpeg-statigo-${statigoVersion}" { } ''
    mkdir "$out"
    cp -r ${statigoSrc}/* "$out/"
    chmod u+w "$out/lib"
    tar -xzf ${libffmpeg} -C "$out/lib"
  '';
  runtime = import ./lib/go-ebitengine-runtime.nix { inherit pkgs; };
in
pkgs.buildGoModule {
  pname = "jive-studio";
  inherit version;
  src = self;
  # go mod vendor omits Statigo's C headers and static library.
  proxyVendor = true;
  vendorHash = "sha256-KseN/Nco46Zf5urOI0/vx0c8Zu7DbZ2z4QMpsWB9Kf0=";
  subPackages = [ "cmd/jive-studio" ];
  tags = [ "embedded" ];
  nativeBuildInputs = [ pkgs.pkg-config ];
  buildInputs = [ pkgs.soxr ];
  passthru = { inherit ffmpeg-statigo; };
  postPatch = ''
    mkdir -p third_party
    ln -sfnT ${ffmpeg-statigo} third_party/ffmpeg-statigo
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
