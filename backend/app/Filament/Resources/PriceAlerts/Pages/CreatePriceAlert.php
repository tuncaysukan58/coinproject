<?php

namespace App\Filament\Resources\PriceAlerts\Pages;

use App\Filament\Resources\PriceAlerts\PriceAlertResource;
use App\Models\PriceAlert;
use Filament\Resources\Pages\CreateRecord;

class CreatePriceAlert extends CreateRecord
{
    protected static string $resource = PriceAlertResource::class;

    protected function mutateFormDataBeforeCreate(array $data): array
    {
        $data['status'] = PriceAlert::STATUS_ACTIVE;

        return $data;
    }
}
