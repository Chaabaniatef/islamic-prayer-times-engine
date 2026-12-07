# Islamic Prayer Times Engine

A dependency-free Islamic prayer time calculator written in **Python**, **TypeScript/JavaScript**, **PHP**, and **Go**. The four implementations share the same algorithm and presets and give identical results (checked on 864 cases × 8 times).

- **24 calculation methods**, with angles and offsets taken from published sources (see [Sources](#sources)).
- **Time zones:** a fixed UTC offset (`1.0`) or an IANA name (`"Europe/Paris"`), daylight saving time included.
- **Eight times:** Imsak, Fajr, Sunrise, Dhuhr, Asr, Maghrib, Isha and Midnight, in that order.
- **Asr schools:** Maliki, Shafi'i, Hanbali (shadow ×1) or Hanafi (shadow ×2), per preset or overridden.
- **High latitudes:** `none`, `angle_based` (default), `one_seventh`, `middle_of_night`. A time that does not exist that day is `None` / `null` (Go: `Valid == false`), never an invented value.
- **Elevation** (sunrise and sunset), **rounding** modes (`nearest`, `up`, `down`, `safe`), **Shia methods** (Maghrib by angle, Jafari midnight).
- **Labels** in English, Arabic and French.

---

## Supported presets

| Key | Authority / region | Fajr | Isha | Offsets (min) |
|---|---|---|---|---|
| `TUNISIA` | Tunisia, aligned with INM (meteo.tn) | 18° | 18° | Dhuhr +7, Maghrib +2.5, Fajr −0.5, Isha +0.5 |
| `UMM_AL_QURA` | Umm Al-Qura, Makkah | 18.5° | Maghrib + 90 min | — |
| `UMM_AL_QURA_RAMADAN` | Umm Al-Qura during Ramadan | 18.5° | Maghrib + 120 min | — |
| `EGYPT` | Egyptian General Authority of Survey | 19.5° | 17.5° | — |
| `MOROCCO` | Ministry of Habous, Morocco | 19° | 17° | Dhuhr +5, Maghrib +5 |
| `ALGERIA` | Ministry of Religious Affairs, Algeria | 18° | 17° | — |
| `KARACHI` | University of Islamic Sciences, Karachi | 18° | 18° | — |
| `HANAFI` | Karachi angles with Hanafi Asr (×2) | 18° | 18° | — |
| `MWL` | Muslim World League | 18° | 17° | — |
| `ISNA` | Islamic Society of North America | 15° | 15° | — |
| `DIYANET` | Diyanet İşleri Başkanlığı, Turkey | 18° | 17° | Sunrise −7, Dhuhr +5, Asr +4, Maghrib +7 |
| `UOIF` | Union des organisations islamiques de France | 12° | 12° | — |
| `DUBAI` | Dubai (UAE) | 18.2° | 18.2° | Dhuhr +3, Maghrib +3 |
| `GULF` | Gulf region | 19.5° | Maghrib + 90 min | — |
| `KUWAIT` | Kuwait | 18° | 17.5° | — |
| `QATAR` | Qatar | 18° | Maghrib + 90 min | — |
| `SINGAPORE` | MUIS, Singapore | 20° | 18° | — |
| `JAKIM` | JAKIM, Malaysia | 20° | 18° | — |
| `KEMENAG` | Kemenag, Indonesia | 20° | 18° | — |
| `RUSSIA` | Spiritual Administration of Muslims of Russia | 16° | 15° | — |
| `JORDAN` | Ministry of Awqaf, Jordan | 18° | 18° | Maghrib +5 |
| `PORTUGAL` | Comunidade Islâmica de Lisboa | 18° | Maghrib + 77 min | Maghrib +3 |
| `TEHRAN` | Institute of Geophysics, University of Tehran | 17.7° | 14° | Maghrib at 4.5°, Jafari midnight |
| `JAFARI` | Shia Ithna Ashari (Leva Institute, Qum) | 16° | 14° | Maghrib at 4°, Jafari midnight |

All presets use Asr ×1 except `HANAFI`. Any preset can be combined with Hanafi Asr through the `asr_factor` / `asrFactor` option. Turkey's official times are `DIYANET`, not `HANAFI`.

### Sources
- Angles: AlAdhan methods list (`https://api.aladhan.com/v1/methods`), cross-checked with the `adhan` library.
- Offsets: the offsets AlAdhan publishes for each method (e.g. Morocco, Diyanet, Dubai).
- Tunisia: fitted to the Institut National de la Météorologie (meteo.tn). Tunis 2026: every time within ±1 min, 239 of 265 exact.
- Formulas: praytimes.org calculation page (USNO solar position, −0.833° horizon, high-latitude rules, midnight).

---

## Directory structure

```text
islamic-prayer-times-engine/
├── python/
│   ├── prayer_engine/
│   │   ├── __init__.py
│   │   └── engine.py
│   └── example.py
├── typescript/src/prayerEngine.ts
├── php/src/PrayerEngine.php
├── go/prayer/engine.go
└── README.md
```

---

## Quick starts

### Python (3.9+ for IANA names)
```python
from datetime import date
from prayer_engine.engine import PrayerEngine, Presets, Language

engine = PrayerEngine(Presets.TUNISIA, Language.FRENCH)
print(engine.calculate(36.8065, 10.1815, "Africa/Tunis", date(2026, 12, 7)))
```

### TypeScript / Node.js
```typescript
import { PrayerEngine, Presets, Language } from './src/prayerEngine';

const engine = new PrayerEngine(Presets.TUNISIA, Language.FRENCH);
console.log(engine.calculate(36.8065, 10.1815, 'Africa/Tunis', '2026-12-07'));
```
A `'YYYY-MM-DD'` string or a `Date` both work; the result does not depend on the machine's time zone.

### PHP (8.0+)
```php
require_once __DIR__ . '/src/PrayerEngine.php';

use IslamicPrayer\PrayerEngine;
use IslamicPrayer\Presets;
use IslamicPrayer\Language;

$engine = new PrayerEngine(Presets::TUNISIA(), Language::FRENCH);
print_r($engine->calculate(36.8065, 10.1815, 'Africa/Tunis', new DateTime('2026-12-07')));
```

### Go
```go
engine := prayer.NewPrayerEngine(prayer.PresetTunisia, prayer.LangFrench)
times, err := engine.CalculateInZone(36.8065, 10.1815, "Africa/Tunis", time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
if err != nil {
    log.Fatal(err)
}
fmt.Println(times) // ordered list; times.Get("dhuhr"), times.Map()
```
`engine.Calculate(lat, lng, 1.0, date)` takes a fixed offset instead.

---

## Examples

All outputs are for **7 December 2026** unless stated.

### 1. Tunis (aligned with meteo.tn)
```python
PrayerEngine(Presets.TUNISIA, Language.FRENCH).calculate(36.8065, 10.1815, "Africa/Tunis", date(2026, 12, 7))
```
```text
{'Imsak': '05:36', 'Fajr (Sobh)': '05:46', 'Chourouk': '07:19', 'Dohr': '12:18', 'Asr': '14:45', 'Maghreb': '17:05', 'Icha': '18:36', 'Minuit': '00:11'}
```
With `Language.ARABIC`:
```text
{'الإمساك': '05:36', 'الفجر': '05:46', 'الشروق': '07:19', 'الظهر': '12:18', 'العصر': '14:45', 'المغرب': '17:05', 'العشاء': '18:36', 'منتصف الليل': '00:11'}
```

### 2. Other cities and methods
```python
d = date(2026, 12, 7)
PrayerEngine(Presets.UMM_AL_QURA).calculate(21.4225, 39.8262, "Asia/Riyadh", d)       # Makkah
PrayerEngine(Presets.DIYANET).calculate(41.0082, 28.9784, "Europe/Istanbul", d)       # Istanbul
PrayerEngine(Presets.ISNA).calculate(40.7128, -74.0060, "America/New_York", d)        # New York
```

| City | Preset | Imsak | Fajr | Sunrise | Dhuhr | Asr | Maghrib | Isha | Midnight |
|---|---|---|---|---|---|---|---|---|---|
| Makkah | `UMM_AL_QURA` | 05:14 | 05:24 | 06:46 | 12:12 | 15:17 | 17:38 | 19:08 | 00:12 |
| Cairo | `EGYPT` | 04:56 | 05:06 | 06:38 | 11:46 | 14:36 | 16:55 | 18:18 | 23:46 |
| Casablanca | `MOROCCO` | 05:38 | 05:48 | 07:21 | 12:27 | 15:04 | 17:27 | 18:46 | 00:22 |
| Istanbul | `DIYANET` | 06:27 | 06:37 | 08:08 | 13:00 | 15:22 | 17:43 | 19:09 | 00:55 |
| New York | `ISNA` | 05:35 | 05:45 | 07:06 | 11:48 | 14:10 | 16:28 | 17:50 | 23:47 |
| Paris | `UOIF` | 07:03 | 07:13 | 08:30 | 12:42 | 14:36 | 16:54 | 18:11 | 00:42 |
| Karachi | `KARACHI` | 05:33 | 05:43 | 07:04 | 12:23 | 15:23 | 17:43 | 19:04 | 00:23 |
| Islamabad | `HANAFI` (Asr ×2) | 05:20 | 05:30 | 06:59 | 11:59 | 15:21 | 16:59 | 18:28 | 23:59 |
| Tehran | `TEHRAN` | 05:21 | 05:31 | 07:01 | 11:56 | 14:33 | 17:11 | 18:01 | 23:11 |

Longitudes **west** of Greenwich are negative (Casablanca: `-7.5898`).

### 3. Daylight saving time
With an IANA name the offset is taken for that date (at local noon), so DST changes are automatic:
```python
PrayerEngine(Presets.MWL).calculate(48.8566, 2.3522, "Europe/Paris", date(2026, 3, 28))  # Dhuhr 12:56 (UTC+1)
PrayerEngine(Presets.MWL).calculate(48.8566, 2.3522, "Europe/Paris", date(2026, 3, 29))  # Dhuhr 13:55 (UTC+2)
```
A number (`1.0`, `5.5`) is still accepted as a fixed offset.

### 4. Engine options
| Option | Python | TypeScript (`options`) | PHP | Go (field) | Default |
|---|---|---|---|---|---|
| High-latitude rule | `high_lat_rule=HighLatRule.ONE_SEVENTH` | `highLatRule` | `$highLatRule` | `HighLatRule` | `angle_based` |
| Elevation (m) | `elevation=800` | `elevation` | `$elevation` | `Elevation` | `0` |
| Asr school override | `asr_factor=2` | `asrFactor` | `$asrFactor` | `AsrFactor` | preset |
| Imsak before Fajr (min) | `imsak_minutes=10` | `imsakMinutes` | `$imsakMinutes` | `ImsakMinutes` | `10` |

```python
from prayer_engine.engine import HighLatRule
PrayerEngine(Presets.MWL, Language.ENGLISH, high_lat_rule=HighLatRule.ONE_SEVENTH, elevation=300, asr_factor=2)
```
```typescript
new PrayerEngine(Presets.MWL, Language.ENGLISH, { highLatRule: HighLatRule.ONE_SEVENTH, elevation: 300, asrFactor: 2 });
```
```php
new PrayerEngine(Presets::MWL(), Language::ENGLISH, HighLatRule::ONE_SEVENTH, 300.0, 2);
```
```go
e := prayer.NewPrayerEngine(prayer.PresetMWL, prayer.LangEnglish)
e.HighLatRule, e.Elevation, e.AsrFactor = prayer.HighLatOneSeventh, 300, 2
```

Elevation lowers the horizon for sunrise and sunset only (Tunis at 800 m: sunrise 07:13, Maghrib 17:11). Use it for a site above its surroundings, not for a town on a plateau.

### 5. Custom parameters and rounding
Offsets are in minutes and may be fractional. `rounding` is `nearest` (default), `up`, `down` or `safe` (Imsak and sunrise rounded down, the other times up).

**Python**
```python
from prayer_engine.engine import Parameters, Rounding

custom = Parameters(
    fajr_angle=18.0,
    isha_angle=17.0,        # or isha_angle=None, isha_interval=90 (minutes after Maghrib)
    asr_factor=1,           # 1 = Maliki/Shafi'i/Hanbali, 2 = Hanafi
    dhuhr_buffer=5,
    maghrib_buffer=3,       # also: fajr_buffer, isha_buffer, sunrise_buffer, asr_buffer
    maghrib_angle=None,     # e.g. 4.0 for Shia methods
    midnight_mode="standard",  # or "jafari" (sunset to Fajr)
    rounding=Rounding.NEAREST,
)
print(PrayerEngine(custom).calculate(36.8065, 10.1815, "Africa/Tunis", date(2026, 12, 7)))
# {'Imsak': '05:36', 'Fajr': '05:46', 'Sunrise': '07:19', 'Dhuhr': '12:16', 'Asr': '14:45', 'Maghrib': '17:06', 'Isha': '18:30', 'Midnight': '00:11'}
```

**TypeScript**
```typescript
const custom = { fajrAngle: 18, ishaAngle: 17, ishaInterval: null, asrFactor: 1, dhuhrBuffer: 5, maghribBuffer: 3, rounding: 'nearest' as const };
new PrayerEngine(custom, Language.ENGLISH).calculate(36.8065, 10.1815, 'Africa/Tunis', '2026-12-07');
```

**PHP**
```php
use IslamicPrayer\Parameters;
$custom = new Parameters(18.0, 17.0, null, 1, dhuhrBuffer: 5, maghribBuffer: 3, rounding: 'nearest');
```

**Go**
```go
isha := 17.0
custom := prayer.Parameters{FajrAngle: 18, IshaAngle: &isha, AsrFactor: 1, DhuhrBuffer: 5, MaghribBuffer: 3, Rounding: prayer.RoundNearest}
```

### 6. High latitudes
```python
# Paris, summer solstice: the 18° Fajr angle is never reached
for rule in HighLatRule:
    print(rule.value, PrayerEngine(Presets.MWL, high_lat_rule=rule).calculate(48.8566, 2.3522, "Europe/Paris", date(2026, 6, 21)))
```
| Rule | Fajr | Isha |
|---|---|---|
| `none` | None | 01:07 |
| `angle_based` (default) | 03:26 | 00:11 |
| `one_seventh` | 04:40 | 23:05 |
| `middle_of_night` | 01:52 | 01:07 |

During polar night (Tromsø, 7 December) Sunrise, Asr, Maghrib and Midnight are `None`, while Fajr (06:12) and Isha (16:46) still exist because twilight does.

### 7. A whole month
```python
from datetime import timedelta
engine = PrayerEngine(Presets.TUNISIA, Language.FRENCH)
day = date(2026, 12, 1)
while day.month == 12:
    t = engine.calculate(36.8065, 10.1815, "Africa/Tunis", day)
    print(day.isoformat(), " | ".join(f"{k} {v}" for k, v in t.items()))
    day += timedelta(days=1)
```

---

## Accuracy
- Against NOAA solar calculations (`astral`): 162 of 162 times within 1 minute.
- Against AlAdhan for 9 methods (7 Dec 2026): 62 of 70 times identical, 68 within 1 minute. Remaining differences: Asr by 1–2 min (AlAdhan's own rounding) and Tehran midnight, where AlAdhan uses the standard midnight.
- Against meteo.tn (Tunis, 2026): all times within 1 minute. Inland towns at altitude (Jendouba, Tataouine) can differ by 2–3 minutes.

## License
MIT License. Open source and free for commercial and personal usage.
