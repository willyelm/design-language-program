#pragma once

#include "CoreMinimal.h"
#include "Brushes/SlateRoundedBoxBrush.h"
#include "Widgets/SCompoundWidget.h"

class SDesignPreview : public SCompoundWidget
{
public:
    SLATE_BEGIN_ARGS(SDesignPreview) {}
    SLATE_END_ARGS()

    void Construct(const FArguments&);
    void Tick(const FGeometry& Geometry, double Now, float DeltaTime) override;

private:
    FLinearColor Color(const char* Name) const;
    float Metric(const char* Name) const;
    FSlateFontInfo Caption() const;
    TSharedRef<SWidget> Toggle(const FText& Label, bool& Value);
    TSharedRef<SWidget> Range(const FText& Label, int32& Value, int32 Min, int32 Max);
    TSharedRef<SWidget> Line(float WidthFactor);
    TSharedRef<SWidget> Label(const FText& Text);

    FSlateRoundedBoxBrush PanelBrush{FLinearColor::White, 0.0f};
    FSlateRoundedBoxBrush SampleBrush{FLinearColor::White, 0.0f};
    FSlateRoundedBoxBrush PillBrush{FLinearColor::White};
    TSharedPtr<SWidget> PlayButton;
    TSharedPtr<SWidget> CycleButton;
    TSharedPtr<SWidget> Orb;
    bool Dark = false;
    bool Compact = false;
    bool Playing = false;
    int32 Hue = 248;
    int32 Light = 55;
    int32 Type = 44;
    float Elapsed = 0.0f;
    FVector2D ViewSize{840.0, 460.0};
};
