# Islamic Prayer Times Engine

A robust, dependency-free, high-precision Islamic prayer time calculator written in **Python**, **TypeScript/JavaScript**, **PHP**, and **Go**.

Designed to account for real-world nuances:
- **Regional Conventions:** Tunisia (MAR), Saudi Arabia (Umm Al-Qura), Egypt (EGAS), Morocco (Habous), Algeria (MARG), Hanafi Standard, and MWL.
- **Liturgical Safety Buffers (*Ihtiyat / Tamkin*):** Configurable adjustments for Zawal, Maghrib, and Fajr.
- **Asr Juristic Schools:** Maliki, Shafi'i, Hanbali ($1\times$ shadow) vs. Hanafi ($2\times$ shadow).
- **Internationalization (i18n):** Native name mappings in English, Arabic, and French.

---

## Supported Presets

| Key | Region / Entity | Fajr Angle | Isha Rule | Default Asr |
|---|---|---|---|---|
| `TUNISIA` | Ministry of Religious Affairs (Tunisia) | 18.0° | 18.0° | Maliki (1x) |
| `UMM_AL_QURA` | Makkah / Saudi Arabia | 18.5° | +90 min | Hanbali (1x) |
| `UMM_AL_QURA_RAMADAN` | Makkah / Saudi Arabia (Ramadan) | 18.5° | +120 min | Hanbali (1x) |
| `EGYPT` | Egyptian General Authority of Survey | 19.5° | 17.5° | Shafi'i (1x) |
| `MOROCCO` | Ministry of Habous (Morocco) | 19.0° | 17.0° | Maliki (1x) |
| `ALGERIA` | Ministry of Religious Affairs (Algeria) | 18.0° | 17.0° | Maliki (1x) |
| `HANAFI` | Hanafi Jurisprudence (Pakistan, India, Turkey) | 18.0° | 18.0° | Hanafi (2x) |
| `MWL` | Muslim World League | 18.0° | 17.0° | Standard (1x) |

---

## Directory Structure

```text
islamic-prayer-times-engine/
├── python/
│   ├── prayer_engine/
│   │   ├── __init__.py
│   │   └── engine.py
│   └── example.py
├── typescript/
│   ├── src/
│   │   └── prayerEngine.ts
│   ├── package.json
│   └── tsconfig.json
├── php/
│   ├── src/
│   │   └── PrayerEngine.php
│   └── example.php
├── go/
│   ├── prayer/
│   │   └── engine.go
│   └── main.go
└── README.md
```

---

## Quick Starts

### Python
```python
from datetime import date
from prayer_engine.engine import PrayerEngine, Presets, Language

engine = PrayerEngine(preset=Presets.TUNISIA, lang=Language.ARABIC)
times = engine.calculate(lat=36.8065, lng=10.1815, tz=1.0, calc_date=date(2026, 12, 5))
print(times)
```

### TypeScript / Node.js
```typescript
import { PrayerEngine, Presets, Language } from './src/prayerEngine';

const engine = new PrayerEngine(Presets.TUNISIA, Language.FRENCH);
const times = engine.calculate(36.8065, 10.1815, 1.0, new Date('2026-12-05'));
console.log(times);
```

### PHP
```php
require_once __DIR__ . '/src/PrayerEngine.php';

use IslamicPrayer\PrayerEngine;
use IslamicPrayer\Presets;
use IslamicPrayer\Language;

$engine = new PrayerEngine(Presets::TUNISIA(), Language::ARABIC);
$times = $engine->calculate(36.8065, 10.1815, 1.0, new DateTime('2026-12-05'));
print_r($times);
```

### Go
```go
package main

import (
    "fmt"
    "time"
    "islamic-prayer/prayer"
)

func main() {
    engine := prayer.NewPrayerEngine(prayer.PresetTunisia, prayer.LangEnglish)
    times := engine.Calculate(36.8065, 10.1815, 1.0, time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))
    fmt.Println(times)
}
```

---

## Examples

All outputs below were produced by the Python engine for **7 December 2026**. The four implementations share the same algorithm and presets, so they give the same times.

### 1. Tunis, Tunisia (preset aligned with meteo.tn)
```python
from datetime import date
from prayer_engine.engine import PrayerEngine, Presets, Language

engine = PrayerEngine(Presets.TUNISIA, Language.FRENCH)
print(engine.calculate(lat=36.8065, lng=10.1815, tz=1.0, calc_date=date(2026, 12, 7)))
```
```text
{'Fajr (Sobh)': '05:46', 'Chourouk': '07:19', 'Dohr': '12:18', 'Asr': '14:45', 'Maghreb': '17:05', 'Icha': '18:36'}
```

The same call with `Language.ARABIC`:
```text
{'الفجر': '05:46', 'الشروق': '07:19', 'الظهر': '12:18', 'العصر': '14:45', 'المغرب': '17:05', 'العشاء': '18:36'}
```

