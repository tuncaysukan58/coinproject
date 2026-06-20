<?php

declare(strict_types=1);

namespace App\Filament\Widgets;

use App\Models\Analysis;
use Filament\Tables\Columns\TextColumn;
use Filament\Tables\Table;
use Filament\Widgets\TableWidget;

class TopSignalsTable extends TableWidget
{
    protected static ?int $sort = 2;

    protected int|string|array $columnSpan = 'full';

    protected ?string $pollingInterval = '30s';

    public function table(Table $table): Table
    {
        return $table
            ->query(
                Analysis::query()
                    ->where('score', '>=', 70)
                    ->orderByDesc('created_at')
                    ->limit(8)
            )
            ->heading('Son Güçlü Sinyaller (Skor ≥ 70)')
            ->columns([
                TextColumn::make('created_at')
                    ->label('Zaman')
                    ->since()
                    ->sortable(),

                TextColumn::make('symbol')
                    ->label('Sembol')
                    ->weight('bold')
                    ->searchable(),

                TextColumn::make('score')
                    ->label('Skor')
                    ->badge()
                    ->color(fn (int $state): string => $state >= 80 ? 'success' : 'warning'),

                TextColumn::make('change_pct')
                    ->label('24s')
                    ->formatStateUsing(fn ($state): string => sprintf('%+.2f%%', (float) $state))
                    ->color(fn ($state): string => (float) $state >= 0 ? 'success' : 'danger'),

                TextColumn::make('price')
                    ->label('Fiyat')
                    ->formatStateUsing(fn ($state): string => rtrim(rtrim(number_format((float) $state, 8), '0'), '.')),

                TextColumn::make('risk')
                    ->label('Risk')
                    ->badge()
                    ->formatStateUsing(fn (string $state): string => match ($state) {
                        'low' => 'Düşük',
                        'medium' => 'Orta',
                        'high' => 'Yüksek',
                        default => $state,
                    }),

                TextColumn::make('summary')
                    ->label('Özet')
                    ->limit(60)
                    ->wrap(),
            ])
            ->paginated(false);
    }
}
