<?php
/**
 * Islamic prayer times engine (PHP 8+).
 *
 * Sources des paramètres :
 * - angles : API AlAdhan, https://api.aladhan.com/v1/methods
 * - marges (décalages) : celles publiées par AlAdhan pour chaque méthode
 *   (ex. Maroc Dohr +5 / Maghreb +5 ; Diyanet Chourouk -7, Dohr +5, Asr +4, Maghreb +7)
 * - Tunisie : aligné sur l'INM (meteo.tn)
 * - formules : praytimes.org/calculation (USNO, -0,833°, hautes latitudes, minuit)
 */
namespace IslamicPrayer;

use DateTime;
use DateTimeInterface;
use DateTimeZone;

class Language {
    const ENGLISH = 'en';
    const ARABIC = 'ar';
    const FRENCH = 'fr';
}

/** Règles pour les hautes latitudes (praytimes.org). */
class HighLatRule {
    const NONE = 'none';
    const ANGLE_BASED = 'angle_based';
    const ONE_SEVENTH = 'one_seventh';
    const MIDDLE_OF_NIGHT = 'middle_of_night';
}

/** nearest : minute la plus proche ; up / down ; safe : Imsak et Chourouk vers le bas, le reste vers le haut. */
class Rounding {
    const NEAREST = 'nearest';
    const UP = 'up';
    const DOWN = 'down';
    const SAFE = 'safe';
}

class Parameters {
    public function __construct(
        public float $fajrAngle = 18.0,
        public ?float $ishaAngle = 18.0,
        public ?float $ishaInterval = null,   // minutes après le Maghreb
        public int $asrFactor = 1,            // 1 : Maliki/Shafi'i/Hanbali, 2 : Hanafi
        public float $dhuhrBuffer = 0.0,      // minutes (fractions autorisées)
        public float $maghribBuffer = 0.0,
        public float $fajrBuffer = 0.0,
        public float $ishaBuffer = 0.0,
        public float $sunriseBuffer = 0.0,
        public float $asrBuffer = 0.0,
        public ?float $maghribAngle = null,   // méthodes chiites (Tehran 4,5°, Jafari 4°)
        public string $midnightMode = 'standard', // 'standard' ou 'jafari'
        public string $rounding = Rounding::NEAREST,
        public bool $twilightDip = false,     // l'altitude abaisse aussi les angles de Fajr/Icha (pratique de l'INM)
        public float $elevationRef = 0.0,     // altitude (m) déjà prise en compte par les marges du préréglage
    ) {}
}

class Presets {
    // Tunisie : aligné sur l'Institut National de la Météorologie (meteo.tn).
    // Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes de Fajr (-0,5)
    // et d'Icha (+0,5) reproduisent l'arrondi de l'INM.
    // Marges calées sur Tunis (12 m) ; au-dessus, l'INM abaisse l'horizon ET les angles de
    // Fajr/Icha de 0,0347 x (racine(h) - racine(12)) degrés : passer $elevation.
    public static function TUNISIA(): Parameters { return new Parameters(18.0, 18.0, null, 1, 7, 2.5, -0.5, 0.5, twilightDip: true, elevationRef: 12.0); }
    public static function UMM_AL_QURA(): Parameters { return new Parameters(18.5, null, 90); }
    public static function UMM_AL_QURA_RAMADAN(): Parameters { return new Parameters(18.5, null, 120); }
    public static function EGYPT(): Parameters { return new Parameters(19.5, 17.5); }
    public static function MOROCCO(): Parameters { return new Parameters(19.0, 17.0, dhuhrBuffer: 5, maghribBuffer: 5); }
    public static function ALGERIA(): Parameters { return new Parameters(18.0, 17.0); }
    public static function KARACHI(): Parameters { return new Parameters(18.0, 18.0); }
    public static function HANAFI(): Parameters { return new Parameters(18.0, 18.0, asrFactor: 2); } // Karachi + Asr hanafite
    public static function MWL(): Parameters { return new Parameters(18.0, 17.0); }
    public static function ISNA(): Parameters { return new Parameters(15.0, 15.0); }
    public static function DIYANET(): Parameters { return new Parameters(18.0, 17.0, dhuhrBuffer: 5, maghribBuffer: 7, sunriseBuffer: -7, asrBuffer: 4); }
    public static function UOIF(): Parameters { return new Parameters(12.0, 12.0); }
    public static function DUBAI(): Parameters { return new Parameters(18.2, 18.2, dhuhrBuffer: 3, maghribBuffer: 3); }
    public static function GULF(): Parameters { return new Parameters(19.5, null, 90); }
    public static function KUWAIT(): Parameters { return new Parameters(18.0, 17.5); }
    public static function QATAR(): Parameters { return new Parameters(18.0, null, 90); }
    public static function SINGAPORE(): Parameters { return new Parameters(20.0, 18.0); }
    public static function JAKIM(): Parameters { return new Parameters(20.0, 18.0); }
    public static function KEMENAG(): Parameters { return new Parameters(20.0, 18.0); }
    public static function RUSSIA(): Parameters { return new Parameters(16.0, 15.0); }
    public static function JORDAN(): Parameters { return new Parameters(18.0, 18.0, maghribBuffer: 5); }
    public static function PORTUGAL(): Parameters { return new Parameters(18.0, null, 77, maghribBuffer: 3); }
    public static function TEHRAN(): Parameters { return new Parameters(17.7, 14.0, maghribAngle: 4.5, midnightMode: 'jafari'); }
    public static function JAFARI(): Parameters { return new Parameters(16.0, 14.0, maghribAngle: 4.0, midnightMode: 'jafari'); }
}

