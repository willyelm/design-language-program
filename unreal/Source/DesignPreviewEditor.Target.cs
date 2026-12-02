using UnrealBuildTool;

public class DesignPreviewEditorTarget : TargetRules
{
    public DesignPreviewEditorTarget(TargetInfo Target) : base(Target)
    {
        Type = TargetType.Editor;
        DefaultBuildSettings = BuildSettingsVersion.V5;
        ExtraModuleNames.Add("DesignPreview");
    }
}
