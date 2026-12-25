{ config, lib, pkgs, ... }:

let
  cfg = config.services.searup;
in
{
  options.services.searup = {
    enable = lib.mkEnableOption "SearUp metasearch engine";
    package = lib.mkOption {
      type = lib.types.package;
      default = pkgs.searup or (throw "provide package");
      description = "SearUp package to use.";
    };
    listenAddress = lib.mkOption {
      type = lib.types.str;
      default = "127.0.0.1:8080";
      description = "Address and port to listen on.";
    };
    configFile = lib.mkOption {
      type = lib.types.nullOr lib.types.path;
      default = null;
      description = "Path to engines.yaml. Defaults to the bundled config.";
    };
    trustedProxies = lib.mkOption {
      type = lib.types.str;
      default = "";
      description = "Comma-separated trusted proxy IPs/CIDRs (SEARUP_TRUSTED_PROXIES).";
    };
    openFirewall = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Open the firewall for the listen port.";
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.searup = {
      description = "SearUp metasearch engine";
      wantedBy = [ "multi-user.target" ];
      after = [ "network.target" ];
      serviceConfig = {
        DynamicUser = true;
        ExecStart = "${cfg.package}/bin/searup -addr ${cfg.listenAddress}" + lib.optionalString (cfg.configFile != null) " -config ${cfg.configFile}";
        Restart = "on-failure";
        ProtectSystem = "strict";
        NoNewPrivileges = true;
        PrivateTmp = true;
      };
      environment = lib.optionalAttrs (cfg.trustedProxies != "") {
        SEARUP_TRUSTED_PROXIES = cfg.trustedProxies;
      };
    };

    networking.firewall.allowedTCPPorts = lib.mkIf cfg.openFirewall [
      (lib.toInt (lib.last (lib.splitString ":" cfg.listenAddress)))
    ];
  };
}