class PrayerEngine {
    const ORDER = ['imsak', 'fajr', 'sunrise', 'dhuhr', 'asr', 'maghrib', 'isha', 'midnight'];

    private Parameters $params;
    private string $lang;
    private string $highLatRule;
    private float $elevation;
    private int $asrFactor;
    private float $imsakMinutes;
    private array $labels = [
        'en' => ['imsak' => 'Imsak', 'fajr' => 'Fajr', 'sunrise' => 'Sunrise', 'dhuhr' => 'Dhuhr', 'asr' => 'Asr', 'maghrib' => 'Maghrib', 'isha' => 'Isha', 'midnight' => 'Midnight'],
        'ar' => ['imsak' => 'الإمساك', 'fajr' => 'الفجر', 'sunrise' => 'الشروق', 'dhuhr' => 'الظهر', 'asr' => 'العصر', 'maghrib' => 'المغرب', 'isha' => 'العشاء', 'midnight' => 'منتصف الليل'],
        'fr' => ['imsak' => 'Imsak', 'fajr' => 'Fajr (Sobh)', 'sunrise' => 'Chourouk', 'dhuhr' => 'Dohr', 'asr' => 'Asr', 'maghrib' => 'Maghreb', 'isha' => 'Icha', 'midnight' => 'Minuit'],
    ];

    /**
     * @param string   $highLatRule  HighLatRule::* (angle_based par défaut)
     * @param float    $elevation    mètres au-dessus de l'horizon environnant
     * @param int|null $asrFactor    1 ou 2 : remplace l'école du préréglage
     * @param float    $imsakMinutes Imsak = Fajr - imsakMinutes
     */
    public function __construct(
        ?Parameters $params = null,
        string $lang = Language::ENGLISH,
        string $highLatRule = HighLatRule::ANGLE_BASED,
        float $elevation = 0.0,
        ?int $asrFactor = null,
        float $imsakMinutes = 10.0
    ) {
        $this->params = $params ?? Presets::TUNISIA();
        $this->lang = $lang;
        $this->highLatRule = $highLatRule;
        $this->elevation = max(0.0, $elevation);
        $this->asrFactor = $asrFactor ?? $this->params->asrFactor;
        $this->imsakMinutes = $imsakMinutes;
    }

    private function rad(float $deg): float { return deg2rad($deg); }
    private function deg(float $rad): float { return rad2deg($rad); }

    private function julianDate(int $year, int $month, int $day): float {
        if ($month <= 2) { $year -= 1; $month += 12; }
        $a = floor($year / 100);
        $b = 2 - $a + floor($a / 4);
        return floor(365.25 * ($year + 4716)) + floor(30.6001 * ($month + 1)) + $day + $b - 1524.5;
    }

