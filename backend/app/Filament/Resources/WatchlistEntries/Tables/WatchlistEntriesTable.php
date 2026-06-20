<?php

declare(strict_types=1);

namespace App\Filament\Resources\WatchlistEntries\Tables;

use Filament\Actions\DeleteAction;
use Filament\Actions\EditAction;
use Filament\Tables\Columns\IconColumn;
use Filament\Tables\Columns\TextColumn;
use Filament\Tables\Table;

class WatchlistEntriesTable
{
    public static function configure(Table $table): Table
    {
        return $table
            ->defaultSort('symbol')
            ->poll('15s')
            ->columns([
                TextColumn::make('symbol')
                    ->label('Sembol')
                    ->searchable()
                    ->sortable()
                    ->weight('bold'),

                IconColumn::make('enabled')
                    ->label('Aktif')
                    ->boolean(),

                TextColumn::make('note')
                    ->label('Not')
                    ->limit(50)
                    ->placeholder('—'),

                TextColumn::make('updated_at')
                    ->label('Güncellendi')
                    ->since()
                    ->sortable(),
            ])
            ->recordActions([
                EditAction::make(),
                DeleteAction::make(),
            ]);
    }
}
