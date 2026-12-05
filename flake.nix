{
  description = "bastionzero IaC";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      devShells = forAllSystems (
        system:
        let
          pkgs = import nixpkgs {
            inherit system;
            config.allowUnfree = true;
          };
        in
        {
          default = pkgs.mkShellNoCC {
            packages = with pkgs; [
              git just jq yq-go curl shellcheck yamllint
              go gopls golangci-lint
              terraform opentofu tflint awscli2
              ansible ansible-lint
              kubectl kind kubernetes-helm kustomize k9s kubeconform argocd
              trivy
            ];
            shellHook = ''
                export AWS_PROFILE=floci-staging
                echo "bastionzero devshell: terraform $(terraform version | head -1 | cut -d' ' -f2), kubectl $(kubectl version --client -o json | jq -r .clientVersion.gitVersion)"
            '';
          };
        }
      );

      formatter = forAllSystems (system: (import nixpkgs { inherit system; }).nixfmt);
    };
}
