{ inputs, ... }:
{
  imports = [ inputs.devshell.flakeModule ];

  config.perSystem =
    {
      # system,
      pkgs,
      ...
    }:
    {
      config.devshells.default = {
        imports = [
          "${inputs.devshell}/extra/language/c.nix"
          "${inputs.devshell}/extra/language/go.nix"
        ];

        language.c.compiler = pkgs.gcc;

        commands = with pkgs; [
          { package = heaptrack; }
          { package = quicktype; category = "Go"; }
          { package = go-licenses; category = "Go"; }
        ];

        packages = [ ];
      };
    };
}
