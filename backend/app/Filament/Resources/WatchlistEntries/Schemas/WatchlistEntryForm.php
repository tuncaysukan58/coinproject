<?php

declare(strict_types=1);

namespace App\Filament\Resources\WatchlistEntries\Schemas;

use Filament\Forms\Components\Textarea;
use Filament\Forms\Components\TextInput;
use Filament\Forms\Components\Toggle;
use Filament\Schemas\Schema;

class WatchlistEntryForm
{
    public static function configure(Schema $schema): Schema
    {
        return $schema
            ->components([
                TextInput::make('symbol')
                    ->label('Sembol')
                    ->placeholder('BTCUSDT')
                    ->required()
                    ->maxLength(32)
                    ->dehydrateStateUsing(fn (?string $state): ?string => $state ? strtoupper(trim($state)) : null),

                Toggle::make('enabled')
                    ->label('Aktif')
                    ->default(true),

                Textarea::make('note')
                    ->label('Not')
                    ->placeholder('Neden izleniyor?')
                    ->columnSpanFull(),
            ]);
    }
}
