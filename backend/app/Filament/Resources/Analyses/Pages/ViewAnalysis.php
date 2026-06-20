<?php

namespace App\Filament\Resources\Analyses\Pages;

use App\Filament\Resources\Analyses\AnalysisResource;
use Filament\Resources\Pages\ViewRecord;

class ViewAnalysis extends ViewRecord
{
    protected static string $resource = AnalysisResource::class;

    protected function getHeaderActions(): array
    {
        return [];
    }
}
