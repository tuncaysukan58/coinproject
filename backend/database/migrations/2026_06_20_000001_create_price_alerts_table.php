<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        if (Schema::hasTable('price_alerts')) {
            return;
        }

        Schema::create('price_alerts', function (Blueprint $table) {
            $table->id();
            $table->string('symbol', 32)->index();
            $table->string('side', 8); // buy | sell
            $table->decimal('trigger_price', 20, 8);
            $table->string('status', 16)->default('active')->index();
            $table->text('note')->nullable();
            $table->timestamp('triggered_at')->nullable();
            $table->decimal('triggered_price', 20, 8)->nullable();
            $table->timestamps();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('price_alerts');
    }
};
