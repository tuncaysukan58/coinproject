<?php

namespace App\Filament\Resources\WatchlistEntries\Pages;

use App\Filament\Resources\WatchlistEntries\WatchlistEntryResource;
use Filament\Actions\CreateAction;
use Filament\Resources\Pages\ListRecords;

class ListWatchlistEntries extends ListRecords
{
    protected static string $resource = WatchlistEntryResource::class;

    protected function getHeaderActions(): array
    {
        return [
            CreateAction::make(),
        ];
    }
}
