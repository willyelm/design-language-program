#include "SDesignPreview.h"

#include "Input/Reply.h"
#include "Styling/CoreStyle.h"
#include "Widgets/Images/SImage.h"
#include "Widgets/Input/SButton.h"
#include "Widgets/Input/SCheckBox.h"
#include "Widgets/Input/SSlider.h"
#include "Widgets/Layout/SBackgroundBlur.h"
#include "Widgets/Layout/SBorder.h"
#include "Widgets/Layout/SBox.h"
#include "Widgets/SBoxPanel.h"
#include "Widgets/SOverlay.h"
#include "Widgets/Text/STextBlock.h"
#include "theme.hpp"

#include <cstring>

#define LOCTEXT_NAMESPACE "DesignPreview"

void SDesignPreview::Construct(const FArguments&)
{
    PanelBrush = FSlateRoundedBoxBrush(FLinearColor::White, Metric("panelRadius"));
    SampleBrush = FSlateRoundedBoxBrush(FLinearColor::White, Metric("radius"));
    const FSlateBrush* WhiteBrush = FCoreStyle::Get().GetBrush("WhiteBrush");
    const FButtonStyle* NoBorder = &FCoreStyle::Get().GetWidgetStyle<FButtonStyle>("NoBorder");
    SetClipping(EWidgetClipping::ClipToBounds);

    ChildSlot
    [
        SNew(SOverlay)
        + SOverlay::Slot()
        [
            SNew(SImage)
            .Image(WhiteBrush)
            .ColorAndOpacity_Lambda([this] { return FSlateColor(Color("canvas")); })
            .Visibility(EVisibility::HitTestInvisible)
        ]
        + SOverlay::Slot().HAlign(HAlign_Left).VAlign(VAlign_Top)
        [
            SAssignNew(Orb, SBox)
            .WidthOverride_Lambda([this] { return FOptionalSize(FMath::Min(ViewSize.X * Metric("fluidSize"), static_cast<double>(Metric("maxWidth")))); })
            .HeightOverride_Lambda([this] { return FOptionalSize(FMath::Min(ViewSize.X * Metric("fluidSize"), static_cast<double>(Metric("maxWidth")))); })
            .Visibility(EVisibility::HitTestInvisible)
            [
                SNew(SImage)
                .Image(&PillBrush)
                .ColorAndOpacity_Lambda([this] { return FSlateColor(Color("orb")); })
            ]
        ]
        + SOverlay::Slot().HAlign(HAlign_Center).VAlign(VAlign_Center)
        [
            SNew(SBox)
            .WidthOverride_Lambda([this]
            {
                const double Inset = Metric("pageInset") * (ViewSize.X <= 420 ? 0.5 : 1.0);
                return FOptionalSize(FMath::Clamp(ViewSize.X - 2 * Inset, 1.0, static_cast<double>(Metric("maxWidth"))));
            })
            [
                SNew(SBackgroundBlur)
                .BlurStrength(Metric("blur"))
                .CornerRadius(FVector4(Metric("panelRadius"), Metric("panelRadius"),
                                       Metric("panelRadius"), Metric("panelRadius")))
                [
                    SNew(SBorder)
                    .BorderImage(&PanelBrush)
                    .BorderBackgroundColor_Lambda([this] { return FSlateColor(Color("panel")); })
                    .Padding_Lambda([this]
                    {
                        double Inset = Metric("padding");
                        if (ViewSize.X <= 420) Inset = FMath::Min(Inset, 2 * ViewSize.X * Metric("fluidGap"));
                        return FMargin(Inset);
                    })
                    [
                        SNew(SVerticalBox)
                        + SVerticalBox::Slot().AutoHeight()
                        [
                            SNew(SHorizontalBox)
                            + SHorizontalBox::Slot().FillWidth(1.4f).VAlign(VAlign_Center)
                            [
                                SAssignNew(PlayButton, SButton)
                                .ButtonStyle(NoBorder)
                                .ContentPadding(FMargin())
                                .HAlign(HAlign_Fill)
                                .OnClicked_Lambda([this]
                                {
                                    Playing = !Playing;
                                    if (!Playing) Elapsed = 0;
                                    return FReply::Handled();
                                })
                                [
                                    SNew(SBox).HeightOverride(Metric("mediumSize") - Metric("unit"))
                                    [
                                        SNew(SBorder)
                                        .BorderImage(&PillBrush)
                                        .BorderBackgroundColor_Lambda([this]
                                        {
                                            return FSlateColor(Color(PlayButton.IsValid() && PlayButton->IsHovered() ? "accentTintHover" : "accentTint"));
                                        })
                                        .HAlign(HAlign_Center).VAlign(VAlign_Center)
                                        [
                                            SNew(STextBlock)
                                            .Text_Lambda([this] { return Playing ? LOCTEXT("Pause", "Pause") : LOCTEXT("Play", "Play"); })
                                            .ColorAndOpacity_Lambda([this] { return FSlateColor(Color("text")); })
                                        ]
                                    ]
                                ]
                            ]
                            + SHorizontalBox::Slot().FillWidth(1).VAlign(VAlign_Center).Padding(FMargin(Metric("gap"), 0, 0, 0))
                            [
                                SNew(SVerticalBox)
                                + SVerticalBox::Slot().AutoHeight()[Toggle(LOCTEXT("Dark", "Dark"), Dark)]
                                + SVerticalBox::Slot().AutoHeight()[Toggle(LOCTEXT("Compact", "Compact"), Compact)]
                            ]
                            + SHorizontalBox::Slot().AutoWidth().VAlign(VAlign_Center)
                            [
                                SNew(SBox).WidthOverride(Metric("mediumSize")).HeightOverride(Metric("mediumSize"))
                                [
                                    SAssignNew(CycleButton, SButton)
                                    .ButtonStyle(NoBorder)
                                    .ContentPadding(FMargin())
                                    .HAlign(HAlign_Fill)
                                    .ToolTipText(LOCTEXT("CycleAccent", "Cycle accent color"))
                                    .OnClicked_Lambda([this] { Hue = (Hue + 55) % 360; return FReply::Handled(); })
                                    [
                                        SNew(SBorder)
                                        .BorderImage(&PillBrush)
                                        .BorderBackgroundColor_Lambda([this]
                                        {
                                            return FSlateColor(Color(CycleButton.IsValid() && CycleButton->IsHovered() ? "controlHover" : "control"));
                                        })
                                        .HAlign(HAlign_Center).VAlign(VAlign_Center)
                                        [Label(FText::FromString(TEXT("\u203A")))]
                                    ]
                                ]
                            ]
                        ]
                        + SVerticalBox::Slot().AutoHeight()
                        [
                            SNew(SBorder)
                            .BorderImage(FCoreStyle::Get().GetBrush("NoBrush"))
                            .Padding_Lambda([this] { return FMargin(0, Metric("gap"), 0, 0); })
                            [
                                SNew(SHorizontalBox)
                                + SHorizontalBox::Slot().FillWidth(1.4f)
                                [
                                    SNew(SHorizontalBox)
                                    + SHorizontalBox::Slot().FillWidth(1).HAlign(HAlign_Center)[Range(LOCTEXT("Hue", "Hue"), Hue, 0, 359)]
                                    + SHorizontalBox::Slot().FillWidth(1).HAlign(HAlign_Center)[Range(LOCTEXT("Light", "Light"), Light, 30, 74)]
                                    + SHorizontalBox::Slot().FillWidth(1).HAlign(HAlign_Center)[Range(LOCTEXT("Type", "Type"), Type, 30, 58)]
                                ]
                                + SHorizontalBox::Slot().FillWidth(1).VAlign(VAlign_Center).Padding(FMargin(Metric("gap"), 0, 0, 0))
                                [
                                    SNew(SVerticalBox)
                                    + SVerticalBox::Slot().AutoHeight().HAlign(HAlign_Left)[Line(1)]
                                    + SVerticalBox::Slot().AutoHeight().HAlign(HAlign_Left)[Line(0.7f)]
                                    + SVerticalBox::Slot().AutoHeight().HAlign(HAlign_Left)[Line(0.85f)]
                                ]
                                + SHorizontalBox::Slot().AutoWidth().VAlign(VAlign_Center)
                                [
                                    SNew(SBox)
                                    .WidthOverride_Lambda([this] { return FOptionalSize(Metric(ViewSize.X <= 420 ? "mediumSize" : "largeSize")); })
                                    .HeightOverride(Metric("largeSize"))
                                    [
                                        SNew(SBorder)
                                        .BorderImage(&SampleBrush)
                                        .BorderBackgroundColor_Lambda([this] { return FSlateColor(Color("control")); })
                                        .HAlign(HAlign_Center).VAlign(VAlign_Center)
                                        [
                                            SNew(STextBlock)
                                            .Text(FText::FromString(TEXT("A")))
                                            .ColorAndOpacity_Lambda([this] { return FSlateColor(Color("text")); })
                                            .Font_Lambda([this] { return FCoreStyle::GetDefaultFontStyle("Regular", Type); })
                                        ]
                                    ]
                                ]
                            ]
                        ]
                    ]
                ]
            ]
        ]
    ];
}

