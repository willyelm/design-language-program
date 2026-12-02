using UnrealBuildTool;

public class DesignPreviewTarget : TargetRules
{
    public DesignPreviewTarget(TargetInfo Target) : base(Target)
    {
        Type = TargetType.Game;
        DefaultBuildSettings = BuildSettingsVersion.V5;
        ExtraModuleNames.Add("DesignPreview");
    }
}
