from datetime import date
from prayer_engine.engine import PrayerEngine, Presets, Language

engine = PrayerEngine(preset=Presets.TUNISIA, lang=Language.ARABIC)
schedule = engine.calculate(lat=36.8065, lng=10.1815, tz=1.0, calc_date=date(2026, 12, 5))
print("--- Schedule (Tunis / Manouba) ---")
for k, v in schedule.items():
    print(f"{k}: {v}")
