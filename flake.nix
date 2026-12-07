{
  description = "go-rating — Rating algorithms for Go, each one verified against its published reference";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      self,
      flake-parts,
      treefmt-nix,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      imports = [
        treefmt-nix.flakeModule
      ];

      perSystem =
        {
          config,
          lib,
          pkgs,
          ...
        }:
        let
          # go.mod says `go 1.27`: build and check with exactly this toolchain.
          goPkg = pkgs.go_1_27;

          src = lib.fileset.toSource {
            root = ./.;
            fileset = lib.fileset.gitTracked ./.;
          };

          mkApp = name: runtimeInputs: text: {
            type = "app";
            program = "${
              pkgs.writeShellApplication {
                inherit name runtimeInputs text;
              }
            }/bin/${name}";
          };

          mkCheck =
            name: nativeBuildInputs: script:
            pkgs.runCommand "go-rating-${name}" { inherit nativeBuildInputs; } ''
              export GOWORK=off
              export GOCACHE="$TMPDIR/go-cache"
              cp -r ${src} src && chmod -R u+w src && cd src
              ${script}
              touch $out
            '';
        in
        {
          treefmt = {
            projectRootFile = "go.mod";
            programs = {
              gofumpt.enable = true;
              goimports.enable = true;
              golines.enable = true;
              nixfmt.enable = true;
            };
          };

          checks = {
            format = config.treefmt.build.check self;

            build = mkCheck "build" [ goPkg ] ''
              go build ./...
            '';

            test = mkCheck "test" [ goPkg ] ''
              go test ./... -count=1
            '';

            test-race = mkCheck "test-race" [ goPkg ] ''
              go test ./... -race -count=1
            '';

            vet = mkCheck "vet" [ goPkg ] ''
              go vet ./...
            '';

            lint = mkCheck "lint" [
              goPkg
              pkgs.golangci-lint
            ] ''
              ${pkgs.golangci-lint}/bin/golangci-lint run ./...
            '';

            line-budget = mkCheck "line-budget" [ goPkg ] ''
              failed=0
              while IFS= read -r file; do
                lines=$(wc -l < "$file")
                if [ "$lines" -ge 300 ]; then
                  echo "$file: $lines lines (budget is under 300)"
                  failed=1
                fi
              done < <(shopt -s globstar nullglob; printf '%s\n' **/*.go | sort)
              [ "$failed" -eq 0 ] || exit 1
            '';
          };

          packages.default = (pkgs.buildGoModule.override { go = goPkg; }) {
            pname = "go-rating";
            version = "0.1.0";
            inherit src;
            vendorHash = null;
            doCheck = false;
            meta = {
              description = "Rating algorithms for Go, each one verified against its published reference";
              homepage = "https://github.com/larsartmann/go-rating";
              license = lib.licenses.mit;
              maintainers = [ lib.maintainers.larsartmann ];
              platforms = pkgs.go_1_27.meta.platforms;
            };
          };

          devShells.default = pkgs.mkShellNoCC {
            packages = [
              goPkg
              pkgs.golangci-lint
              pkgs.gopls
            ];

            GOWORK = "off";

            shellHook = ''
              echo "go-rating dev shell: $(go version)"
            '';
          };

          apps = {
            test = mkApp "test" [ goPkg ] ''
              go test ./... -count=1 "$@"
            '';

            test-race = mkApp "test-race" [ goPkg ] ''
              go test ./... -race -count=1 "$@"
            '';

            build = mkApp "build" [ goPkg ] ''
              go build ./... "$@"
            '';

            vet = mkApp "vet" [ goPkg ] ''
              go vet ./... "$@"
            '';

            lint = mkApp "lint" [
              goPkg
              pkgs.golangci-lint
            ] ''
              golangci-lint run ./... "$@"
            '';

            coverage = mkApp "coverage" [ goPkg ] ''
              go test ./... -covermode=atomic -coverprofile=coverage.out "$@"
              go tool cover -func=coverage.out
            '';
          };
        };
    };
}
