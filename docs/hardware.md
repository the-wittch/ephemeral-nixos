# Hardware

| | |
|---|---|
| **Tested at every release** | an x86_64 UEFI virtual machine (QEMU/KVM): install, unlock, boot, both profiles, and each desktop to its login screen |
| **Tested by hand** | two laptops; Secure Boot with TPM and PIN unlock on a Framework |
| **Expected to work, not tested** | other x86_64 UEFI PCs whose hardware NixOS supports: Intel and AMD processors and graphics, NVMe and SATA disks, and the Wi-Fi and Bluetooth chips NixOS's redistributable firmware covers |
| **Works, with limits** | NVIDIA cards (the installer asks which driver; on laptops the card's memory is kept across suspend; untested); laptops with two GPUs (need PRIME in a module of your own); Thunderbolt and USB4 devices (approved once); Secure Boot (needs Setup Mode, and some firmware hides its variables from Linux) |
| **Not supported** | legacy BIOS boot, anything but x86_64, dual boot, and hibernation, which the kernel image protection rules out |

## Required

- An x86_64 PC that boots in UEFI mode. The installer stops on legacy BIOS boots.
- Secure Boot turned off in the firmware settings while installing. It can be [turned on](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/docs/security.md#secure-boot) during the install, with the firmware in Setup Mode, or afterwards.
- One whole disk for the system. It's erased; there's no dual boot. Leave the disks plugged in where they are during the install: some, mostly USB adapters, report no serial number, and then two of the same model in the same port look the same.
- Enough RAM to build the system. The install test runs with 6 GB; less hasn't been tried, and the installer warns about it.

## What's tested

- **Every release:** CI installs from the ISO's live system onto a QEMU/KVM virtual machine with UEFI, then unlocks and boots the installed disk. The ISO itself is booted to the installer's first screen before it's published. The config's boot tests also boot both profiles in a VM.
- **By hand:** the maintainer has installed from the ISO on two laptops, and run Secure Boot with unlocking by TPM and PIN on a Framework laptop.
- **Not tested:** NVIDIA drivers and their suspend and resume, laptops with two GPUs, and Wi-Fi in a VM (CI checks only that the ISO has what Wi-Fi needs).

If yours works or doesn't, an [issue](https://github.com/the-wittch/ephemeral-nixos/issues/new/choose) with the output of `lspci -nn` helps the next person.

## Detected during the install

- **Laptops:** a battery turns on the laptop extras (battery reporting, sensors, and thermald on Intel).
- **Fingerprint readers:** a USB reader from one of the makers in [`scripts/fingerprint-vendors`](../scripts/fingerprint-vendors), such as Goodix, Synaptics or Elan, is offered for login and sudo.
- **NVIDIA cards:** the installer shows the card and asks which driver to use. Laptops with an Intel or AMD GPU as well also need [PRIME](https://wiki.nixos.org/wiki/NVIDIA) set up in a module of your own.
- **Everything else** (disk controllers, Wi-Fi chips, CPU microcode) comes from `nixos-generate-config` and the redistributable firmware NixOS ships.

## Thunderbolt and USB4

Devices have to be approved once, in the desktop's settings or with `boltctl`. Approvals are kept across reboots. The IOMMU limits what a plugged-in device can read from memory.
