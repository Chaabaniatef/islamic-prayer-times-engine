<?php
// Exemple : php example.php (depuis le dossier php/)
require_once __DIR__ . '/src/PrayerEngine.php';

use IslamicPrayer\PrayerEngine;
use IslamicPrayer\Presets;
use IslamicPrayer\Language;

$engine = new PrayerEngine(Presets::TUNISIA(), Language::FRENCH);
echo "--- Tunis, 2026-12-07 ---\n";
print_r($engine->calculate(36.8065, 10.1815, 'Africa/Tunis', new DateTime('2026-12-07')));
