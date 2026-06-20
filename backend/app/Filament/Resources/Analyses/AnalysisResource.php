<?php

namespace App\Filament\Resources\Analyses;

use App\Filament\Resources\Analyses\Pages\ListAnalyses;
use App\Filament\Resources\Analyses\Pages\ViewAnalysis;
use App\Filament\Resources\Analyses\Schemas\AnalysisInfolist;
use App\Filament\Resources\Analyses\Tables\AnalysesTable;
use App\Models\Analysis;
use BackedEnum;
use Filament\Resources\Resource;
use Filament\Schemas\Schema;
use Filament\Support\Icons\Heroicon;
use Filament\Tables\Table;
use Illuminate\Database\Eloquent\Model;

class AnalysisResource extends Resource
{
    protected static ?string $model = Analysis::class;

    protected static string|BackedEnum|null $navigationIcon = Heroicon::OutlinedSignal;

    protected static ?string $modelLabel = 'Analiz';

    protected static ?string $pluralModelLabel = 'Analizler';

    protected static ?string $navigationLabel = 'Analizler';

    public static function infolist(Schema $schema): Schema
    {
        return AnalysisInfolist::configure($schema);
    }

    public static function table(Table $table): Table
    {
        return AnalysesTable::configure($table);
    }

    // Sema sahibi Go monitor servisidir; panel salt-okunurdur.
    public static function canCreate(): bool
    {
        return false;
    }

    public static function canEdit(Model $record): bool
    {
        return false;
    }

    public static function canDelete(Model $record): bool
    {
        return false;
    }

    public static function getNavigationBadge(): ?string
    {
        return (string) static::getModel()::count();
    }

    public static function getPages(): array
    {
        return [
            'index' => ListAnalyses::route('/'),
            'view' => ViewAnalysis::route('/{record}'),
        ];
    }
}
