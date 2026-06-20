<?php

declare(strict_types=1);

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

/**
 * Fiyat alarmi kurali. Go monitor aktif kurallari canli fiyatla karsilastirir.
 */
class PriceAlert extends Model
{
    public const SIDE_BUY = 'buy';

    public const SIDE_SELL = 'sell';

    public const STATUS_ACTIVE = 'active';

    public const STATUS_TRIGGERED = 'triggered';

    public const STATUS_CANCELLED = 'cancelled';

    protected $guarded = [];

    protected function casts(): array
    {
        return [
            'trigger_price' => 'float',
            'triggered_price' => 'float',
            'triggered_at' => 'datetime',
        ];
    }

    public function sideLabel(): string
    {
        return match ($this->side) {
            self::SIDE_BUY => 'Al (≤ hedef)',
            self::SIDE_SELL => 'Sat (≥ hedef)',
            default => $this->side,
        };
    }

    public function statusLabel(): string
    {
        return match ($this->status) {
            self::STATUS_ACTIVE => 'Aktif',
            self::STATUS_TRIGGERED => 'Tetiklendi',
            self::STATUS_CANCELLED => 'İptal',
            default => $this->status,
        };
    }
}
