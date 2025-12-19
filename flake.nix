{
  description = "A simple flake using sfdx-nix and apex-jorje-lsp.jar";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    { nixpkgs, flake-utils, ... }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
        };
      in
    {
      devShells.default = pkgs.mkShell {
        name = "golang-aoc";
        buildInputs = with pkgs; [
          go
          gopls
        ];
        shellHook = ''
          export PROMPT_SUFFIX="(nix)"
          export SHELL=/run/current-system/sw/bin/zsh

          export GOPATH=/tmp/aoc/.gopath
          export GOBIN=$GOPATH/bin
          export PATH=$GOBIN:$PATH
        '';
      };
    });
}
