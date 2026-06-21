<?php

declare(strict_types=1);

namespace App\Filament\Resources\Analyses\Tables;

use Filament\Actions\ViewAction;
use Filament\Support\Enums\FontWeight;
use Filament\Tables\Columns\TextColumn;
use Filament\Tables\Filters\Filter;
use Filament\Tables\Filters\SelectFilter;
use Filament\Tables\Table;
use Illuminate\Database\Eloquent\Builder;

class AnalysesTable
{
    public static function configure(Table $table): Table
    {
        return $table
            ->defaultSort('created_at', 'desc')
            ->poll('30s')
            ->columns([
                TextColumn::make('created_at')
                    ->label('Zaman')
                    ->dateTime('d.m.Y H:i:s')
                    ->sortable(),

                TextColumn::make('symbol')
                    ->label('Sembol')
                    ->weight(FontWeight::Bold)
                    ->searchable()
                    ->sortable(),

                TextColumn::make('score')
                    ->label('Skor')
                    ->badge()
                    ->sortable()
                    ->color(fn (int $state): string => match (true) {
                        $state >= 80 => 'success',
                        $state >= 50 => 'warning',
                        default => 'danger',
                    }),

                TextColumn::make('outcome')
                    ->label('Sonuç')
                    ->badge()
                    ->formatStateUsing(fn ($record): string => $record->outcomeLabel())
                    ->color(fn (?string $state): string => match ($state) {
                        'win' => 'success',
                        'loss' => 'danger',
                        'expired' => 'gray',
                        default => 'warning',
                    })
                    ->sortable(),

                TextColumn::make('buy_price')
                    ->label('Alış')
                    ->toggleable()
                    ->formatStateUsing(fn ($state): string => $state ? rtrim(rtrim(number_format((float) $state, 8), '0'), '.') : '—'),

                TextColumn::make('sell_price')
                    ->label('Satış')
                    ->toggleable()
                    ->formatStateUsing(fn ($state): string => $state ? rtrim(rtrim(number_format((float) $state, 8), '0'), '.') : '—'),

                TextColumn::make('outcome_profit_pct')
                    ->label('Kâr %')
                    ->toggleable()
                    ->formatStateUsing(fn ($state): string => $state !== null && $state != 0 ? sprintf('%+.2f%%', (float) $state) : '—')
                    ->color(fn ($state): string => (float) $state >= 0 ? 'success' : 'danger'),

                TextColumn::make('risk')
                    ->label('Risk')
                    ->badge()
                    ->sortable()
                    ->formatStateUsing(fn (string $state): string => match ($state) {
                        'low' => 'Düşük',
                        'medium' => 'Orta',
                        'high' => 'Yüksek',
                        default => $state,
                    })
                    ->color(fn (string $state): string => match ($state) {
                        'low' => 'success',
                        'medium' => 'warning',
                        'high' => 'danger',
                        default => 'gray',
                    }),

                TextColumn::make('change_pct')
                    ->label('24s Değişim')
                    ->sortable()
                    ->badge()
                    ->formatStateUsing(fn ($state): string => sprintf('%+.2f%%', (float) $state))
                    ->color(fn ($state): string => (float) $state >= 0 ? 'success' : 'danger'),

                TextColumn::make('price')
                    ->label('Fiyat')
                    ->sortable()
                    ->formatStateUsing(fn ($state): string => rtrim(rtrim(number_format((float) $state, 8), '0'), '.')),

                TextColumn::make('quote_vol')
                    ->label('Hacim (USDT)')
                    ->numeric(decimalPlaces: 0)
                    ->sortable(),

                TextColumn::make('summary')
                    ->label('Özet')
                    ->wrap()
                    ->limit(90)
                    ->toggleable(),

                TextColumn::make('chain_id')
                    ->label('Zincir')
                    ->badge()
                    ->placeholder('—')
                    ->formatStateUsing(fn (?string $state, $record): string => $state ? "{$state} / {$record->dex_id}" : '—')
                    ->toggleable(),

                TextColumn::make('liquidity_usd')
                    ->label('Likidite (USD)')
                    ->numeric(decimalPlaces: 0)
                    ->placeholder('—')
                    ->sortable()
                    ->toggleable(),

                TextColumn::make('dex_volume_24h')
                    ->label('DEX Hacim 24s')
                    ->numeric(decimalPlaces: 0)
                    ->placeholder('—')
                    ->toggleable(isToggledHiddenByDefault: true),

                TextColumn::make('model')
                    ->label('Model')
                    ->toggleable(isToggledHiddenByDefault: true),
            ])
            ->filters([
                SelectFilter::make('outcome')
                    ->label('Sonuç')
                    ->options([
                        'win' => 'Tuttu ✓',
                        'loss' => 'Stop ✗',
                        'expired' => 'Belirsiz',
                        'pending' => 'Bekliyor',
                    ]),

                SelectFilter::make('risk')
                    ->label('Risk')
                    ->options([
                        'low' => 'Düşük',
                        'medium' => 'Orta',
                        'high' => 'Yüksek',
                    ]),

                Filter::make('high_score')
                    ->label('Yüksek skor (≥ 80)')
                    ->query(fn (Builder $query): Builder => $query->where('score', '>=', 80)),
            ])
            ->recordActions([
                ViewAction::make(),
            ]);
    }
}
