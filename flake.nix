{
  description = "Colophon terminal ebook reader";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";

  outputs =
    { self, nixpkgs }:
    let
      forAllSystems = nixpkgs.lib.genAttrs [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          version = "0.5.0";
        in
        {
          default = pkgs.buildGoModule {
            pname = "colophon";
            inherit version;
            src = self;
            vendorHash = "sha256-vxCPrn5V3ukaiRRxo45eDf7DHEgdqVdRQafokpPr+dY=";

            subPackages = [ "cmd/colophon" ];
            env.CGO_ENABLED = 0;
            ldflags = [
              "-s"
              "-w"
              "-X main.version=${version}"
            ];

            meta = {
              mainProgram = "colophon";
              description = "Terminal ebook reader with a memory";
              homepage = "https://github.com/aliefe04/colophon";
              license = pkgs.lib.licenses.mit;
            };
          };
        }
      );
    };
}
