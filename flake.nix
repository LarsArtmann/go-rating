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

          # The package is built once; its goModules output is the fixed point
          # every check below shares.
          goRating = (pkgs.buildGoModule.override { go = goPkg; }) {
            pname = "go-rating";
            version = "0.1.0";
            inherit src;
            # With proxyVendor the goModules output of buildGoModule (see
            # pkgs/build-support/go/module.nix of the pinned nixpkgs) is the
            # content of $GOPATH/pkg/mod/cache/download, the download half of a
            # Go module cache, instead of a vendor/ tree. Only that layout can
            # be handed to the checks as GOMODCACHE.
            proxyVendor = true;
            # Harvested from the hash mismatch message of a build.
            vendorHash = "sha256-BY7r9uSHQVaChZCKk1nUJev3RFO8Pi3zQ5oN7wOdVE8=";
            # The test check runs the tests.
            doCheck = false;
            meta = {
              description = "Rating algorithms for Go, each one verified against its published reference";
              homepage = "https://github.com/larsartmann/go-rating";
              license = lib.licenses.mit;
              maintainers = [ lib.maintainers.larsartmann ];
              platforms = pkgs.go_1_27.meta.platforms;
            };
          };

          mkApp = name: description: runtimeInputs: text: {
            type = "app";
            program = "${
              pkgs.writeShellApplication {
                inherit name runtimeInputs text;
              }
            }/bin/${name}";
            meta.description = description;
          };

          # Every check that compiles Go needs a C compiler: the dependency
          # closure reaches net/http, and its net package is built with cgo
          # while CGO_ENABLED has its default of 1.
          goCheckInputs = [
            goPkg
            pkgs.stdenv.cc
          ];

          mkCheck =
            name: nativeBuildInputs: script:
            pkgs.runCommand "go-rating-${name}" { inherit nativeBuildInputs; } ''
              export GOWORK=off
              export GOCACHE="$TMPDIR/go-cache"
              export GOTOOLCHAIN=local
              # go writes lock and hash files next to the downloaded zips, so
              # the module cache gets a writable copy of the goModules output in
              # its original place under GOMODCACHE/cache/download.
              export GOMODCACHE="$TMPDIR/go/pkg/mod"
              mkdir -p "$GOMODCACHE/cache"
              cp -r ${goRating.goModules} "$GOMODCACHE/cache/download" && chmod -R u+w "$GOMODCACHE/cache"
              export GOFLAGS=-mod=mod
              export GOPROXY=off
              export GOSUMDB=off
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
              # Same wrap width as formatters.settings.golines.max-len in .golangci.yml.
              golines = {
                enable = true;
                maxLength = 120;
              };
              nixfmt.enable = true;
            };
          };

          checks = {
            format = config.treefmt.build.check self;

            build = mkCheck "build" goCheckInputs ''
              go build ./...
            '';

            test = mkCheck "test" goCheckInputs ''
              go test ./... -count=1
            '';

            # -race needs cgo for linking as well.
            test-race = mkCheck "test-race" goCheckInputs ''
              go test ./... -race -count=1
            '';

            vet = mkCheck "vet" goCheckInputs ''
              go vet ./...
            '';

            lint = mkCheck "lint" (goCheckInputs ++ [ pkgs.golangci-lint ]) ''
              export GOLANGCI_LINT_CACHE="$TMPDIR/golangci-lint-cache"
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

            function-budget = mkCheck "function-budget" [ goPkg ] ''
              files=$(find "$PWD" -name '*.go' -not -name '*_test.go' | sort)
              mkdir functionbudget
              cat > functionbudget/go.mod <<'EOF'
              module functionbudget

              go 1.27
              EOF
              cat > functionbudget/main.go <<'EOF'
              package main

              import (
                "fmt"
                "go/ast"
                "go/parser"
                "go/token"
                "os"
              )

              func main() {
                found := 0
                for _, path := range os.Args[1:] {
                  set := token.NewFileSet()
                  file, err := parser.ParseFile(set, path, nil, 0)
                  if err != nil {
                    fmt.Println(path, err)
                    found++

                    continue
                  }

                  for _, decl := range file.Decls {
                    fn, ok := decl.(*ast.FuncDecl)
                    if !ok || fn.Body == nil {
                      continue
                    }

                    start := set.Position(fn.Pos())
                    lines := set.Position(fn.End()).Line - start.Line + 1
                    if lines > 30 {
                      fmt.Printf("%s:%d: %s is %d lines (budget is under 30)\n", path, start.Line, fn.Name.Name, lines)
                      found++
                    }
                  }
                }

                if found > 0 {
                  os.Exit(1)
                }
              }
              EOF
              (cd functionbudget && GOWORK=off GOFLAGS=-mod=mod GOPROXY=off go run . $files)
              [ $? -eq 0 ] || exit 1
            '';
          };

          packages.default = goRating;

          devShells.default = pkgs.mkShellNoCC {
            packages = [
              goPkg
              pkgs.golangci-lint
              pkgs.gopls
              pkgs.lychee
            ];

            GOWORK = "off";

            shellHook = ''
              echo "go-rating dev shell: $(go version)"
            '';
          };

          apps = {
            test = mkApp "test" "Runs the tests of every package once, bypassing the test cache." [ goPkg ] ''
              go test ./... -count=1 "$@"
            '';

            test-race = mkApp "test-race" "Runs the tests of every package with the race detector." [ goPkg ] ''
              go test ./... -race -count=1 "$@"
            '';

            build = mkApp "build" "Compiles every package of the module." [ goPkg ] ''
              go build ./... "$@"
            '';

            vet = mkApp "vet" "Runs go vet on every package of the module." [ goPkg ] ''
              go vet ./... "$@"
            '';

            lint =
              mkApp "lint" "Runs golangci-lint with the repository configuration."
                [
                  goPkg
                  pkgs.golangci-lint
                ]
                ''
                  golangci-lint run ./... "$@"
                '';

            coverage =
              mkApp "coverage" "Tests every package with atomic coverage and prints the per-function coverage."
                [ goPkg ]
                ''
                  go test ./... -covermode=atomic -coverprofile=coverage.out "$@"
                  go tool cover -func=coverage.out
                '';
          };
        };
    };
}
