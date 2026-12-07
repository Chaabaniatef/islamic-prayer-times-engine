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

## License
MIT License. Open source and free for commercial and personal usage.
