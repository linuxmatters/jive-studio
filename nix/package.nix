{ pkgs, self, ... }:
let
  version =
    if builtins.pathExists ./version then
      pkgs.lib.trim (builtins.readFile ./version)
    else if self.sourceInfo ? shortRev then
      "0.0.0-${self.sourceInfo.shortRev}"
    else
      "dev";
in
pkgs.buildGoModule {
  pname = "jive-studio";
  inherit version;
  src = self;
  vendorHash = null;
  subPackages = [ "cmd/jive-studio" ];
  meta.mainProgram = "jive-studio";
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];
}
