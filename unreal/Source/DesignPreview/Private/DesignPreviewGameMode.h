#pragma once

#include "CoreMinimal.h"
#include "GameFramework/GameModeBase.h"
#include "DesignPreviewGameMode.generated.h"

class SWidget;

UCLASS()
class ADesignPreviewGameMode : public AGameModeBase
{
    GENERATED_BODY()

protected:
    void BeginPlay() override;
    void EndPlay(const EEndPlayReason::Type Reason) override;

private:
    TSharedPtr<SWidget> Preview;
};
