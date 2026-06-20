<?php

namespace App\Filament\Resources\WatchlistEntries\Pages;

use App\Filament\Resources\WatchlistEntries\WatchlistEntryResource;
use Filament\Actions\DeleteAction;
use Filament\Resources\Pages\EditRecord;

class EditWatchlistEntry extends EditRecord
{
    protected static string $resource = WatchlistEntryResource::class;

    protected function getHeaderActions(): array
    {
        return [
            DeleteAction::make(),
        ];
    }
}
