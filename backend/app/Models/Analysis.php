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
            'event_at' => 'datetime',
            'created_at' => 'datetime',
        ];
    }
}
