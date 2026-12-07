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
| `TUNISIA` | Tunisia, aligned with INM (meteo.tn) | 18° | 18° | Dhuhr +7, Maghrib +2.5, Fajr −0.5, Isha +0.5; altitude as INM (see [Tunisia](#tunisia-altitude)) |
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
- Tunisia: fitted to the Institut National de la Météorologie (meteo.tn) on its published times for the 23 governorate seats, every month of 2026.
- Formulas: praytimes.org calculation page (USNO solar position, −0.833° horizon, high-latitude rules, midnight).

---

## Directory structure

```text
islamic-prayer-times-engine/
├── python/
│   ├── prayer_engine/
│   │   ├── __init__.py
│   │   └── engine.py
│   ├── example.py
│   └── pyproject.toml
├── typescript/
│   ├── src/
│   │   ├── prayerEngine.ts
│   │   └── example.ts
│   ├── package.json
│   └── tsconfig.json
├── php/
│   ├── src/PrayerEngine.php
│   ├── example.php
│   └── composer.json
├── go/
│   ├── prayer/engine.go
│   ├── cmd/example/main.go
│   └── go.mod
└── README.md
```

---

## Installation and quick starts

Each folder is a standalone package with no runtime dependency. Every example below prints the times for Tunis on 7 December 2026.

### Python (3.9+)
```bash
cd python
pip install .          # or: pip install "git+https://github.com/Chaabaniatef/islamic-prayer-times-engine.git#subdirectory=python"
python example.py
```
```python
from datetime import date
from prayer_engine import PrayerEngine, Presets, Language

engine = PrayerEngine(Presets.TUNISIA, Language.FRENCH)
print(engine.calculate(36.8065, 10.1815, "Africa/Tunis", date(2026, 12, 7)))
```
On Windows, time-zone names need the `tzdata` package, which `pip install` adds automatically.

### TypeScript / Node.js (14+)
```bash
cd typescript
npm install            # installs TypeScript and compiles to dist/
npm run example
```
```typescript
import { PrayerEngine, Presets, Language } from './src/prayerEngine'; // or from the built package

const engine = new PrayerEngine(Presets.TUNISIA, Language.FRENCH);
console.log(engine.calculate(36.8065, 10.1815, 'Africa/Tunis', '2026-12-07'));
```
A `'YYYY-MM-DD'` string or a `Date` both work; the result does not depend on the machine's time zone.

### PHP (8.0+)
```bash
cd php
php example.php
```
With Composer, add the `php/` folder as a path repository and require `chaabaniatef/islamic-prayer-times-engine`; `vendor/autoload.php` then loads the engine. Without Composer:
```php
require_once __DIR__ . '/src/PrayerEngine.php';

use IslamicPrayer\PrayerEngine;
use IslamicPrayer\Presets;
use IslamicPrayer\Language;

$engine = new PrayerEngine(Presets::TUNISIA(), Language::FRENCH);
print_r($engine->calculate(36.8065, 10.1815, 'Africa/Tunis', new DateTime('2026-12-07')));
```

### Go (1.21+)
```bash
cd go
go run ./cmd/example
```
In another module: `go get github.com/Chaabaniatef/islamic-prayer-times-engine/go` (the repository must be public, or listed in `GOPRIVATE`), then:
```go
import "github.com/Chaabaniatef/islamic-prayer-times-engine/go/prayer"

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

With the standard presets, elevation lowers the horizon for sunrise and sunset only (MWL, Tunis at 800 m: sunrise 07:13, Maghrib 17:08). The `TUNISIA` preset follows INM instead, see below.

<a id="tunisia-altitude"></a>
### Tunisia: altitude as computed by INM
INM lowers the horizon **and** the Fajr/Isha angles by `0.0347 × (√h − √12)` degrees, `h` being the town's altitude in metres (the preset's margins are calibrated on Tunis, 12 m). So pass the altitude for inland towns:

```python
PrayerEngine(Presets.TUNISIA, Language.FRENCH, elevation=750).calculate(36.184, 8.715, "Africa/Tunis", date(2026, 12, 7))  # Le Kef
# {'Imsak': '05:36', 'Fajr (Sobh)': '05:46', 'Chourouk': '07:18', 'Dohr': '12:24', 'Asr': '14:52', 'Maghreb': '17:17', 'Icha': '18:47', 'Minuit': '00:16'}
```
Without `elevation`, Le Kef would show Fajr 05:51, Maghrib 17:13 and Isha 18:42, up to 6 minutes off meteo.tn during the year.

INM coordinates of the governorate seats and their altitude (terrain model):

| Town | Lat | Lng | Alt. (m) | | Town | Lat | Lng | Alt. (m) |
|---|---|---|---|---|---|---|---|---|
| Tunis | 36.800 | 10.183 | 12 | | Béja | 36.726 | 9.192 | 209 |
| Ariana | 36.891 | 10.182 | 6 | | Jendouba | 36.500 | 8.783 | 145 |
| Ben Arous | 36.738 | 10.281 | 6 | | Le Kef | 36.184 | 8.715 | 750 |
| Manouba | 36.824 | 10.069 | 41 | | Siliana | 36.085 | 9.371 | 428 |
| Bizerte | 37.276 | 9.873 | 9 | | Kasserine | 35.168 | 8.836 | 674 |
| Nabeul | 36.451 | 10.735 | 11 | | Sidi Bouzid | 35.036 | 9.485 | 0 * |
| Zaghouan | 36.399 | 10.147 | 209 | | Kairouan | 35.677 | 10.097 | 0 * |
| Sousse | 35.833 | 10.639 | 13 | | Gafsa | 34.421 | 8.787 | 299 |
| Monastir | 35.775 | 10.831 | 13 | | Tozeur | 33.924 | 8.131 | 40 |
| Mahdia | 35.508 | 11.075 | 0 | | Gabès | 33.893 | 10.103 | 8 |
| Sfax | 34.733 | 10.750 | 4 | | Médenine | 33.345 | 10.494 | 89 |
| | | | | | Tataouine | 32.933 | 10.450 | 236 |

\* INM does not apply an altitude correction for Kairouan (66 m) and Sidi Bouzid (332 m): use `0`. Sidi Bouzid's Maghrib on meteo.tn is also about 2 minutes earlier than for its neighbours, which no rule here reproduces.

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

## Formulas

All four implementations run the same computation. Angles are in degrees, times in decimal hours of local time unless stated. Notation: $\varphi$ latitude (north positive), $\lambda$ longitude (east positive), $Z$ UTC offset in hours for that date, $h$ observer altitude in metres.

### 1. Julian day (0 h UT of the date)
With $Y, M, D$ the date, and $Y \leftarrow Y-1,\ M \leftarrow M+12$ when $M \le 2$:

$$A = \lfloor Y/100 \rfloor,\qquad B = 2 - A + \lfloor A/4 \rfloor$$

$$JD = \lfloor 365.25\,(Y+4716) \rfloor + \lfloor 30.6001\,(M+1) \rfloor + D + B - 1524.5$$

The Julian day of a local time $t$ is $JD + (t - Z)/24$.

### 2. Sun position (U.S. Naval Observatory approximation)
With $d = JD - 2451545.0$:

$$g = 357.529 + 0.98560028\,d \qquad q = 280.459 + 0.98564736\,d$$

$$L = q + 1.915 \sin g + 0.020 \sin 2g \qquad \varepsilon = 23.439 - 0.00000036\,d$$

$$\delta = \arcsin(\sin\varepsilon \,\sin L) \qquad RA = \tfrac{1}{15}\,\operatorname{atan2}(\cos\varepsilon \sin L,\ \cos L)$$

$$EqT = q/15 - RA \quad\text{(hours, reduced to } [-12, 12]\text{, then} \times 60 \text{ for minutes)}$$

$\delta$ is the declination, $EqT$ the equation of time.

### 3. Solar noon (Dhuhr)
$$T_{noon} = 12 + Z - \frac{\lambda}{15} - \frac{EqT}{60}$$

$EqT$ is taken at the noon itself: the formula is applied twice, starting from 12:00. **Dhuhr** $= T_{noon}$ + Dhuhr margin.

### 4. Time at which the sun reaches an altitude $\alpha$
$$\cos H = \frac{\sin\alpha - \sin\varphi \sin\delta}{\cos\varphi \cos\delta} \qquad T = T_{noon} \mp \frac{H}{15}$$

Minus before noon (Fajr, sunrise), plus after (Asr, Maghrib, Isha). $\delta$ and $EqT$ are recomputed at the estimated time $T$ and the formula is applied twice. If $|\cos H| > 1$ the sun never reaches $\alpha$ that day: the time does not exist (`None` / `null`), unless a high-latitude rule applies (§ 8).

| Time | Altitude $\alpha$ |
|---|---|
| Sunrise, sunset (Maghrib) | $-0.833° - \Delta$ |
| Fajr | $-(\text{Fajr angle} + \Delta_t)$ |
| Isha (angle methods) | $-(\text{Isha angle} + \Delta_t)$ |
| Maghrib by angle (`TEHRAN` 4.5°, `JAFARI` 4°) | $-(\text{Maghrib angle} + \Delta_t)$ |
| Asr | see § 5 |

$-0.833°$ is atmospheric refraction (34′) plus the sun's semi-diameter (16′).

### 5. Asr
The shadow of an object equals $k$ times its height plus its shadow at noon ($k = 1$ Maliki, Shafi'i, Hanbali; $k = 2$ Hanafi):

$$\alpha_{Asr} = \operatorname{arccot}\big(k + \tan|\varphi - \delta|\big) = \arctan\frac{1}{k + \tan|\varphi - \delta|}$$

$\delta$ is recomputed at the Asr time, then § 4 gives the time (afternoon side). No Asr when $|\varphi - \delta| \ge 90°$ (polar night).

### 6. Altitude correction
$$\Delta = 0.0347\,\big(\sqrt{h} - \sqrt{h_{ref}}\big) \text{ degrees, and } 0 \text{ if negative}$$

- Standard presets: $h_{ref} = 0$, and $\Delta$ lowers only the sunrise/sunset horizon ($\Delta_t = 0$).
- `TUNISIA` (INM practice): $h_{ref} = 12$ m (Tunis, on which the margins are calibrated) and the Fajr and Isha angles are also increased: $\Delta_t = \Delta$.

### 7. Isha by fixed interval
For `UMM_AL_QURA` (90 min, 120 in Ramadan), `GULF`, `QATAR` (90 min) and `PORTUGAL` (77 min):

$$\text{Isha} = \text{Maghrib (with its margin)} + \text{interval} + \text{Isha margin}$$

### 8. High latitudes
Let the night be $N = 24 - (\text{sunset} - \text{sunrise})$ and the allowed portion $P = r \cdot N$:

| Rule | $r$ |
|---|---|
| `angle_based` (default) | angle / 60 (e.g. 18° → 0.3) |
| `one_seventh` | 1/7 |
| `middle_of_night` | 1/2 |
| `none` | no adjustment |

If Fajr does not exist or sunrise − Fajr $> P$, then Fajr = sunrise − $P$. If Isha does not exist or Isha − sunset $> P$, then Isha = sunset + $P$. Maghrib by angle follows the same rule. If the sun does not rise or set that day, sunrise, Maghrib and midnight do not exist and no adjustment is made: Fajr, Asr and Isha are kept only if the sun reaches their altitude.

### 9. Imsak and midnight
$$\text{Imsak} = \text{Fajr (with its margin)} - 10 \text{ min (option `imsak_minutes`)}$$

$$\text{Midnight}_{standard} = \text{sunset} + \frac{N}{2} \qquad \text{Midnight}_{jafari} = \text{sunset} + \frac{(\text{Fajr} + 24) - \text{sunset}}{2}$$

Both use the times before margins. Jafari midnight is used by `TEHRAN` and `JAFARI`.

### 10. Margins (ihtiyat) and rounding
Each time then receives its preset margin in minutes (Fajr, sunrise, Dhuhr, Asr, Maghrib, Isha; fractions allowed). The result is rounded to the minute:

| Mode | Rule |
|---|---|
| `nearest` (default) | $\lfloor m + 0.5 \rfloor$ |
| `up` | $\lceil m \rceil$ |
| `down` | $\lfloor m \rfloor$ |
| `safe` | Imsak and sunrise down, all other times up |

### 11. Time zone
A numeric `tz` is used as is. For an IANA name (`"Africa/Tunis"`), $Z$ is the zone's UTC offset at local noon of the date, so daylight saving time is applied on the right days.

---

## Accuracy
- Against NOAA solar calculations (`astral`): 162 of 162 times within 1 minute.
- Against AlAdhan for 9 methods (7 Dec 2026): 62 of 70 times identical, 68 within 1 minute. AlAdhan's Asr is 30 to 90 seconds later than the exact astronomical Asr, which this engine matches to within a few seconds; Tehran midnight differs because AlAdhan uses the standard midnight.
- Against meteo.tn (23 governorate seats, 12 months of 2026, plus 53 days for Tunis; 1,585 times): with the altitudes above, 1,285 identical and 1,573 within 1 minute; the other 12 are Sidi Bouzid Maghrib times, off by 2 to 3 minutes. Tunis alone: 239 of 265 identical, all within 1 minute.

## License
MIT License. Open source and free for commercial and personal usage.
