<?php
namespace IslamicPrayer;

use DateTime;

class Language {
    const ENGLISH = 'en';
    const ARABIC = 'ar';
    const FRENCH = 'fr';
}

class Parameters {
    public float $fajrAngle;
    public ?float $ishaAngle;
    public ?int $ishaInterval;
    public int $asrFactor;
    public float $dhuhrBuffer;   // minutes (fractions autorisées)
    public float $maghribBuffer;
    public float $fajrBuffer;
    public float $ishaBuffer;

    public function __construct(float $fajrAngle, ?float $ishaAngle, ?int $ishaInterval, int $asrFactor, float $dhuhrBuffer, float $maghribBuffer, float $fajrBuffer = 0.0, float $ishaBuffer = 0.0) {
        $this->fajrAngle = $fajrAngle;
        $this->ishaAngle = $ishaAngle;
        $this->ishaInterval = $ishaInterval;
        $this->asrFactor = $asrFactor;
        $this->dhuhrBuffer = $dhuhrBuffer;
        $this->maghribBuffer = $maghribBuffer;
        $this->fajrBuffer = $fajrBuffer;
        $this->ishaBuffer = $ishaBuffer;
    }
}

class Presets {
    // Tunisie : aligné sur l'Institut National de la Météorologie (meteo.tn).
    // Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes de Fajr (-0,5)
    // et d'Icha (+0,5) reproduisent l'arrondi de l'INM.
    public static function TUNISIA(): Parameters { return new Parameters(18.0, 18.0, null, 1, 7, 2.5, -0.5, 0.5); }
    public static function UMM_AL_QURA(): Parameters { return new Parameters(18.5, null, 90, 1, 2, 1); }
    public static function UMM_AL_QURA_RAMADAN(): Parameters { return new Parameters(18.5, null, 120, 1, 2, 1); }
    public static function EGYPT(): Parameters { return new Parameters(19.5, 17.5, null, 1, 3, 2); }
    public static function MOROCCO(): Parameters { return new Parameters(19.0, 17.0, null, 1, 5, 3); }
    public static function ALGERIA(): Parameters { return new Parameters(18.0, 17.0, null, 1, 3, 2); }
    public static function HANAFI(): Parameters { return new Parameters(18.0, 18.0, null, 2, 3, 2); }
    public static function MWL(): Parameters { return new Parameters(18.0, 17.0, null, 1, 1, 1); }
}

class PrayerEngine {
    private Parameters $params;
    private string $lang;
    private array $labels = [
        'en' => ['fajr' => 'Fajr', 'sunrise' => 'Sunrise', 'dhuhr' => 'Dhuhr', 'asr' => 'Asr', 'maghrib' => 'Maghrib', 'isha' => 'Isha'],
        'ar' => ['fajr' => 'الفجر', 'sunrise' => 'الشروق', 'dhuhr' => 'الظهر', 'asr' => 'العصر', 'maghrib' => 'المغرب', 'isha' => 'العشاء'],
        'fr' => ['fajr' => 'Fajr (Sobh)', 'sunrise' => 'Chourouk', 'dhuhr' => 'Dohr', 'asr' => 'Asr', 'maghrib' => 'Maghreb', 'isha' => 'Icha']
    ];

    public function __construct(?Parameters $params = null, string $lang = Language::ENGLISH) {
        $this->params = $params ?? Presets::TUNISIA();
        $this->lang = $lang;
    }

    private function rad(float $deg): float { return deg2rad($deg); }
    private function deg(float $rad): float { return rad2deg($rad); }

    private function julianDate(DateTime $d): float {
        $year = (int)$d->format('Y');
        $month = (int)$d->format('m');
        $day = (int)$d->format('d');
        if ($month <= 2) { $year -= 1; $month += 12; }
        $a = floor($year / 100);
        $b = 2 - $a + floor($a / 4);
        return floor(365.25 * ($year + 4716)) + floor(30.6001 * ($month + 1)) + $day + $b - 1524.5;
    }

    private function sunCoords(float $jd): array {
        $d = $jd - 2451545.0;
        $g = 357.529 + 0.98560028 * $d;
        $q = 280.459 + 0.98564736 * $d;
        $l = $q + 1.915 * sin($this->rad($g)) + 0.020 * sin($this->rad(2 * $g));
        $e = 23.439 - 0.00000036 * $d;

        $decl = $this->deg(asin(sin($this->rad($e)) * sin($this->rad($l))));
        $ra = $this->deg(atan2(cos($this->rad($e)) * sin($this->rad($l)), cos($this->rad($l)))) / 15.0;
        $ra = fmod(fmod($ra, 24) + 24, 24);
        // Équation du temps en minutes, ramenée dans [-12 h, +12 h]
        $eqtH = fmod(fmod($q / 15.0 - $ra, 24) + 24, 24);
        if ($eqtH > 12) $eqtH -= 24;
        $eqt = $eqtH * 60.0;
        return [$decl, $eqt];
    }

