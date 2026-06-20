<?php

namespace App\Filament\Resources\WatchlistEntries\Pages;

use App\Filament\Resources\WatchlistEntries\WatchlistEntryResource;
use Filament\Resources\Pages\CreateRecord;

class CreateWatchlistEntry extends CreateRecord
{
    protected static string $resource = WatchlistEntryResource::class;
}
