{ pkgs }:
let
  inherit (pkgs) lib;
  vulkan = pkgs.stdenv.hostPlatform.system == "x86_64-linux";
  source =
    line:
    let
      fields = lib.splitString " " line;
      repo = builtins.elemAt fields 0;
      rev = builtins.elemAt fields 1;
    in
    {
      name = "${repo}.tar.gz";
      path = pkgs.fetchurl {
        url = "https://api.github.com/repos/CrispStrobe/${repo}/tarball/${rev}";
        sha256 = builtins.elemAt fields 2;
      };
    };
  pins = lib.splitString "\n" (lib.trim (builtins.readFile ../packaging/crispasr.sources));
  archives = pkgs.linkFarm "crispasr-sources" (map source pins);
in
pkgs.stdenv.mkDerivation {
  pname = "crispasr-static";
  version = "0.8.61";
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../packaging/crispasr.sources
      ../packaging/crispasr.sh
      ../packaging/crispasr-loops.patch
      ../packaging/ggml-vulkan.patch
    ];
  };
  nativeBuildInputs = [
    pkgs.cmake
    pkgs.perl
  ]
  ++ lib.optional vulkan pkgs.shaderc
  ++ lib.optional pkgs.stdenv.hostPlatform.isDarwin pkgs.cctools.libtool;
  buildInputs = lib.optionals vulkan [
    pkgs.vulkan-headers
    pkgs.vulkan-loader
    pkgs.spirv-headers
  ];
  dontConfigure = true;
  dontBuild = true;
  installPhase = ''
    export CMAKE_BUILD_PARALLEL_LEVEL="$NIX_BUILD_CORES"
    GGML_VULKAN=${if vulkan then "ON" else "OFF"} bash packaging/crispasr.sh "$out" ${archives}
  '';
}
