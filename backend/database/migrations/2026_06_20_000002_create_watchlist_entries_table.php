<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        if (Schema::hasTable('watchlist_entries')) {
            return;
        }

        Schema::create('watchlist_entries', function (Blueprint $table) {
            $table->id();
            $table->string('symbol', 32)->unique();
            $table->boolean('enabled')->default(true);
            $table->text('note')->nullable();
            $table->timestamps();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('watchlist_entries');
    }
};