void SDesignPreview::Tick(const FGeometry& Geometry, double Now, float DeltaTime)
{
    SCompoundWidget::Tick(Geometry, Now, DeltaTime);
    ViewSize = Geometry.GetLocalSize();
    if (Playing) Elapsed += DeltaTime;
    const double Diameter = FMath::Min(ViewSize.X * Metric("fluidSize"), static_cast<double>(Metric("maxWidth")));
    const double Period = FMath::Max(0.01, Metric("slow") / 1000.0);
    const double Travel = (1.0 - FMath::Cos(PI * Elapsed / Period)) / 2.0;
    const FVector2D Position(ViewSize.X * 0.41 - Diameter * 0.35 * Travel,
                             ViewSize.Y * 0.30 - Diameter * 0.20 * Travel);
    Orb->SetRenderTransform(TOptional<FSlateRenderTransform>(FSlateRenderTransform(Position)));
}

TSharedRef<SWidget> SDesignPreview::Toggle(const FText& Text, bool& Value)
{
    return SNew(SCheckBox)
        .IsChecked_Lambda([&Value] { return Value ? ECheckBoxState::Checked : ECheckBoxState::Unchecked; })
        .OnCheckStateChanged_Lambda([&Value](ECheckBoxState State) { Value = State == ECheckBoxState::Checked; })
        [Label(Text)];
}

