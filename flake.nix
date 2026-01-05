{
  inputs.nixpkgs.url = "github:nixos/nixpkgs";

  outputs = {nixpkgs, ...}: let
    system = "x86_64-linux";
    pkgs = import nixpkgs {
      inherit system;
      config = {
        allowUnfree = true;
      };
      overlays = [(final: prev: {cockroachdb = prev.callPackage ./cockroachdb.nix {};})];
    };
  in {
    devShells.${system}.default = pkgs.mkShell {
      packages = with pkgs; [
        # Backend
        go
        gopls
        cockroachdb

        # Frontend
        bun
        vtsls
        vue-language-server
        vscode-json-languageserver
        vscode-langservers-extracted
        tailwindcss-language-server
      ];
    };
  };
}
