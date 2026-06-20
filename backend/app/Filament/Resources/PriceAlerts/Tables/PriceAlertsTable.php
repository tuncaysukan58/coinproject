<?php

declare(strict_types=1);

namespace App\Filament\Resources\PriceAlerts\Tables;

use App\Models\PriceAlert;
use Filament\Actions\BulkActionGroup;
use Filament\Actions\DeleteBulkAction;
use Filament\Actions\EditAction;
use Filament\Tables\Columns\TextColumn;
use Filament\Tables\Filters\SelectFilter;
use Filament\Tables\Table;

class PriceAlertsTable
{
    public static function configure(Table $table): Table
    {
        return $table
            ->defaultSort('created_at', 'desc')
            ->poll('15s')
            ->columns([
                TextColumn::make('symbol')
                    ->label('Sembol')
                    ->searchable()
                    ->sortable()
                    ->weight('bold'),

                TextColumn::make('side')
                    ->label('Yön')
                    ->badge()
                    ->formatStateUsing(fn (string $state): string => match ($state) {
                        PriceAlert::SIDE_BUY => 'AL ≤',
                        PriceAlert::SIDE_SELL => 'SAT ≥',
                        default => $state,
                    })
                    ->color(fn (string $state): string => match ($state) {
                        PriceAlert::SIDE_BUY => 'success',
                        PriceAlert::SIDE_SELL => 'danger',
                        default => 'gray',
                    }),

                TextColumn::make('trigger_price')
                    ->label('Hedef fiyat')
                    ->sortable()
                    ->formatStateUsing(fn ($state): string => rtrim(rtrim(number_format((float) $state, 8), '0'), '.')),

                TextColumn::make('status')
                    ->label('Durum')
                    ->badge()
                    ->formatStateUsing(fn (string $state): string => match ($state) {
                        PriceAlert::STATUS_ACTIVE => 'Aktif',
                        PriceAlert::STATUS_TRIGGERED => 'Tetiklendi',
                        PriceAlert::STATUS_CANCELLED => 'İptal',
                        default => $state,
                    })
                    ->color(fn (string $state): string => match ($state) {
                        PriceAlert::STATUS_ACTIVE => 'warning',
                        PriceAlert::STATUS_TRIGGERED => 'success',
                        PriceAlert::STATUS_CANCELLED => 'gray',
                        default => 'gray',
                    }),

                TextColumn::make('triggered_price')
                    ->label('Tetik fiyat')
                    ->placeholder('—')
                    ->formatStateUsing(fn ($state): ?string => $state
                        ? rtrim(rtrim(number_format((float) $state, 8), '0'), '.')
                        : null),

                TextColumn::make('triggered_at')
                    ->label('Tetiklenme')
                    ->dateTime('d.m.Y H:i')
                    ->placeholder('—')
                    ->sortable(),

                TextColumn::make('note')
                    ->label('Not')
                    ->limit(40)
                    ->toggleable(),
            ])
            ->filters([
                SelectFilter::make('status')
                    ->label('Durum')
                    ->options([
                        PriceAlert::STATUS_ACTIVE => 'Aktif',
                        PriceAlert::STATUS_TRIGGERED => 'Tetiklendi',
                        PriceAlert::STATUS_CANCELLED => 'İptal',
                    ]),
            ])
            ->recordActions([
                EditAction::make(),
            ])
            ->toolbarActions([
                BulkActionGroup::make([
                    DeleteBulkAction::make(),
                ]),
            ]);
    }
}
