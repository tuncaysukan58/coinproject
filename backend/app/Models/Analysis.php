<?php

declare(strict_types=1);

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

/**
 * Analysis, Go monitor servisinin (gorm) yazdigi "analyses" tablosunu temsil eder.
 *
 * Sema sahibi Go tarafidir; Laravel burada yalnizca okuma/gosterim yapar.
 * gorm sadece created_at yazdigi icin updated_at devre disi birakilir.
 */
class Analysis extends Model
{
    protected $table = 'analyses';

    public const UPDATED_AT = null;

    protected $guarded = [];

    protected function casts(): array
    {
        return [
            'price' => 'float',
            'change_pct' => 'float',
            'quote_vol' => 'float',
            'score' => 'integer',
            'buy_price' => 'float',
            'sell_price' => 'float',
            'stop_price' => 'float',
            'outcome_profit_pct' => 'float',
            'outcome_checked_at' => 'datetime',
            'event_at' => 'datetime',
            'created_at' => 'datetime',
        ];
    }

    public const OUTCOME_PENDING = 'pending';
    public const OUTCOME_WIN = 'win';
    public const OUTCOME_LOSS = 'loss';
    public const OUTCOME_EXPIRED = 'expired';

    public static function hitRatePercent(): ?float
    {
        $win = static::query()->where('outcome', self::OUTCOME_WIN)->count();
        $loss = static::query()->where('outcome', self::OUTCOME_LOSS)->count();
        $total = $win + $loss;

        if ($total === 0) {
            return null;
        }

        return round($win / $total * 100, 1);
    }

    public function outcomeLabel(): string
    {
        return match ($this->outcome) {
            self::OUTCOME_WIN => 'Tuttu ✓',
            self::OUTCOME_LOSS => 'Stop ✗',
            self::OUTCOME_EXPIRED => 'Belirsiz',
            self::OUTCOME_PENDING, '' => 'Bekliyor',
            default => $this->outcome,
        };
    }
}
