<?php

namespace Database\Seeders;

use App\Models\User;
use App\Models\WatchlistEntry;
use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\Hash;

class DatabaseSeeder extends Seeder
{
    public function run(): void
    {
        User::query()->updateOrCreate(
            ['email' => 'admin@cryptoradar.local'],
            [
                'name' => 'Admin',
                'password' => Hash::make('password'),
            ]
        );

        foreach (['BTCUSDT', 'ETHUSDT', 'SOLUSDT'] as $symbol) {
            WatchlistEntry::query()->updateOrCreate(
                ['symbol' => $symbol],
                ['enabled' => true, 'note' => 'Varsayılan izleme listesi']
            );
        }
    }
}
