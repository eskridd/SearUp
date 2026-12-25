{
  description = "SearUp - privacy-respecting self-hosted metasearch engine";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-24.05";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages.default = self.packages.${system}.searup;
        packages.searup = pkgs.buildGoModule {
          pname = "searup";
          version = "0.4.0";
          src = ./.;
          subPackages = [ "cmd/searup" ];
          vendorHash = null; # set after first build: nix build will report the hash
          ldflags = [ "-s" "-w" "-X main.version=0.4.0" ];
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [ go gopls gofumpt ];
        };
      }) // {
      nixosModules.default = import ./nix/module.nix;
    };
}