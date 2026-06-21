<?php

declare(strict_types=1);

namespace App\Filament\Resources\Analyses\Schemas;

use Filament\Infolists\Components\TextEntry;
use Filament\Schemas\Components\Section;
use Filament\Schemas\Schema;

class AnalysisInfolist
{
    public static function configure(Schema $schema): Schema
    {
        return $schema
            ->components([
                Section::make('Analiz')
                    ->columns(3)
                    ->schema([
                        TextEntry::make('symbol')->label('Sembol')->weight('bold'),

                        TextEntry::make('score')
                            ->label('Skor')
                            ->badge()
                            ->color(fn (int $state): string => match (true) {
                                $state >= 80 => 'success',
                                $state >= 50 => 'warning',
                                default => 'danger',
                            }),

                        TextEntry::make('risk')
                            ->label('Risk')
                            ->badge()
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

                        TextEntry::make('summary')
                            ->label('Özet')
                            ->columnSpanFull(),
                    ]),

                Section::make('Piyasa Anlık Görüntüsü')
                    ->columns(3)
                    ->schema([
                        TextEntry::make('price')
                            ->label('Fiyat')
                            ->formatStateUsing(fn ($state): string => rtrim(rtrim(number_format((float) $state, 8), '0'), '.')),

                        TextEntry::make('change_pct')
                            ->label('24s Değişim')
                            ->formatStateUsing(fn ($state): string => sprintf('%+.2f%%', (float) $state))
                            ->color(fn ($state): string => (float) $state >= 0 ? 'success' : 'danger'),

                        TextEntry::make('quote_vol')
                            ->label('Hacim (USDT)')
                            ->numeric(decimalPlaces: 2),

                        TextEntry::make('event_at')->label('Binance Zamanı')->dateTime('d.m.Y H:i:s')->placeholder('-'),
                        TextEntry::make('created_at')->label('Kayıt Zamanı')->dateTime('d.m.Y H:i:s'),
                        TextEntry::make('model')->label('Model')->placeholder('-'),
                    ]),

                Section::make('İşlem Planı')
                    ->columns(3)
                    ->schema([
                        TextEntry::make('buy_price')->label('Alış hedefi')->placeholder('—'),
                        TextEntry::make('sell_price')->label('Satış hedefi')->placeholder('—'),
                        TextEntry::make('stop_price')->label('Stop')->placeholder('—'),
                    ]),

                Section::make('Sinyal Sonucu')
                    ->columns(3)
                    ->schema([
                        TextEntry::make('outcome')
                            ->label('Durum')
                            ->badge()
                            ->formatStateUsing(fn ($record): string => $record->outcomeLabel())
                            ->color(fn (string $state): string => match ($state) {
                                'win' => 'success',
                                'loss' => 'danger',
                                'expired' => 'gray',
                                default => 'warning',
                            }),

                        TextEntry::make('outcome_profit_pct')
                            ->label('Gerçekleşen %')
                            ->formatStateUsing(fn ($state): string => $state !== null ? sprintf('%+.2f%%', (float) $state) : '—')
                            ->color(fn ($state): string => (float) $state >= 0 ? 'success' : 'danger'),

                        TextEntry::make('outcome_checked_at')
                            ->label('Kontrol zamanı')
                            ->dateTime('d.m.Y H:i:s')
                            ->placeholder('—'),

                        TextEntry::make('outcome_note')
                            ->label('Detay')
                            ->columnSpanFull()
                            ->placeholder('Henüz değerlendirilmedi'),
                    ]),

                Section::make('On-Chain (DexScreener)')
                    ->columns(3)
                    ->visible(fn ($record): bool => (bool) ($record->on_chain ?? false))
                    ->schema([
                        TextEntry::make('chain_id')->label('Zincir')->badge(),
                        TextEntry::make('dex_id')->label('DEX')->badge(),
                        TextEntry::make('liquidity_usd')->label('Likidite (USD)')->numeric(decimalPlaces: 0),
                        TextEntry::make('fdv')->label('FDV')->numeric(decimalPlaces: 0)->placeholder('-'),
                        TextEntry::make('market_cap')->label('Piyasa Değeri')->numeric(decimalPlaces: 0)->placeholder('-'),
                        TextEntry::make('dex_volume_24h')->label('DEX Hacim 24s')->numeric(decimalPlaces: 0),
                        TextEntry::make('buys_24h')->label('24s Alım')->numeric(),
                        TextEntry::make('sells_24h')->label('24s Satım')->numeric(),
                    ]),
            ]);
    }
}
