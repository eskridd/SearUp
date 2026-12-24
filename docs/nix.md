# Nix packaging

## Building with Nix

SearUp can be built as a Nix package. A minimal derivation:

    { pkgs ? import <nixpkgs> {} }:

    pkgs.buildGoModule {
      pname = "searup";
      version = "0.1.0";
      src = ./.;
      vendorHash = null; # or set the correct hash
      subPackages = [ "cmd/searup" ];
    }

## Finding the binary

After nix-build, the binary is at ./result/bin/searup. If you used --no-out-link, find it in the store:

    find /nix/store -name 'searup' -type f

## Modular usage

To make SearUp modular in NixOS, wrap it in a module:

    { config, lib, pkgs, ... }:

    {
      options.services.searup = {
        enable = lib.mkEnableOption "SearUp metasearch";
        port = lib.mkOption { type = lib.types.port; default = 8080; };
      };

      config = lib.mkIf config.services.searup.enable {
        systemd.services.searup = {
          description = "SearUp metasearch engine";
          after = [ "network.target" ];
          wantedBy = [ "multi-user.target" ];
          serviceConfig = {
            ExecStart = "${pkgs.searup}/bin/searup";
            Restart = "on-failure";
          };
          environment = {
            SEARUP_PORT = toString config.services.searup.port;
          };
        };
      };
    }

## Tips

- Set CGO_ENABLED=0 for a fully static binary.
- Use vendorHash for reproducible builds with dependencies.
- The config/engines.yaml can be overridden at runtime with -config.
EOF