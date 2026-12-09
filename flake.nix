{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";
    flake-parts.url = "github:hercules-ci/flake-parts";
    flake-parts.inputs.nixpkgs-lib.follows = "nixpkgs";
    elliebytes.url = "github:EllieBytes/flake";
    elliebytes.inputs.nixpkgs.follows = "nixpkgs";
  };

  outputs = inputs@{ flake-parts, elliebytes, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "x86_64-linux"
        # I can't verify these work. Anyone who wishes to test may!
        # "aarch64-linux"
        # "aarch64-darwin"
        # "x86_64-darwin"
      ];

      perSystem = { config, pkgs, system, ... }: {
        devShells.default = elliebytes.devShells."${system}".golang;

        packages.scurryfunge =
          let
            goos = pkgs.stdenv.hostPlatform.go.GOOS;
            goarch = pkgs.stdenv.hostPlatform.go.GOARCH;
          in pkgs.buildGoModule {
            pname = "scurryfunge";
            version = "0.1.0";
            src = ./.;
            vendorHash = "sha256-8x+QnPY5qc/i4Xqhaw7Gqjlt/zjeUCoQ1ayEqU08U9I=";

            env = {
              CGO_ENABLED = 0;
              GOOS = goos;
              GOARCH = goarch;
            };

            buildPhase = ''
              runHook preBuild
              make build
              runHook postBuild
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p "$out/bin"
              cp "./dist/$GOOS-$GOARCH/scurryfunge" "$out/bin"
              runHook postInstall
            '';
          };
      };
    };
}
