#include "DesignPreviewGameMode.h"

#include "Engine/GameViewportClient.h"
#include "Engine/World.h"
#include "GameFramework/PlayerController.h"
#include "Modules/ModuleManager.h"
#include "SDesignPreview.h"

IMPLEMENT_PRIMARY_GAME_MODULE(FDefaultGameModuleImpl, DesignPreview, "DesignPreview");

void ADesignPreviewGameMode::BeginPlay()
{
    Super::BeginPlay();
    UGameViewportClient* Viewport = GetWorld()->GetGameViewport();
    if (!Viewport)
    {
        return;
    }

    Preview = SNew(SDesignPreview);
    Viewport->AddViewportWidgetContent(Preview.ToSharedRef(), 10);

    if (APlayerController* Controller = GetWorld()->GetFirstPlayerController())
    {
        Controller->bShowMouseCursor = true;
        FInputModeUIOnly InputMode;
        InputMode.SetLockMouseToViewportBehavior(EMouseLockMode::DoNotLock);
        Controller->SetInputMode(InputMode);
    }
}

void ADesignPreviewGameMode::EndPlay(const EEndPlayReason::Type Reason)
{
    if (Preview.IsValid())
    {
        if (UGameViewportClient* Viewport = GetWorld()->GetGameViewport())
        {
            Viewport->RemoveViewportWidgetContent(Preview.ToSharedRef());
        }
        Preview.Reset();
    }
    Super::EndPlay(Reason);
}
