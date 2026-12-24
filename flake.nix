{
  description = "An Ephemeral Nix machine";

  inputs = {
    ephemeral.url = "github:the-wittch/ephemeral-nixos-config/873878f1b7d7bd7688e0756b441bcbf8df33c965";
    # the installer runs nixpkgs tools by name
    nixpkgs.follows = "ephemeral/nixpkgs";
  };

  outputs =
    inputs:
    inputs.ephemeral.lib.mkFlake {
      inherit inputs;
      root = ./.;
    };
}