    private function hourAngle(float $lat, float $decl, float $altitude): ?float {
        $phi = $this->rad($lat);
        $delta = $this->rad($decl);
        $a = $this->rad($altitude);
        $cosH = (sin($a) - sin($phi) * sin($delta)) / (cos($phi) * cos($delta));
        if ($cosH > 1.0 || $cosH < -1.0) return null;
        return $this->deg(acos($cosH));
    }

    private function formatTime(?float $hours): ?string {
        if ($hours === null) return null;
        $hours = fmod(fmod($hours, 24) + 24, 24);
        $h = floor($hours);
        $m = round(($hours - $h) * 60);
        if ($m == 60) { $h = fmod($h + 1, 24); $m = 0; }
        return sprintf("%02d:%02d", $h, $m);
    }

    /**
     * Horaires au format HH:MM. Une heure qui n'existe pas ce jour-là (régions polaires) vaut null.
     * Si l'angle de Fajr/Icha n'est jamais atteint (été en haute latitude), règle « angle-based » :
     * fraction angle/60 de la nuit avant le lever / après le coucher.
     */
    public function calculate(float $lat, float $lng, float $tz, ?DateTime $date = null): array {
        $d = $date ?? new DateTime();
        $jd = $this->julianDate($d); // 0h UT du jour demandé
        $p = $this->params;
        $coords = fn(float $t): array => $this->sunCoords($jd + ($t - $tz) / 24.0);
        $noonAt = fn(float $t): float => 12.0 + $tz - ($lng / 15.0) - ($coords($t)[1] / 60.0);

        // Heure où le soleil atteint une hauteur donnée (direction -1 : matin, +1 : soir).
        // Deux itérations : la position du soleil est recalculée à l'heure de l'évènement.
        $event = function ($altitude, int $direction, float $guess) use ($coords, $lat, $lng, $tz): ?float {
            $t = $guess;
            for ($i = 0; $i < 2; $i++) {
                list($decl, $eqt) = $coords($t);
                $alt = is_callable($altitude) ? $altitude($decl) : $altitude;
                if ($alt === null) return null;
                $h = $this->hourAngle($lat, $decl, $alt);
                if ($h === null) return null;
                $t = 12.0 + $tz - ($lng / 15.0) - ($eqt / 60.0) + $direction * $h / 15.0;
            }
            return $t;
        };

        $noon = $noonAt($noonAt(12.0));
        $dhuhr = $noon + ($p->dhuhrBuffer / 60.0);

        $sunrise = $event(-0.833, -1, $noon - 6.0);
        $sunset = $event(-0.833, 1, $noon + 6.0);
        if ($sunrise === null || $sunset === null) { $sunrise = null; $sunset = null; }
        $maghrib = $sunset !== null ? $sunset + ($p->maghribBuffer / 60.0) : null;
        $night = $sunset !== null ? 24.0 - ($sunset - $sunrise) : null;

        // Asr ; deltaPhi >= 90 : le soleil ne se lève pas (nuit polaire), pas d'Asr
        $asr = $event(function (float $decl) use ($lat, $p): ?float {
            $deltaPhi = abs($lat - $decl);
            if ($deltaPhi >= 90.0) return null;
            return $this->deg(atan(1.0 / ($p->asrFactor + tan($this->rad($deltaPhi)))));
        }, 1, $noon + 3.0);

        $fajr = $event(-$p->fajrAngle, -1, $noon - 7.0);
        if ($fajr === null && $night !== null) $fajr = $sunrise - ($p->fajrAngle / 60.0) * $night;
        if ($fajr !== null) $fajr += $p->fajrBuffer / 60.0;

        $isha = null;
        if ($p->ishaInterval !== null) {
            $isha = $maghrib !== null ? $maghrib + ($p->ishaInterval / 60.0) : null;
        } else {
            $ishaAngle = $p->ishaAngle ?? 18.0;
            $isha = $event(-$ishaAngle, 1, $noon + 7.0);
            if ($isha === null && $night !== null) $isha = $sunset + ($ishaAngle / 60.0) * $night;
            if ($isha !== null) $isha += $p->ishaBuffer / 60.0;
        }

        $l = $this->labels[$this->lang] ?? $this->labels['en'];
        return [
            $l['fajr'] => $this->formatTime($fajr),
            $l['sunrise'] => $this->formatTime($sunrise),
            $l['dhuhr'] => $this->formatTime($dhuhr),
            $l['asr'] => $this->formatTime($asr),
            $l['maghrib'] => $this->formatTime($maghrib),
            $l['isha'] => $this->formatTime($isha),
        ];
    }
}