TSharedRef<SWidget> SDesignPreview::Range(const FText& Text, int32& Value, int32 Min, int32 Max)
{
    return SNew(SVerticalBox)
        + SVerticalBox::Slot().AutoHeight().HAlign(HAlign_Center)[Label(Text)]
        + SVerticalBox::Slot().AutoHeight().HAlign(HAlign_Center).Padding(FMargin(0, Metric("smallGap"), 0, 0))
        [
            SNew(SBox).WidthOverride(Metric("smallSize")).HeightOverride(Metric("mediumSize") + Metric("largeSize"))
            [
                SNew(SSlider)
                .Orientation(Orient_Vertical)
                .MinValue(Min)
                .MaxValue(Max)
                .StepSize(1)
                .MouseUsesStep(true)
                .ToolTipText(Text)
                .Value_Lambda([&Value] { return static_cast<float>(Value); })
                .OnValueChanged_Lambda([&Value](float Next) { Value = FMath::RoundToInt(Next); })
                .SliderBarColor_Lambda([this] { return FSlateColor(Color("recessed")); })
                .SliderHandleColor_Lambda([this] { return FSlateColor(Color("accent")); })
            ]
        ];
}

TSharedRef<SWidget> SDesignPreview::Line(float WidthFactor)
{
    return SNew(SBorder)
        .BorderImage(FCoreStyle::Get().GetBrush("NoBrush"))
        .Padding_Lambda([this] { return FMargin(0, 0, 0, Metric("smallGap")); })
        [
            SNew(SBox).WidthOverride(Metric("largeSize") * 1.5f * WidthFactor).HeightOverride(Metric("unit"))
            [
                SNew(SImage).Image(&PillBrush)
                .ColorAndOpacity_Lambda([this] { return FSlateColor(Color("muted")); })
            ]
        ];
}

TSharedRef<SWidget> SDesignPreview::Label(const FText& Text)
{
    return SNew(STextBlock).Text(Text).Font(Caption())
        .ColorAndOpacity_Lambda([this] { return FSlateColor(Color("text")); });
}

FSlateFontInfo SDesignPreview::Caption() const
{
    return FCoreStyle::GetDefaultFontStyle(Metric("weight") >= 600 ? "Bold" : "Regular",
                                          FMath::RoundToInt(Metric("caption")));
}

FLinearColor SDesignPreview::Color(const char* Name) const
{
    for (const auto& Token : Dark ? theme::dark : theme::light)
    {
        if (std::strcmp(Name, Token.name) != 0) continue;
        const auto& Value = Token.value;
        if (!Value.dynamic)
        {
            return FLinearColor::FromSRGBColor(FColor(Value.r, Value.g, Value.b, Value.a));
        }

        const double H = FMath::Fmod(FMath::Fmod(Hue + Value.hue, 360.0) + 360.0, 360.0) / 30.0;
        const double L = FMath::Clamp(Value.usesLightness ? Light * Value.factor / 100.0 : Value.lightness, 0.0, 1.0);
        const double A = FMath::Clamp(Value.saturation, 0.0, 1.0) * FMath::Min(L, 1.0 - L);
        const auto Channel = [=](double Offset)
        {
            const double K = FMath::Fmod(Offset + H, 12.0);
            return FMath::RoundToInt(255.0 * (L - A * FMath::Clamp(FMath::Min(K - 3, 9 - K), -1.0, 1.0)));
        };
        return FLinearColor::FromSRGBColor(FColor(Channel(0), Channel(8), Channel(4), Value.a));
    }
    checkf(false, TEXT("Undefined design color %s"), ANSI_TO_TCHAR(Name));
    return FLinearColor::Transparent;
}

float SDesignPreview::Metric(const char* Name) const
{
    for (const auto& Token : Compact ? theme::compact : theme::regular)
    {
        if (std::strcmp(Name, Token.name) == 0) return static_cast<float>(Token.value);
    }
    checkf(false, TEXT("Undefined design metric %s"), ANSI_TO_TCHAR(Name));
    return 0;
}

#undef LOCTEXT_NAMESPACE
