<?php

namespace App\Filament\Resources\PriceAlerts;

use App\Filament\Resources\PriceAlerts\Pages\CreatePriceAlert;
use App\Filament\Resources\PriceAlerts\Pages\EditPriceAlert;
use App\Filament\Resources\PriceAlerts\Pages\ListPriceAlerts;
use App\Filament\Resources\PriceAlerts\Schemas\PriceAlertForm;
use App\Filament\Resources\PriceAlerts\Tables\PriceAlertsTable;
use App\Models\PriceAlert;
use BackedEnum;
use Filament\Resources\Resource;
use Filament\Schemas\Schema;
use Filament\Support\Icons\Heroicon;
use Filament\Tables\Table;

class PriceAlertResource extends Resource
{
    protected static ?string $model = PriceAlert::class;

    protected static string|BackedEnum|null $navigationIcon = Heroicon::OutlinedBellAlert;

    protected static ?string $modelLabel = 'Fiyat Alarmı';

    protected static ?string $pluralModelLabel = 'Fiyat Alarmları';

    protected static ?string $navigationLabel = 'Fiyat Alarmları';

    protected static ?int $navigationSort = 2;

    public static function getNavigationBadge(): ?string
    {
        return (string) static::getModel()::where('status', PriceAlert::STATUS_ACTIVE)->count();
    }

    public static function form(Schema $schema): Schema
    {
        return PriceAlertForm::configure($schema);
    }

    public static function table(Table $table): Table
    {
        return PriceAlertsTable::configure($table);
    }

    public static function getRelations(): array
    {
        return [
            //
        ];
    }

    public static function getPages(): array
    {
        return [
            'index' => ListPriceAlerts::route('/'),
            'create' => CreatePriceAlert::route('/create'),
            'edit' => EditPriceAlert::route('/{record}/edit'),
        ];
    }
}
