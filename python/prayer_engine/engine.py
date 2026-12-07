import math
from datetime import date
from enum import Enum
from typing import Dict, Optional


class Language(Enum):
    ENGLISH = "en"
    ARABIC = "ar"
    FRENCH = "fr"


LABELS = {
    Language.ENGLISH: {
        "fajr": "Fajr",
        "sunrise": "Sunrise",
        "dhuhr": "Dhuhr",
        "asr": "Asr",
        "maghrib": "Maghrib",
        "isha": "Isha",
    },
    Language.ARABIC: {
        "fajr": "الفجر",
        "sunrise": "الشروق",
        "dhuhr": "الظهر",
        "asr": "العصر",
        "maghrib": "المغرب",
        "isha": "العشاء",
    },
    Language.FRENCH: {
        "fajr": "Fajr (Sobh)",
        "sunrise": "Chourouk",
        "dhuhr": "Dohr",
        "asr": "Asr",
        "maghrib": "Maghreb",
        "isha": "Icha",
    },
}


class Parameters:
    def __init__(
        self,
        fajr_angle: float = 18.0,
        isha_angle: Optional[float] = 18.0,
        isha_interval: Optional[int] = None,
        asr_factor: int = 1,  # 1: Maliki/Shafi/Hanbali, 2: Hanafi
        dhuhr_buffer: float = 4,  # Minutes added after solar noon for Zawal
        maghrib_buffer: float = 2,  # Minutes (fractions allowed, e.g. 2.5)
        fajr_buffer: float = 0,
        isha_buffer: float = 0,
    ):
        self.fajr_angle = fajr_angle
        self.isha_angle = isha_angle
        self.isha_interval = isha_interval
        self.asr_factor = asr_factor
        self.dhuhr_buffer = dhuhr_buffer
        self.maghrib_buffer = maghrib_buffer
        self.fajr_buffer = fajr_buffer
        self.isha_buffer = isha_buffer


class Presets:
    # Tunisie : aligné sur l'Institut National de la Météorologie (meteo.tn).
    # Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes
    # de Fajr (-0,5) et d'Icha (+0,5) reproduisent l'arrondi de l'INM
    # (Fajr arrondi à la minute inférieure, Maghreb et Icha à la minute supérieure).
    TUNISIA = Parameters(18.0, 18.0, None, 1, 7, 2.5, -0.5, 0.5)
    UMM_AL_QURA = Parameters(18.5, None, 90, 1, 2, 1, 0, 0)
    UMM_AL_QURA_RAMADAN = Parameters(18.5, None, 120, 1, 2, 1, 0, 0)
    EGYPT = Parameters(19.5, 17.5, None, 1, 3, 2, 0, 0)
    MOROCCO = Parameters(19.0, 17.0, None, 1, 5, 3, 0, 0)
    ALGERIA = Parameters(18.0, 17.0, None, 1, 3, 2, 0, 0)
    HANAFI = Parameters(18.0, 18.0, None, 2, 3, 2, 0, 0)
    MWL = Parameters(18.0, 17.0, None, 1, 1, 1, 0, 0)