    /**
     * Décalage UTC en heures. $tz : nombre (ex. 1.0) ou fuseau IANA (ex. 'Africa/Tunis').
     * Pour un fuseau nommé, l'heure d'été est prise en compte (décalage à midi local).
     */
    public static function utcOffset(float|int|string $tz, int $year, int $month, int $day): float {
        if (!is_string($tz)) return (float)$tz;
        $zone = new DateTimeZone($tz);
        $noon = new DateTime(sprintf('%04d-%02d-%02d 12:00:00', $year, $month, $day), $zone);
        return $zone->getOffset($noon) / 3600.0;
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
        return [$decl, $eqtH * 60.0];
    }

    private function hourAngle(float $lat, float $decl, float $altitude): ?float {
        $phi = $this->rad($lat);
        $delta = $this->rad($decl);
        $a = $this->rad($altitude);
        $cosH = (sin($a) - sin($phi) * sin($delta)) / (cos($phi) * cos($delta));
        if ($cosH > 1.0 || $cosH < -1.0) return null;
        return $this->deg(acos($cosH));
    }

    private function roundMode(string $key): string {
        $r = $this->params->rounding;
        if ($r === Rounding::SAFE) return ($key === 'imsak' || $key === 'sunrise') ? Rounding::DOWN : Rounding::UP;
        return $r;
    }

    private function formatTime(?float $hours, string $mode): ?string {
        if ($hours === null) return null;
        $minutes = fmod(fmod($hours, 24) + 24, 24) * 60.0;
        $eps = 1e-9;
        if ($mode === Rounding::UP) $m = (int)ceil($minutes - $eps);
        elseif ($mode === Rounding::DOWN) $m = (int)floor($minutes + $eps);
        else $m = (int)floor($minutes + 0.5);
        $m = (($m % 1440) + 1440) % 1440;
        return sprintf("%02d:%02d", intdiv($m, 60), $m % 60);
    }

