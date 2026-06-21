<?php

declare(strict_types=1);

namespace App\Filament\Widgets;

use App\Models\Analysis;
use App\Models\PriceAlert;
use App\Models\WatchlistEntry;
use Filament\Widgets\StatsOverviewWidget;
use Filament\Widgets\StatsOverviewWidget\Stat;

class CryptoStatsOverview extends StatsOverviewWidget
{
    protected static ?int $sort = 1;

    protected ?string $pollingInterval = '30s';

    protected function getStats(): array
    {
        $today = Analysis::query()->whereDate('created_at', today());
        $hitRate = Analysis::hitRatePercent();

        return [
            Stat::make('İsabet Oranı', $hitRate !== null ? $hitRate.'%' : '—')
                ->description('Kazanan / (kazanan + stop)')
                ->descriptionIcon('heroicon-m-check-badge')
                ->color($hitRate !== null && $hitRate >= 50 ? 'success' : 'warning'),

            Stat::make('Bugünkü Analiz', (string) $today->count())
                ->description('Son 24 saat taraması')
                ->descriptionIcon('heroicon-m-signal')
                ->color('primary'),

            Stat::make('Yüksek Skor (≥80)', (string) (clone $today)->where('score', '>=', 80)->count())
                ->description('Güçlü fırsat adayları')
                ->descriptionIcon('heroicon-m-fire')
                ->color('success'),

            Stat::make('Ortalama Skor', number_format((float) ((clone $today)->avg('score') ?? 0), 1))
                ->description('Bugünkü ortalama')
                ->descriptionIcon('heroicon-m-chart-bar')
                ->color('warning'),

            Stat::make('Aktif Alarm', (string) PriceAlert::query()->where('status', PriceAlert::STATUS_ACTIVE)->count())
                ->description('Fiyat izleme kuralları')
                ->descriptionIcon('heroicon-m-bell-alert')
                ->color('info'),

            Stat::make('Watchlist', (string) WatchlistEntry::query()->where('enabled', true)->count())
                ->description('İzlenen semboller')
                ->descriptionIcon('heroicon-m-eye')
                ->color('gray'),
        ];
    }
}
