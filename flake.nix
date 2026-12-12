{
  description = "Client for the hush-hush secrets object store";

  inputs = {
    # go.mod pins go 1.27.2 - only available as the pkgs.go_1_27 attribute
    # here, not the default pkgs.go (1.26.7 on this channel at the time
    # this was written). Pin nixpkgs to whatever channel actually carries
    # the toolchain version this repo needs, not reflexively the latest
    # stable release (rules/packaging.md).
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages.default = (pkgs.buildGoModule.override { go = pkgs.go_1_27; }) {
          pname = "hush-hush-cli";
          version = self.shortRev or self.dirtyShortRev or "dev";
          src = ./.;

          # Resolved by actually building, not guessed - there's no way to
          # compute it without one (rules/packaging.md).
          vendorHash = "sha256-lFGpCua2vmTIs6Eyt0FTd6/XBG4SuMGQZ6LMotKvEhI=";

          subPackages = [ "cmd/hush-hush-cli" ];

          ldflags = [
            "-s"
            "-w"
            "-X main.version=${self.shortRev or self.dirtyShortRev or "dev"}"
          ];

          nativeBuildInputs = [ pkgs.installShellFiles ];

          # Same shape goreleaser's own before.hooks uses: generate man
          # pages by running the freshly built binary against its own
          # hidden `man <dir>` command, then installShellFiles picks up
          # the result. Only safe because a flake builds natively per
          # system (no cross-compilation) - running the just-built binary
          # during the build is fine for the same reason it's fine in a
          # goreleaser before-hook (rules/packaging.md).
          postInstall = ''
            $out/bin/hush-hush-cli man manpages
            installManPage manpages/hush-hush-cli.1
            installManPage manpages/hush-hush-cli-audit-log.1
            installManPage manpages/hush-hush-cli-audit-log-filters.1
            installManPage manpages/hush-hush-cli-consumer-add.1
            installManPage manpages/hush-hush-cli-consumer-delete.1
            installManPage manpages/hush-hush-cli-consumer-list.1
            installManPage manpages/hush-hush-cli-consumer-update.1
            installManPage manpages/hush-hush-cli-consumer.1
            installManPage manpages/hush-hush-cli-delete.1
            installManPage manpages/hush-hush-cli-edit.1
            installManPage manpages/hush-hush-cli-get.1
            installManPage manpages/hush-hush-cli-health.1
            installManPage manpages/hush-hush-cli-identity.1
            installManPage manpages/hush-hush-cli-init.1
            installManPage manpages/hush-hush-cli-inject.1
            installManPage manpages/hush-hush-cli-list.1
            installManPage manpages/hush-hush-cli-status.1
            installManPage manpages/hush-hush-cli-token-create.1
            installManPage manpages/hush-hush-cli-token-list.1
            installManPage manpages/hush-hush-cli-token-purge.1
            installManPage manpages/hush-hush-cli-token-revoke.1
            installManPage manpages/hush-hush-cli-token-rotate.1
            installManPage manpages/hush-hush-cli-token.1
            installManPage manpages/hush-hush-cli-update.1
            installManPage manpages/hush-hush-cli-used-by.1
          '';

          meta = {
            description = "Client for the hush-hush secrets object store";
            homepage = "https://github.com/alrayyes/hush-hush-cli";
            license = pkgs.lib.licenses.gpl3Only;
            mainProgram = "hush-hush-cli";
            maintainers = [
              {
                name = "Ryan Kes";
                email = "alias+nix@ryankes.eu";
              }
            ];
          };
        };

        apps.default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/hush-hush-cli";
          meta.description = "Client for the hush-hush secrets object store";
        };

        devShells.default = pkgs.mkShell {
          packages = [ pkgs.go_1_27 ];
        };
      }
    );
}
