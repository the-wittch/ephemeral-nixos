# nix build path:.#iso
{
  config,
  inputs,
  lib,
  withSystem,
  ...
}:
let
  # the config release's design tokens, which the screens' colours (installer/theme.go) are tested
  # against, so the console shows the same ones
  tokens = lib.importJSON "${inputs.ephemeral}/modules/branding/tokens.json";
  hex = c: lib.removePrefix "#" c.dark;
  t = name: hex tokens.terminal.${name};
  s = name: hex tokens.surfaces.${name};

  live =
    { config, pkgs, ... }:
    let
      installer = withSystem pkgs.stdenv.hostPlatform.system ({ config, ... }: config.packages.installer);

      install = pkgs.writeShellApplication {
        name = "ephemeral-install";
        text = ''
          exec sudo ${lib.getExe installer} "$@"
        '';
      };
    in
    {
      system.nixos.distroName = "Ephemeral Nix";

      # 24px Terminus keeps the installer readable on large screens
      console.font = "ter-v24n";
      console.packages = [ pkgs.terminus_font ];

      # the slots theme.go's 16-colour numbers name. Slot 8 is both dim text and a selected
      # row's background there, so it's faint: dim text has to stay readable, and the selected
      # row also has the cursor in the accent
      console.colors = [
        (s "background")
        (t "critical")
        (t "success")
        (t "warning")
        (t "brandSecondary")
        (t "brandPrimary")
        (t "brandHighlight")
        (s "text")
        (t "faint")
        (t "critical")
        (t "success")
        (t "warning")
        (t "brandSecondary")
        (t "brandPrimary")
        (t "brandHighlight")
        (t "muted")
      ];

      environment.etc."ephemeral-nixos".source = "${installer}/share/ephemeral-nixos";
      environment.etc."ephemeral-nixos-lists".source = "${installer}/share/ephemeral-nixos-lists";
      environment.systemPackages = [
        install
        pkgs.git
      ];

      services.getty.helpLine = lib.mkForce ''

        Run `ephemeral-install` to install Ephemeral Nix. `nmtui` sets up Wi-Fi.
      '';
      programs.bash.loginShellInit = ''
        if [ "$(tty)" = /dev/tty1 ] && [ -z "''${EPHEMERAL_INSTALL_SHOWN:-}" ]; then
          export EPHEMERAL_INSTALL_SHOWN=1
          # the font above is skipped at boot when the display's driver comes up after it
          setfont ${config.console.font} 2>/dev/null || true
          # too few columns for the installer on a small screen, so the kernel's smaller font there
          read -r _ cols < <(stty size) || true
          [ "''${cols:-80}" -ge 80 ] || setfont 2>/dev/null || true
          ephemeral-install || true
        fi
      '';
    };
  image =
    { config, pkgs, ... }:
    let
      splash =
        width: height:
        pkgs.runCommand "ephemeral-splash-${toString width}.png"
          {
            nativeBuildInputs = [ pkgs.librsvg ];
            FONTCONFIG_FILE = pkgs.makeFontsConf { fontDirectories = [ pkgs.jetbrains-mono ]; };
          }
          ''
            rsvg-convert -w ${toString width} -h ${toString height} ${
              inputs.ephemeral.packages.${pkgs.stdenv.hostPlatform.system}.wallpaper
            } -o $out
          '';
    in
    {
      imports = [ "${inputs.nixpkgs}/nixos/modules/installer/cd-dvd/installation-cd-minimal.nix" ];

      nixpkgs.hostPlatform = "x86_64-linux";
      image.baseName = lib.mkForce "ephemeral-nix-${config.system.nixos.release}";
      isoImage = {
        volumeID = "EPHEMERAL_NIX";
        splashImage = splash 800 600;
        efiSplashImage = splash 1920 1080;
        grubTheme = null;
      };
    };
  system = inputs.nixpkgs.lib.nixosSystem {
    modules = [
      image
      config.flake.modules.nixos.iso
    ];
  };
  iso = system.config;
in
{
  flake.modules.nixos.iso = live;

  perSystem =
    { pkgs, ... }:
    {
      packages.iso = iso.system.build.isoImage;

      # test VMs turn Wi-Fi off, so the install test can't check it
      checks.iso-eval =
        assert lib.assertMsg iso.networking.networkmanager.enable "the ISO lost NetworkManager";
        assert lib.assertMsg iso.networking.wireless.enable
          "the ISO lost wpa_supplicant, which NetworkManager needs for Wi-Fi";
        assert lib.assertMsg (iso.environment.etc ? "ephemeral-nixos") "the ISO lost the installer scripts";
        assert lib.assertMsg (
          iso.environment.etc ? "ephemeral-nixos-lists"
        ) "the ISO lost the keyboard and language lists";
        assert lib.assertMsg (lib.any (
          p: p.name or "" == "ephemeral-install"
        ) iso.environment.systemPackages) "the ISO lost ephemeral-install";
        pkgs.runCommand "iso-eval" { } "touch $out";
    };
}
