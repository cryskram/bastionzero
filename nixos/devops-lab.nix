{ ... }:
{
    virtualisation.docker.enable = true;
    virtualisation.incus.enable = true;
    networking.nftables.enable = true;
    networking.firewall.trustedInterfaces = ["incusbr0"];
    users.users.vageesh.extraGroups = ["docker", "incus-admin"];
  }
