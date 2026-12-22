{
  description = "Jive Studio";

  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";

  outputs =
    { self, nixpkgs, ... }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-darwin"
        "aarch64-linux"
      ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
          package = import ./nix/package.nix { inherit pkgs self; };
        in
        {
          ${package.pname} = package;
          inherit (package) ffmpeg-statigo;
          default = package;
        }
      );
      devShells = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
          studio = self.packages.${system}.default;
        in
        {
          default = pkgs.mkShell {
            shellHook = import ./nix/hooks.nix { inherit pkgs; } + ''
              if [[ -f go.mod && ! -L third_party ]] && grep -Fxq 'module github.com/linuxmatters/jive-studio' go.mod; then
                export JIVE_STUDIO_ROOT="$PWD"
                mkdir -p third_party
                statigo_link=third_party/ffmpeg-statigo
                if [[ ! -e $statigo_link && ! -L $statigo_link ]] ||
                   [[ -L $statigo_link && $(readlink "$statigo_link") == ${builtins.storeDir}/*-ffmpeg-statigo-* ]]; then
                  ln -sfnT ${self.packages.${system}.ffmpeg-statigo} "$statigo_link"
                fi
                unset statigo_link
              fi
            '';
            JIVE_STUDIO_VULKAN_LIB = pkgs.lib.optionalString pkgs.stdenv.hostPlatform.isLinux "${pkgs.vulkan-loader}/lib";
            JIVE_STUDIO_TAGS = pkgs.lib.concatStringsSep "," studio.tags;
            JIVE_STUDIO_LDFLAGS = toString studio.desktopFlags;
            JIVE_STUDIO_CRISPASR = studio.crispasr;
            # Go caches cgo objects even when pkg-config starts returning a different library.
            CGO_LDFLAGS = "-L${studio.soxr}/lib";
            NIX_LDFLAGS = studio.NIX_LDFLAGS;
            packages =
              with pkgs;
              [
                actionlint
                gh
                just
                pkg-config
                studio.soxr
              ]
              ++ (pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [
                python3
                util-linux
                vulkan-loader
                vulkan-tools
                vulkan-headers
              ])
              ++ import ./nix/loader.nix { inherit pkgs; };
          };
        }
      );
    };
}
