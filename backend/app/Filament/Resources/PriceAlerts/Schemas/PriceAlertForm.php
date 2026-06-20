<?php

declare(strict_types=1);

namespace App\Filament\Resources\PriceAlerts\Schemas;

use App\Models\PriceAlert;
use Filament\Forms\Components\Select;
use Filament\Forms\Components\Textarea;
use Filament\Forms\Components\TextInput;
use Filament\Schemas\Schema;

class PriceAlertForm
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

                Select::make('side')
                    ->label('Yön')
                    ->options([
                        PriceAlert::SIDE_BUY => 'Al — fiyat hedefe veya altına düşünce (≤)',
                        PriceAlert::SIDE_SELL => 'Sat — fiyat hedefe veya üstüne çıkınca (≥)',
                    ])
                    ->required()
                    ->native(false),

                TextInput::make('trigger_price')
                    ->label('Hedef fiyat')
                    ->required()
                    ->numeric()
                    ->minValue(0)
                    ->step(0.00000001),

                Select::make('status')
                    ->label('Durum')
                    ->options([
                        PriceAlert::STATUS_ACTIVE => 'Aktif',
                        PriceAlert::STATUS_CANCELLED => 'İptal',
                    ])
                    ->default(PriceAlert::STATUS_ACTIVE)
                    ->required()
                    ->native(false)
                    ->visibleOn('edit'),

                Textarea::make('note')
                    ->label('Not')
                    ->placeholder('Örn: destek seviyesi, kademeli alım...')
                    ->columnSpanFull(),
            ]);
    }
}