### 2. Other cities and presets
```python
d = date(2026, 12, 7)

PrayerEngine(Presets.UMM_AL_QURA).calculate(21.4225, 39.8262, 3.0, d)   # Makkah
PrayerEngine(Presets.EGYPT).calculate(30.0444, 31.2357, 2.0, d)         # Cairo
PrayerEngine(Presets.MOROCCO).calculate(33.5731, -7.5898, 1.0, d)       # Casablanca
PrayerEngine(Presets.HANAFI).calculate(33.6844, 73.0479, 5.0, d)        # Islamabad
```

| City | Preset | Fajr | Sunrise | Dhuhr | Asr | Maghrib | Isha |
|---|---|---|---|---|---|---|---|
| Makkah | `UMM_AL_QURA` | 05:24 | 06:46 | 12:14 | 15:17 | 17:39 | 19:09 |
| Cairo | `EGYPT` | 05:06 | 06:38 | 11:49 | 14:36 | 16:57 | 18:18 |
| Casablanca | `MOROCCO` | 06:48 | 08:21 | 13:27 | 16:04 | 18:25 | 19:46 |
| Islamabad | `HANAFI` (Asr 2×) | 05:30 | 06:59 | 12:02 | 15:21 | 17:01 | 18:28 |

> Longitudes **west** of Greenwich are negative (Casablanca: `-7.5898`). `tz` is the UTC offset in hours on that date, so enter the summer-time offset yourself where it applies (e.g. Paris in June: `2.0`).

### 3. Custom parameters
Build your own convention instead of a preset. Buffers are in minutes and may be fractional.

**Python**
```python
from prayer_engine.engine import Parameters

custom = Parameters(
    fajr_angle=18.0,
    isha_angle=17.0,      # or isha_angle=None, isha_interval=90 (minutes after Maghrib)
    asr_factor=1,         # 1 = Maliki/Shafi'i/Hanbali, 2 = Hanafi
    dhuhr_buffer=5,
    maghrib_buffer=3,
)
print(PrayerEngine(custom).calculate(36.8065, 10.1815, 1.0, date(2026, 12, 7)))
# {'Fajr': '05:46', 'Sunrise': '07:19', 'Dhuhr': '12:16', 'Asr': '14:45', 'Maghrib': '17:06', 'Isha': '18:30'}
```

**TypeScript**
```typescript
const custom = {
  fajrAngle: 18.0, ishaAngle: 17.0, ishaInterval: null,
  asrFactor: 1, dhuhrBuffer: 5, maghribBuffer: 3,
};
const times = new PrayerEngine(custom, Language.ENGLISH)
  .calculate(36.8065, 10.1815, 1.0, '2026-12-07'); // 'YYYY-MM-DD' avoids time-zone surprises
```

**PHP**
```php
use IslamicPrayer\Parameters;

// fajrAngle, ishaAngle, ishaInterval, asrFactor, dhuhrBuffer, maghribBuffer[, fajrBuffer, ishaBuffer]
$custom = new Parameters(18.0, 17.0, null, 1, 5, 3);
$times = (new PrayerEngine($custom, Language::ENGLISH))
    ->calculate(36.8065, 10.1815, 1.0, new DateTime('2026-12-07'));
```

**Go**
```go
isha := 17.0
custom := prayer.Parameters{
    FajrAngle: 18.0, IshaAngle: &isha, IshaInterval: nil,
    AsrFactor: 1, DhuhrBuffer: 5, MaghribBuffer: 3,
}
times := prayer.NewPrayerEngine(custom, prayer.LangEnglish).
    Calculate(36.8065, 10.1815, 1.0, time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
```

### 4. A whole month
```python
from datetime import date, timedelta

engine = PrayerEngine(Presets.TUNISIA, Language.FRENCH)
day = date(2026, 12, 1)
while day.month == 12:
    t = engine.calculate(36.8065, 10.1815, 1.0, day)
    print(day.isoformat(), " | ".join(f"{k} {v}" for k, v in t.items()))
    day += timedelta(days=1)
```

### 5. High latitudes
When the sun never rises or sets, the affected times are `None` (`null` in TypeScript/PHP) rather than invented values. When only the Fajr/Isha angle is never reached (summer nights), the *angle-based* rule is applied.

```python
# Tromsø, Norway – polar night
PrayerEngine(Presets.MWL).calculate(69.6492, 18.9553, 1.0, date(2026, 12, 7))
# {'Fajr': '06:12', 'Sunrise': None, 'Dhuhr': '11:37', 'Asr': None, 'Maghrib': None, 'Isha': '16:46'}

# Paris, France – summer solstice (Isha after midnight via the angle-based rule)
PrayerEngine(Presets.MWL).calculate(48.8566, 2.3522, 2.0, date(2026, 6, 21))
# {'Fajr': '03:26', 'Sunrise': '05:47', 'Dhuhr': '13:53', 'Asr': '18:10', 'Maghrib': '21:59', 'Isha': '01:07'}
```

---

## License
MIT License. Open source and free for commercial and personal usage.
