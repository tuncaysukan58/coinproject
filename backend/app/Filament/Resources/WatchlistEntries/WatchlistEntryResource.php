<?php

namespace App\Filament\Resources\WatchlistEntries;

use App\Filament\Resources\WatchlistEntries\Pages\CreateWatchlistEntry;
use App\Filament\Resources\WatchlistEntries\Pages\EditWatchlistEntry;
use App\Filament\Resources\WatchlistEntries\Pages\ListWatchlistEntries;
use App\Filament\Resources\WatchlistEntries\Schemas\WatchlistEntryForm;
use App\Filament\Resources\WatchlistEntries\Tables\WatchlistEntriesTable;
use App\Models\WatchlistEntry;
use BackedEnum;
use Filament\Resources\Resource;
use Filament\Schemas\Schema;
use Filament\Support\Icons\Heroicon;
use Filament\Tables\Table;

class WatchlistEntryResource extends Resource
{
    protected static ?string $model = WatchlistEntry::class;

    protected static string|BackedEnum|null $navigationIcon = Heroicon::OutlinedEye;

    protected static ?string $modelLabel = 'Watchlist';

    protected static ?string $pluralModelLabel = 'Watchlist';

    protected static ?string $navigationLabel = 'Watchlist';

    protected static ?int $navigationSort = 3;

    public static function getNavigationBadge(): ?string
    {
        return (string) static::getModel()::where('enabled', true)->count();
    }

    public static function form(Schema $schema): Schema
    {
        return WatchlistEntryForm::configure($schema);
    }

    public static function table(Table $table): Table
    {
        return WatchlistEntriesTable::configure($table);
    }

    public static function getPages(): array
    {
        return [
            'index' => ListWatchlistEntries::route('/'),
            'create' => CreateWatchlistEntry::route('/create'),
            'edit' => EditWatchlistEntry::route('/{record}/edit'),
        ];
    }
}
