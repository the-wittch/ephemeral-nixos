{
  config,
  inputs,
  lib,
  ...
}:
let
  fixture = ../../tests/install;
  answers = lib.importJSON (fixture + "/settings.json");

  # what install.sh builds, and the same machine with the test driver's backdoor
  plain = config.flake.nixosConfigurations.install-plain.config;
  booted = config.flake.nixosConfigurations.install-booted.config;

  sources =
    let
      collect = input: [ input.outPath ] ++ lib.concatMap collect (lib.attrValues (input.inputs or { }));
    in
    lib.unique (lib.concatMap collect (lib.attrValues inputs));

  # typed into the boot prompt below, so the test fails if disko got anything else; like pw, a
  # string found nowhere else, so finding it anywhere means it leaked
  passphrase = "install-test-passphrase-Hv3k";
  pw = "install-test-password-q7Zr";
in
{
  ephemeral.hosts = {
    install-plain.root = fixture;
    install-booted = {
      root = fixture;
      modules = [ (fixture + "/_instrumentation.nix") ];
    };
  };

  perSystem =
    { pkgs, ... }:
    let
      # what the screens would collect, keyed like settings.json
      answersWith =
        extra:
        pkgs.writeText "answers.json" (
          builtins.toJSON (
            answers
            // {
              inherit passphrase;
              apps = lib.importJSON (fixture + "/apps.json");
              confirmDisk = baseNameOf answers.diskDevice;
              password = pw;
              hardwareConfig = "${fixture}/hardware-configuration.nix";
            }
            // extra
          )
        );
      answersFile = answersWith { };
      # just isn't in the offline store, so this build fails after disko has opened the disk
      answersFailing = answersWith { apps = lib.importJSON (fixture + "/apps.json") ++ [ "just" ]; };
      # a mistake in the config has to stop the install before the disk is touched
      answersBroken = answersWith {
        hardwareConfig = pkgs.writeText "broken-hardware-configuration.nix" "{ this is not nix";
      };
      answersNoKeys = answersWith { sshKeys = [ ]; };
      initrd = "/mnt/persist/etc/ssh/initrd";

      # a network joined with nmtui on the live system
      wifi = pkgs.writeText "home.nmconnection" ''
        [connection]
        id=home
        type=wifi

        [wifi]
        ssid=home
      '';
    in
    {
      checks.install = pkgs.testers.runNixOSTest {
        name = "install";
        # the whole CI step usually takes 18 minutes, building included
        globalTimeout = 1800;
        # the installer profile sets nixpkgs.overlays
        node.pkgsReadOnly = false;

        # the ISO without its image: the same profiles, scripts and live system
        nodes.installer =
          { modulesPath, pkgs, ... }:
          {
            imports = [
              (modulesPath + "/profiles/base.nix")
              (modulesPath + "/profiles/installation-device.nix")
              config.flake.modules.nixos.iso
            ];
            virtualisation = {
              diskImage = "./target.qcow2";
              diskSize = 20 * 1024;
              emptyDiskImages = [
                2048
                # another disk in the machine, which the install must not write to
                64
              ];
              rootDevice = "/dev/vdb";
              fileSystems."/".autoFormat = true;
              useEFIBoot = true;
              memorySize = 6144;
              cores = 4;
            };
            boot.supportedFilesystems = [ "btrfs" ];
            environment.systemPackages = with pkgs; [
              nixos-install-tools
              btrfs-progs
              cryptsetup
              gptfdisk
              # bsdtar, to read the secrets the boot loader puts in the initrd
              libarchive
            ];
            nix.settings = {
              experimental-features = [
                "nix-command"
                "flakes"
              ];
              substituters = lib.mkForce [ ];
              hashed-mirrors = null;
              connect-timeout = 1;
              flake-registry = "";
            };
            system.extraDependencies = [
              plain.system.build.toplevel
              plain.system.build.destroyFormatMount
              booted.system.build.toplevel
            ]
            ++ sources;
          };

        nodes.target = {
          virtualisation = {
            diskImage = "./target.qcow2";
            useBootLoader = true;
            useEFIBoot = true;
            useDefaultFilesystems = false;
            efi.keepVariables = false;
            fileSystems."/" = {
              device = "/dev/disk/by-label/this-is-not-real";
              fsType = "ext4";
            };
            memorySize = 4096;
            cores = 2;
          };
        };

        testScript = ''
          import json

          def unlock_and_boot():
              target.start()
              target.wait_for_console_text("passphrase")
              target.send_console("${passphrase}\n")
              target.wait_for_unit("multi-user.target")

          installer.start()
          installer.wait_for_unit("multi-user.target")

          with subtest("the live system starts the installer, which runs from the read-only store"):
              installer.wait_until_tty_matches("1", "Not connected")
              installer.succeed("test -x /etc/ephemeral-nixos/scripts/install.sh")
              installer.fail("touch /etc/ephemeral-nixos/scripts/install.sh")

          with subtest("a config that doesn't evaluate stops the install before the disk is erased"):
              # partitioning and formatting both write to the start of the disk
              before = installer.succeed("dd if=/dev/vda bs=1M count=64 status=none | sha256sum")
              installer.fail("ephemeral-install --answers ${answersBroken} >&2")
              assert installer.succeed("dd if=/dev/vda bs=1M count=64 status=none | sha256sum") == before, "the disk changed"
              installer.fail("findmnt /mnt")
              installer.fail("test -e /run/ephemeral-install.state")

          with subtest("another disk with an earlier install's partition name stops the install, whatever is set"):
              installer.succeed("sgdisk --new=1:0:0 --change-name=1:disk-main-luks /dev/vdc && udevadm settle")
              installer.succeed("dd if=/dev/urandom of=/dev/vdc1 bs=1M count=8 conv=fsync status=none")
              other = installer.succeed("sha256sum < /dev/vdc")
              installer.fail("ALLOW_SAME_PARTLABELS=1 ephemeral-install --answers ${answersFile} >&2")
              installer.succeed("grep -qF '/dev/vdc has partitions from an earlier Ephemeral Nix install' /tmp/ephemeral-install.log")
              installer.succeed(
                  "env ALLOW_SAME_PARTLABELS=1 bash -c 'source /etc/ephemeral-nixos/scripts/common.sh; ! (validate_partlabels /dev/vda)'"
              )
              assert installer.succeed("dd if=/dev/vda bs=1M count=64 status=none | sha256sum") == before, "the disk changed"
              assert installer.succeed("sha256sum < /dev/vdc") == other, "the other disk changed"
              installer.succeed("sgdisk --change-name=1:other /dev/vdc && udevadm settle")
              other = installer.succeed("sha256sum < /dev/vdc")

          with subtest("a server without SSH keys is refused before anything starts"):
              before = installer.succeed("cat /run/ephemeral-install/pid")
              out = installer.fail("ephemeral-install --answers ${answersNoKeys} 2>&1")
              assert "sshKeys: a server needs at least one" in out, out
              assert installer.succeed("cat /run/ephemeral-install/pid") == before, "install.sh was started"

          with subtest("an install that fails after partitioning leaves the disk open"):
              installer.fail("ephemeral-install --answers ${answersFailing} >&2")
              installer.succeed("findmnt /mnt && test -e /dev/mapper/cryptroot && test -s /run/ephemeral-install.state")

          with subtest("an earlier install left behind by a removed partition table is formatted, not taken over"):
              installer.succeed("/etc/ephemeral-nixos/scripts/install.sh --teardown")
              installer.succeed("sgdisk --zap-all /dev/vda && udevadm settle")
              installer.fail("ephemeral-install --answers ${answersFile} >&2")
              installer.succeed("grep -qF 'files from an earlier install' /tmp/ephemeral-install.log")
              installer.succeed("findmnt /mnt/persist")

          def setup_mode():
              return installer.succeed("od -An -tu1 -j4 -N1 /sys/firmware/efi/efivars/SetupMode-8be4df61-93ca-11d2-aa0d-00e098032b8c").strip()

          with subtest("the installer partitions, encrypts and installs, the passphrase going to disko on stdin"):
              assert setup_mode() == "1", "the installer VM's firmware isn't in Setup Mode"
              installer.succeed("install -D -m 0600 ${wifi} /etc/NetworkManager/system-connections/home.nmconnection")
              installer.succeed("ephemeral-install --answers ${answersFile} >&2")

          with subtest("the other disk is as it was"):
              assert installer.succeed("sha256sum < /dev/vdc") == other, "the install wrote to /dev/vdc"

          # the config checks Limine's signature during the install, so the install passing covers that
          with subtest("with secureBoot, the keys are made on /persist and put in the firmware"):
              installer.succeed("test -s /mnt/persist/var/lib/sbctl/keys/db/db.pem")
              assert setup_mode() == "0", "the keys weren't enrolled"

          with subtest("settings.json and apps.json have the answers, and the fresh-install copy is read-only"):
              got = json.loads(installer.succeed("cat /mnt/persist/etc/nixos/settings.json"))
              want = json.loads('${builtins.toJSON answers}')
              assert got == want, f"settings.json differs:\n{got}\n{want}"
              installer.succeed("cmp ${fixture}/apps.json /mnt/persist/etc/nixos/apps.json")
              installer.succeed("test -s /mnt/var/log/ephemeral-install.log")
              installer.succeed("cmp /mnt/persist/etc/nixos/flake.lock /mnt/persist/etc/nixos-install/flake.lock")
              assert installer.succeed("stat -c %a /mnt/persist/etc/nixos-install/flake.nix").strip() == "444"
              assert installer.succeed("stat -c %a /mnt/persist/etc/nixos/flake.nix").strip() == "644"
              assert installer.succeed("stat -c %a /mnt/persist/etc/nixos").strip() == "755"
              installer.succeed("grep -q '^\\$y\\$' /mnt/persist/passwords/${answers.username}")
              installer.succeed("cmp ${wifi} /mnt/persist/etc/NetworkManager/system-connections/home.nmconnection")
              assert installer.succeed("stat -c '%a %U' /mnt/persist/etc/NetworkManager/system-connections/home.nmconnection").strip() == "600 root"

          with subtest("the passphrase and password aren't in the logs, the config or the installed store"):
              for secret in ["${passphrase}", "${pw}"]:
                  found = installer.execute(
                      f"grep -rIlF -- '{secret}' /tmp/ephemeral-install.log* /tmp/ephemeral-install-ui.log"
                      " /run/ephemeral-install /mnt/var/log /mnt/persist /mnt/nix/store 2>/dev/null"
                  )[1].strip()
                  assert found == "", f"{secret!r} was written to:\n{found}"

          with subtest("a server's key for unlocking over SSH is made root-only, and the boot loader puts it in the initrd"):
              installer.succeed("cmp ${initrd}/ssh_host_ed25519_key ${initrd}/boot-key")
              modes = installer.succeed("stat -c '%a %U' ${initrd} ${initrd}/ssh_host_ed25519_key ${initrd}/boot-key").split()
              assert modes == ["700", "root", "600", "root", "600", "root"], modes
              listed = installer.succeed("for f in /mnt/boot/limine/kernels/*-secrets; do bsdtar -tf \"$f\"; done")
              assert "etc/ssh/boot-key" in listed, listed
              # the install's output says how to check the key the first time
              fingerprint = installer.succeed("ssh-keygen -lf ${initrd}/ssh_host_ed25519_key.pub").split()[1]
              installer.succeed(f"grep -qF -- '{fingerprint}' /tmp/ephemeral-install.log")
              # the second line is mostly the format's header, the same in every key; the third is this one's,
              # which only /persist and the boot partition may hold
              line = installer.succeed("sed -n 3p ${initrd}/ssh_host_ed25519_key").strip()
              found = installer.execute(
                  f"grep -rIlF -- '{line}' /tmp/ephemeral-install.log* /run/ephemeral-install /mnt/var/log"
                  " /mnt/persist/etc/nixos /mnt/nix/store 2>/dev/null"
              )[1].strip()
              assert found == "", f"the private key was written to:\n{found}"

          with subtest("reinstall with the test backdoor, through the machine's own modules/"):
              installer.succeed(
                  "install -D -m 0644 ${fixture}/hosts.nix /mnt/persist/etc/nixos/modules/hosts.nix",
                  "install -m 0644 ${fixture}/_instrumentation.nix /mnt/persist/etc/nixos/modules/",
                  "system=$(nix eval --raw path:/mnt/persist/etc/nixos#nixosConfigurations.nixos.config.system.build.toplevel.outPath)"
                  " && nix copy --no-check-sigs --to /mnt \"$system\""
                  " && nixos-install --no-root-passwd --no-channel-copy --system \"$system\" >&2",
              )
              installer.succeed("swapoff -a && umount -R /mnt && cryptsetup close cryptroot && sync")
              installer.shutdown()

          target.state_dir = installer.state_dir

          with subtest("the installed disk unlocks and boots to the login screen"):
              unlock_and_boot()
              target.wait_for_unit("display-manager.service")
              failed = target.succeed("systemctl --failed --no-legend --plain").strip()
              assert failed == "", f"failed units:\n{failed}"
              target.succeed("btrfs subvolume list / | grep -q root-blank")
              target.succeed("test -s /persist/passwords/${answers.username}")
              target.succeed("runuser -u ${answers.username} -- test -r /persist/etc/nixos/flake.nix")
              target.succeed("command -v glow")
              # the fixture is only in the installer's store, so check what's in the file
              target.succeed("grep -qx ssid=home /etc/NetworkManager/system-connections/home.nmconnection")
              target.succeed("systemctl is-active --quiet root-reset-check.service")
              target.succeed("systemctl is-active --quiet sshd.service")
              target.succeed("grep -qxF -- '${builtins.head answers.sshKeys}' /etc/ssh/authorized_keys.d/${answers.username}")

          with subtest("root is wiped on reboot, /persist is kept"):
              target.succeed("touch /root-was-here /persist/persist-was-here")
              target.shutdown()
              unlock_and_boot()
              target.fail("test -e /root-was-here")
              target.succeed("test -e /persist/persist-was-here")
        '';
      };
    };
}
