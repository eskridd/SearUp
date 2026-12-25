# Nix / NixOS

Run directly:

```sh
nix run github:eskridd/SearUp
```

Flake usage:

```nix
{
  inputs.searup.url = "github:eskridd/SearUp";
  outputs = { self, nixpkgs, searup, ... }: {
    nixosConfigurations.host = nixpkgs.lib.nixosSystem {
      modules = [
        searup.nixosModules.default
        {
          services.searup.enable = true;
          services.searup.listenAddress = "0.0.0.0:8080";
          services.searup.openFirewall = true;
        }
      ];
    };
  };
}
```