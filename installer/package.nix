{
  lib,
  buildGoModule,
  makeWrapper,
  runCommand,
  gawk,
  bash,
  coreutils,
  gnugrep,
  gnused,
  systemd,
  util-linux,
  mkpasswd,
  nix,
  pciutils,
  networkmanager,
  kbd,
  ckbcomp,
  xkeyboard-config,
  glibcLocales,
  # the snowflake on the welcome screen, the config's welcome-logo package
  logo,
  version,
  # flake.nix, flake.lock and scripts/, which install.sh copies and runs
  source,
  # the settings rules, from the config release this installer pins
  contract,
  # what the config says about each value in testdata/validation.json, for the tests
  verdicts,
  # the config's design tokens, which theme.go's colours are tested against
  tokens,
}:
let
  # copies, so it doesn't carry all of glibcLocales and xkeyboard-config
  lists = runCommand "ephemeral-nixos-lists" { } ''
    mkdir $out
    cp ${xkeyboard-config}/share/X11/xkb/rules/base.lst $out/base.lst
    grep '\.UTF-8/UTF-8' ${glibcLocales}/share/i18n/SUPPORTED > $out/locales
  '';
in
buildGoModule {
  pname = "ephemeral-install";
  inherit version;

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./go.mod
      ./go.sum
      ./testdata
      (lib.fileset.fileFilter (f: f.hasExt "go") ./.)
    ];
  };
  vendorHash = "sha256-SrgBd+Kqtd16g9enhR+Dj53iOpqS8roofuzkX+zY/AE=";
  # the module is ephemeral-install, so the binary is named that; internal/early is a library
  subPackages = [ "." ];

  env.CGO_ENABLED = "0";
  ldflags = [ "-X main.version=v${version}" ];
  preCheck = ''
    export EPHEMERAL_CONTRACT=${contract} EPHEMERAL_VERDICTS=${verdicts} EPHEMERAL_TOKENS=${tokens}
    # one test compares the settings.json install.sh writes, with nix and no store
    export EPHEMERAL_SCRIPTS=${source}/scripts NIX_REMOTE=dummy:// NIX_CONFIG="experimental-features = nix-command"
  '';
  nativeBuildInputs = [ makeWrapper ];
  nativeCheckInputs = [ nix ];

  postInstall = ''
    mkdir -p $out/share
    cp -r ${source} $out/share/ephemeral-nixos
    ln -s ${lists} $out/share/ephemeral-nixos-lists
    wrapProgram $out/bin/ephemeral-install \
      --set-default EPHEMERAL_LOGO ${logo} \
      --set-default EPHEMERAL_CONTRACT ${contract} \
      --prefix PATH : ${
        # the screens run some of common.sh (nvidia_gpu, fingerprint_reader, disk_identity)
        lib.makeBinPath [
          bash
          coreutils
          gawk
          gnugrep
          gnused
          systemd
          util-linux
          mkpasswd
          pciutils
          networkmanager
          kbd
          ckbcomp
        ]
      }
  '';

  meta = {
    description = "The Ephemeral Nix installer's screens, in front of scripts/install.sh";
    mainProgram = "ephemeral-install";
  };
}