    /**
     * Horaires au format HH:MM, dans l'ordre Imsak -> Minuit.
     * $tz : décalage en heures (1.0) ou fuseau IANA ('Africa/Tunis', heure d'été comprise).
     * Une heure qui n'existe pas ce jour-là (régions polaires) vaut null.
     */
    public function calculate(float $lat, float $lng, float|int|string $tz, ?DateTimeInterface $date = null): array {
        $d = $date ?? new DateTime();
        $y = (int)$d->format('Y'); $mo = (int)$d->format('m'); $da = (int)$d->format('d');
        $tzh = self::utcOffset($tz, $y, $mo, $da);
        $jd = $this->julianDate($y, $mo, $da); // 0h UT du jour demandé
        $p = $this->params;
        $coords = fn(float $t): array => $this->sunCoords($jd + ($t - $tzh) / 24.0);
        $noonAt = fn(float $t): float => 12.0 + $tzh - ($lng / 15.0) - ($coords($t)[1] / 60.0);

        // Heure où le soleil atteint la hauteur donnée (direction -1 : matin, +1 : soir).
        // Deux itérations : la position du soleil est recalculée à l'heure de l'évènement.
        $event = function (float $alt, int $direction, float $guess) use ($coords, $lat, $lng, $tzh): ?float {
            $t = $guess;
            for ($i = 0; $i < 2; $i++) {
                [$decl, $eqt] = $coords($t);
                $h = $this->hourAngle($lat, $decl, $alt);
                if ($h === null) return null;
                $t = 12.0 + $tzh - ($lng / 15.0) - ($eqt / 60.0) + $direction * $h / 15.0;
            }
            return $t;
        };

        $noon = $noonAt($noonAt(12.0));

        // Lever et coucher : -0,833° (réfraction + demi-diamètre), abaissé avec l'altitude
        // dip : abaissement de l'horizon dû à l'altitude, au-delà de l'altitude de référence
        $dip = 0.0347 * max(0.0, sqrt($this->elevation) - sqrt(max(0.0, $p->elevationRef)));
        $tw = $p->twilightDip ? $dip : 0.0;
        $horizon = -0.833 - $dip;
        $sunrise = $event($horizon, -1, $noon - 6.0);
        $sunset = $event($horizon, 1, $noon + 6.0);
        if ($sunrise === null || $sunset === null) { $sunrise = null; $sunset = null; }
        $night = $sunset !== null ? 24.0 - ($sunset - $sunrise) : null;

        // Asr : ombre = facteur x objet + ombre de midi. Comme pour les autres heures, la
        // déclinaison est recalculée à l'heure de l'Asr (deux itérations).
        $asr = $noon + 3.0;
        for ($i = 0; $i < 2 && $asr !== null; $i++) {
            [$decl, $eqt] = $coords($asr);
            $deltaPhi = abs($lat - $decl);
            if ($deltaPhi >= 90.0) { $asr = null; break; } // nuit polaire
            $h = $this->hourAngle($lat, $decl, $this->deg(atan(1.0 / ($this->asrFactor + tan($this->rad($deltaPhi))))));
            $asr = $h === null ? null : 12.0 + $tzh - ($lng / 15.0) - ($eqt / 60.0) + $h / 15.0;
        }

        $portion = function (float $angle) use ($night): ?float {
            if ($night === null || $this->highLatRule === HighLatRule::NONE) return null;
            $k = match ($this->highLatRule) {
                HighLatRule::ANGLE_BASED => $angle / 60.0,
                HighLatRule::ONE_SEVENTH => 1.0 / 7.0,
                default => 0.5,
            };
            return $k * $night;
        };

        // Fajr
        $fajr = $event(-($p->fajrAngle + $tw), -1, $noon - 7.0);
        $port = $portion($p->fajrAngle + $tw);
        if ($port !== null && ($fajr === null || $sunrise - $fajr > $port)) $fajr = $sunrise - $port;

        // Maghreb (au coucher, ou par angle pour les méthodes chiites)
        $maghrib = $sunset;
        if ($p->maghribAngle !== null) {
            $maghrib = $event(-($p->maghribAngle + $tw), 1, $noon + 6.5);
            $port = $portion($p->maghribAngle + $tw);
            if ($port !== null && ($maghrib === null || $maghrib - $sunset > $port)) $maghrib = $sunset + $port;
        }

        // Icha
        $isha = null;
        if ($p->ishaInterval !== null) {
            if ($maghrib !== null) $isha = $maghrib + ($p->maghribBuffer + $p->ishaInterval) / 60.0;
        } else {
            $ishaAngle = ($p->ishaAngle ?? 18.0) + $tw;
            $isha = $event(-$ishaAngle, 1, $noon + 7.0);
            $port = $portion($ishaAngle);
            if ($port !== null && ($isha === null || $isha - $sunset > $port)) $isha = $sunset + $port;
        }

        // Minuit : milieu coucher -> lever (standard) ou coucher -> Fajr (jafari)
        $midnight = null;
        if ($sunset !== null) {
            if ($p->midnightMode === 'jafari') {
                if ($fajr !== null) $midnight = $sunset + ($fajr + 24.0 - $sunset) / 2.0;
            } else {
                $midnight = $sunset + $night / 2.0;
            }
        }

        $add = fn(?float $t, float $minutes): ?float => $t === null ? null : $t + $minutes / 60.0;
        $values = [
            'fajr' => $add($fajr, $p->fajrBuffer),
            'sunrise' => $add($sunrise, $p->sunriseBuffer),
            'dhuhr' => $add($noon, $p->dhuhrBuffer),
            'asr' => $add($asr, $p->asrBuffer),
            'maghrib' => $add($maghrib, $p->maghribBuffer),
            'isha' => $add($isha, $p->ishaBuffer),
            'midnight' => $midnight,
        ];
        $values['imsak'] = $add($values['fajr'], -$this->imsakMinutes);

        $l = $this->labels[$this->lang] ?? $this->labels['en'];
        $out = [];
        foreach (self::ORDER as $k) $out[$l[$k]] = $this->formatTime($values[$k], $this->roundMode($k));
        return $out;
    }
}