class PrayerEngine:
    def __init__(self, preset: Optional[Parameters] = None, lang: Language = Language.ENGLISH):
        self.params = preset or Presets.TUNISIA
        self.lang = lang

    @staticmethod
    def _rad(deg: float) -> float:
        return math.radians(deg)

    @staticmethod
    def _deg(rad: float) -> float:
        return math.degrees(rad)

    @classmethod
    def _julian_date(cls, d: date) -> float:
        year, month, day = d.year, d.month, d.day
        if month <= 2:
            year -= 1
            month += 12
        a = math.floor(year / 100)
        b = 2 - a + math.floor(a / 4)
        return math.floor(365.25 * (year + 4716)) + math.floor(30.6001 * (month + 1)) + day + b - 1524.5

    def _sun_coords(self, jd: float):
        d = jd - 2451545.0
        g = 357.529 + 0.98560028 * d
        q = 280.459 + 0.98564736 * d
        l = q + 1.915 * math.sin(self._rad(g)) + 0.020 * math.sin(self._rad(2 * g))
        e = 23.439 - 0.00000036 * d

        decl = self._deg(math.asin(math.sin(self._rad(e)) * math.sin(self._rad(l))))
        ra = self._deg(math.atan2(
            math.cos(self._rad(e)) * math.sin(self._rad(l)),
            math.cos(self._rad(l))
        )) / 15.0
        # Équation du temps en minutes, ramenée dans [-12 h, +12 h]
        eqt_h = (q / 15.0 - ra) % 24.0
        if eqt_h > 12.0:
            eqt_h -= 24.0
        eqt = eqt_h * 60.0
        return decl, eqt

    def _hour_angle(self, lat: float, decl: float, altitude: float) -> Optional[float]:
        phi = self._rad(lat)
        delta = self._rad(decl)
        a = self._rad(altitude)
        cos_h = (math.sin(a) - math.sin(phi) * math.sin(delta)) / (math.cos(phi) * math.cos(delta))
        if cos_h > 1.0 or cos_h < -1.0:
            return None
        return self._deg(math.acos(cos_h))

    @staticmethod
    def _format_time(hours: Optional[float]) -> Optional[str]:
        if hours is None:
            return None
        hours = hours % 24
        h = int(hours)
        m = int(round((hours - h) * 60))
        if m == 60:
            h = (h + 1) % 24
            m = 0
        return f"{h:02d}:{m:02d}"

    def calculate(self, lat: float, lng: float, tz: float, calc_date: Optional[date] = None) -> Dict[str, Optional[str]]:
        """Renvoie les horaires au format HH:MM.

        Une heure qui n'existe pas ce jour-là (soleil qui ne se lève/couche pas,
        régions polaires) vaut None au lieu d'une valeur inventée.
        Si seul l'angle de Fajr ou d'Icha n'est jamais atteint (été en haute
        latitude), on applique la règle « angle-based » : une fraction
        angle/60 de la nuit avant le lever (Fajr) ou après le coucher (Icha).
        """
        d = calc_date or date.today()
        jd = self._julian_date(d)  # 0h UT du jour demandé

        def coords(local_hours: float):
            """Déclinaison et équation du temps à l'heure locale donnée."""
            return self._sun_coords(jd + (local_hours - tz) / 24.0)

        def noon_at(local_hours: float) -> float:
            _, eqt = coords(local_hours)
            return 12.0 + tz - (lng / 15.0) - (eqt / 60.0)

        def event(altitude, direction: int, guess: float) -> Optional[float]:
            """Heure où le soleil atteint `altitude` (degrés, ou fonction de la déclinaison).
            direction = -1 avant midi (matin), +1 après midi (soir).
            Deux itérations : la position du soleil est recalculée à l'heure de l'évènement."""
            t = guess
            for _ in range(2):
                decl, eqt = coords(t)
                alt = altitude(decl) if callable(altitude) else altitude
                if alt is None:
                    return None
                h = self._hour_angle(lat, decl, alt)
                if h is None:
                    return None
                t = 12.0 + tz - (lng / 15.0) - (eqt / 60.0) + direction * h / 15.0
            return t

        noon = noon_at(noon_at(12.0))
        dhuhr = noon + (self.params.dhuhr_buffer / 60.0)

        # Lever et coucher du soleil (-0.833°)
        sunrise = event(-0.833, -1, noon - 6.0)
        sunset = event(-0.833, +1, noon + 6.0)
        if sunrise is None or sunset is None:
            sunrise = sunset = maghrib = None
            night = None
        else:
            maghrib = sunset + (self.params.maghrib_buffer / 60.0)
            night = 24.0 - (sunset - sunrise)

        # Asr : hauteur où l'ombre vaut asr_factor fois l'objet + l'ombre de midi
        def asr_altitude(decl: float) -> Optional[float]:
            delta_phi = abs(lat - decl)
            if delta_phi >= 90.0:  # le soleil ne se lève pas (nuit polaire)
                return None
            cot_a = self.params.asr_factor + math.tan(self._rad(delta_phi))
            return self._deg(math.atan(1.0 / cot_a))
        asr = event(asr_altitude, +1, noon + 3.0)

        # Fajr
        fajr = event(-self.params.fajr_angle, -1, noon - 7.0)
        if fajr is None and night is not None:
            fajr = sunrise - (self.params.fajr_angle / 60.0) * night
        if fajr is not None:
            fajr += self.params.fajr_buffer / 60.0

        # Isha
        if self.params.isha_interval is not None:
            isha = maghrib + (self.params.isha_interval / 60.0) if maghrib is not None else None
        else:
            isha = event(-self.params.isha_angle, +1, noon + 7.0)
            if isha is None and night is not None:
                isha = sunset + (self.params.isha_angle / 60.0) * night
            if isha is not None:
                isha += self.params.isha_buffer / 60.0

        labels = LABELS.get(self.lang, LABELS[Language.ENGLISH])
        return {
            labels["fajr"]: self._format_time(fajr),
            labels["sunrise"]: self._format_time(sunrise),
            labels["dhuhr"]: self._format_time(dhuhr),
            labels["asr"]: self._format_time(asr),
            labels["maghrib"]: self._format_time(maghrib),
            labels["isha"]: self._format_time(isha),
        }
