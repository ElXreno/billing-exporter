{
  description = "Go-Nix";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };

    # Development
    devshell = {
      url = "github:numtide/devshell";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{ flake-parts, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      imports = [
        ./nix/devshell/flake-module.nix
      ];

      perSystem =
        { pkgs, ... }:
        let
          name = "billing-exporter";
          billing-exporter = pkgs.buildGoModule {
            pname = name;
            version = "0.1.0";
            src = ./.;

            vendorHash = "sha256-nZu9e6jKHZ2ndhWCjIbrGjy7qRBOsdrteM10btV6+qo=";
          };

          dockerImage = pkgs.dockerTools.streamLayeredImage {
            inherit name;
            tag = "${inputs.self.lastModifiedDate}-${inputs.self.shortRev or "dirty"}";
            maxLayers = 125;
            config = {
              Cmd = [
                "${billing-exporter}/bin/billing-exporter"
              ];
            };
          };
        in
        {
          packages = {
            billing-exporter = billing-exporter;
            billing-exporter-docker-image = dockerImage;
            default = billing-exporter;
          };

          apps = {
            billing-exporter = {
              type = "app";
              program = "${billing-exporter}/bin/${name}";
            };
            billing-exporter-docker-image = {
              type = "app";
              program = "${dockerImage}";
            };
          };
        };
    };
}
