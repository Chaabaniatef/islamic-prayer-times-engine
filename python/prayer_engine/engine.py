"""Islamic prayer times engine (Python).

Sources des paramètres :
- angles : API AlAdhan, https://api.aladhan.com/v1/methods
- marges (décalages) : celles publiées par AlAdhan pour chaque méthode
  (ex. Maroc Dohr +5 / Maghreb +5 ; Diyanet Chourouk -7, Dohr +5, Asr +4, Maghreb +7)
- Tunisie : aligné sur l'INM (meteo.tn)
- formules : praytimes.org/calculation (USNO, -0,833°, hautes latitudes, minuit)
"""
import math
from datetime import date, datetime
from enum import Enum
from typing import Dict, Optional, Union

try:
    from zoneinfo import ZoneInfo
except ImportError:  # Python < 3.9
    ZoneInfo = None  # type: ignore


class Language(Enum):
    ENGLISH = "en"
    ARABIC = "ar"
    FRENCH = "fr"


ORDER = ["imsak", "fajr", "sunrise", "dhuhr", "asr", "maghrib", "isha", "midnight"]

LABELS = {
    Language.ENGLISH: {
        "imsak": "Imsak",
        "fajr": "Fajr",
        "sunrise": "Sunrise",
        "dhuhr": "Dhuhr",
        "asr": "Asr",
        "maghrib": "Maghrib",
        "isha": "Isha",
        "midnight": "Midnight",
    },
    Language.ARABIC: {
        "imsak": "الإمساك",
        "fajr": "الفجر",
        "sunrise": "الشروق",
        "dhuhr": "الظهر",
        "asr": "العصر",
        "maghrib": "المغرب",
        "isha": "العشاء",
        "midnight": "منتصف الليل",
    },
    Language.FRENCH: {
        "imsak": "Imsak",
        "fajr": "Fajr (Sobh)",
        "sunrise": "Chourouk",
        "dhuhr": "Dohr",
        "asr": "Asr",
        "maghrib": "Maghreb",
        "isha": "Icha",
        "midnight": "Minuit",
    },
}


class HighLatRule(Enum):
    """Règles pour les hautes latitudes (praytimes.org)."""
    NONE = "none"                        # aucune : heure inexistante = None
    ANGLE_BASED = "angle_based"          # angle/60 de la nuit
    ONE_SEVENTH = "one_seventh"          # 1/7 de la nuit
    MIDDLE_OF_NIGHT = "middle_of_night"  # 1/2 de la nuit


class Rounding(Enum):
    NEAREST = "nearest"  # minute la plus proche
    UP = "up"            # minute supérieure
    DOWN = "down"        # minute inférieure
    SAFE = "safe"        # ihtiyat : Imsak et Chourouk vers le bas, le reste vers le haut


class Parameters:
    def __init__(
        self,
        fajr_angle: float = 18.0,
        isha_angle: Optional[float] = 18.0,
        isha_interval: Optional[float] = None,  # minutes après le Maghreb
        asr_factor: int = 1,  # 1 : Maliki/Shafi'i/Hanbali, 2 : Hanafi
        dhuhr_buffer: float = 0,  # minutes (fractions autorisées)
        maghrib_buffer: float = 0,
        fajr_buffer: float = 0,
        isha_buffer: float = 0,
        sunrise_buffer: float = 0,
        asr_buffer: float = 0,
        maghrib_angle: Optional[float] = None,  # méthodes chiites (Tehran 4,5°, Jafari 4°)
        midnight_mode: str = "standard",  # "standard" (coucher->lever) ou "jafari" (coucher->Fajr)
        rounding: Rounding = Rounding.NEAREST,
        twilight_dip: bool = False,  # l'altitude abaisse aussi les angles de Fajr/Icha (pratique de l'INM)
        elevation_ref: float = 0.0,  # altitude (m) déjà prise en compte par les marges du préréglage
    ):
        self.fajr_angle = fajr_angle
        self.isha_angle = isha_angle
        self.isha_interval = isha_interval
        self.asr_factor = asr_factor
        self.dhuhr_buffer = dhuhr_buffer
        self.maghrib_buffer = maghrib_buffer
        self.fajr_buffer = fajr_buffer
        self.isha_buffer = isha_buffer
        self.sunrise_buffer = sunrise_buffer
        self.asr_buffer = asr_buffer
        self.maghrib_angle = maghrib_angle
        self.midnight_mode = midnight_mode
        self.rounding = rounding
        self.twilight_dip = twilight_dip
        self.elevation_ref = elevation_ref


P = Parameters


class Presets:
    # Tunisie : aligné sur l'Institut National de la Météorologie (meteo.tn).
    # Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes
    # de Fajr (-0,5) et d'Icha (+0,5) reproduisent l'arrondi de l'INM.
    # Marges calées sur Tunis (12 m) ; au-dessus, l'INM abaisse l'horizon ET les angles
    # de Fajr/Icha de 0,0347 x (racine(h) - racine(12)) degrés : passer elevation=h.
    TUNISIA = P(18.0, 18.0, None, 1, 7, 2.5, -0.5, 0.5, twilight_dip=True, elevation_ref=12.0)
    UMM_AL_QURA = P(18.5, None, 90)
    UMM_AL_QURA_RAMADAN = P(18.5, None, 120)
    EGYPT = P(19.5, 17.5)
    MOROCCO = P(19.0, 17.0, None, 1, dhuhr_buffer=5, maghrib_buffer=5)
    ALGERIA = P(18.0, 17.0)
    KARACHI = P(18.0, 18.0)
    HANAFI = P(18.0, 18.0, None, 2)  # Karachi + Asr hanafite
    MWL = P(18.0, 17.0)
    ISNA = P(15.0, 15.0)
    DIYANET = P(18.0, 17.0, None, 1, dhuhr_buffer=5, maghrib_buffer=7, sunrise_buffer=-7, asr_buffer=4)
    UOIF = P(12.0, 12.0)
    DUBAI = P(18.2, 18.2, None, 1, dhuhr_buffer=3, maghrib_buffer=3)
    GULF = P(19.5, None, 90)
    KUWAIT = P(18.0, 17.5)
    QATAR = P(18.0, None, 90)
    SINGAPORE = P(20.0, 18.0)
    JAKIM = P(20.0, 18.0)
    KEMENAG = P(20.0, 18.0)
    RUSSIA = P(16.0, 15.0)
    JORDAN = P(18.0, 18.0, None, 1, maghrib_buffer=5)
    PORTUGAL = P(18.0, None, 77, 1, maghrib_buffer=3)
    TEHRAN = P(17.7, 14.0, maghrib_angle=4.5, midnight_mode="jafari")
    JAFARI = P(16.0, 14.0, maghrib_angle=4.0, midnight_mode="jafari")


TzLike = Union[float, int, str]


class PrayerEngine:
    def __init__(
        self,
        preset: Optional[Parameters] = None,
        lang: Language = Language.ENGLISH,
        high_lat_rule: HighLatRule = HighLatRule.ANGLE_BASED,
        elevation: float = 0.0,  # mètres au-dessus de l'horizon environnant
        asr_factor: Optional[int] = None,  # 1 ou 2 : remplace l'école du préréglage
        imsak_minutes: float = 10.0,  # Imsak = Fajr - imsak_minutes
    ):
        self.params = preset or Presets.TUNISIA
        self.lang = lang
        self.high_lat_rule = high_lat_rule
        self.elevation = max(0.0, elevation)
        self.asr_factor = asr_factor or self.params.asr_factor
        self.imsak_minutes = imsak_minutes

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
        return decl, eqt_h * 60.0

    def _hour_angle(self, lat: float, decl: float, altitude: float) -> Optional[float]:
        phi = self._rad(lat)
        delta = self._rad(decl)
        a = self._rad(altitude)
        cos_h = (math.sin(a) - math.sin(phi) * math.sin(delta)) / (math.cos(phi) * math.cos(delta))
        if cos_h > 1.0 or cos_h < -1.0:
            return None
        return self._deg(math.acos(cos_h))

    @staticmethod
    def utc_offset(tz: TzLike, d: date) -> float:
        """Décalage UTC en heures. tz : nombre (ex. 1.0) ou fuseau IANA (ex. 'Africa/Tunis').
        Pour un fuseau nommé, l'heure d'été est prise en compte (décalage à midi local)."""
        if isinstance(tz, (int, float)):
            return float(tz)
        if ZoneInfo is None:
            raise RuntimeError("Fuseau nommé : Python 3.9+ (zoneinfo) requis")
        off = datetime(d.year, d.month, d.day, 12, tzinfo=ZoneInfo(tz)).utcoffset()
        return off.total_seconds() / 3600.0

    @staticmethod
    def _format_time(hours: Optional[float], mode: str) -> Optional[str]:
        if hours is None:
            return None
        minutes = (hours % 24) * 60.0
        eps = 1e-9
        if mode == "up":
            m = math.ceil(minutes - eps)
        elif mode == "down":
            m = math.floor(minutes + eps)
        else:
            m = int(math.floor(minutes + 0.5))
        m %= 1440
        return f"{m // 60:02d}:{m % 60:02d}"

    def _round_mode(self, key: str) -> str:
        r = self.params.rounding
        if r == Rounding.SAFE:
            return "down" if key in ("imsak", "sunrise") else "up"
        return r.value

    def calculate(
        self, lat: float, lng: float, tz: TzLike, calc_date: Optional[date] = None
    ) -> Dict[str, Optional[str]]:
        """Renvoie les horaires au format HH:MM, dans l'ordre Imsak -> Minuit.

        tz : décalage en heures (1.0) ou fuseau IANA ('Africa/Tunis', heure d'été comprise).
        Une heure qui n'existe pas ce jour-là (régions polaires) vaut None.
        """
        d = calc_date or date.today()
        tzh = self.utc_offset(tz, d)
        p = self.params
        jd = self._julian_date(d)  # 0h UT du jour demandé

        def coords(local_hours: float):
            return self._sun_coords(jd + (local_hours - tzh) / 24.0)

        def noon_at(local_hours: float) -> float:
            _, eqt = coords(local_hours)
            return 12.0 + tzh - (lng / 15.0) - (eqt / 60.0)

        def event(altitude, direction: int, guess: float) -> Optional[float]:
            """Heure où le soleil atteint `altitude` (degrés, ou fonction de la déclinaison).
            direction = -1 le matin, +1 le soir. Deux itérations : la position du
            soleil est recalculée à l'heure de l'évènement."""
            t = guess
            for _ in range(2):
                decl, eqt = coords(t)
                alt = altitude(decl) if callable(altitude) else altitude
                if alt is None:
                    return None
                h = self._hour_angle(lat, decl, alt)
                if h is None:
                    return None
                t = 12.0 + tzh - (lng / 15.0) - (eqt / 60.0) + direction * h / 15.0
            return t

        noon = noon_at(noon_at(12.0))

        # Lever et coucher : -0,833° (réfraction + demi-diamètre), abaissé avec l'altitude
        # dip : abaissement de l'horizon dû à l'altitude, au-delà de l'altitude de référence
        dip = 0.0347 * max(0.0, math.sqrt(self.elevation) - math.sqrt(max(0.0, p.elevation_ref)))
        tw = dip if p.twilight_dip else 0.0
        horizon = -0.833 - dip
        sunrise = event(horizon, -1, noon - 6.0)
        sunset = event(horizon, +1, noon + 6.0)
        if sunrise is None or sunset is None:
            sunrise = sunset = None
        night = 24.0 - (sunset - sunrise) if sunrise is not None else None

        # Asr : ombre = facteur x objet + ombre de midi (déclinaison recalculée à l'heure de l'Asr)
        def asr_altitude(decl: float) -> Optional[float]:
            delta_phi = abs(lat - decl)
            if delta_phi >= 90.0:  # le soleil ne se lève pas (nuit polaire)
                return None
            return self._deg(math.atan(1.0 / (self.asr_factor + math.tan(self._rad(delta_phi)))))

        asr = event(asr_altitude, +1, noon + 3.0)

        def portion(angle: float) -> Optional[float]:
            """Durée maximale (heures) entre coucher et Icha / Fajr et lever."""
            if night is None or self.high_lat_rule == HighLatRule.NONE:
                return None
            k = {HighLatRule.ANGLE_BASED: angle / 60.0,
                 HighLatRule.ONE_SEVENTH: 1.0 / 7.0,
                 HighLatRule.MIDDLE_OF_NIGHT: 0.5}[self.high_lat_rule]
            return k * night

        # Fajr
        fajr = event(-(p.fajr_angle + tw), -1, noon - 7.0)
        port = portion(p.fajr_angle + tw)
        if port is not None and (fajr is None or sunrise - fajr > port):
            fajr = sunrise - port

        # Maghreb (au coucher, ou par angle pour les méthodes chiites)
        maghrib = sunset
        if p.maghrib_angle is not None:
            maghrib = event(-(p.maghrib_angle + tw), +1, noon + 6.5)
            port = portion(p.maghrib_angle + tw)
            if port is not None and (maghrib is None or maghrib - sunset > port):
                maghrib = sunset + port

        # Icha
        if p.isha_interval is not None:
            isha = None
            if maghrib is not None:
                isha = maghrib + (p.maghrib_buffer + p.isha_interval) / 60.0
        else:
            isha = event(-(p.isha_angle + tw), +1, noon + 7.0)
            port = portion(p.isha_angle + tw)
            if port is not None and (isha is None or isha - sunset > port):
                isha = sunset + port

        # Minuit : milieu de coucher -> lever (standard) ou coucher -> Fajr (jafari)
        midnight = None
        if sunset is not None:
            if p.midnight_mode == "jafari":
                if fajr is not None:
                    midnight = sunset + (fajr + 24.0 - sunset) / 2.0
            else:
                midnight = sunset + night / 2.0

        def add(t: Optional[float], minutes: float) -> Optional[float]:
            return None if t is None else t + minutes / 60.0

        values = {
            "fajr": add(fajr, p.fajr_buffer),
            "sunrise": add(sunrise, p.sunrise_buffer),
            "dhuhr": add(noon, p.dhuhr_buffer),
            "asr": add(asr, p.asr_buffer),
            "maghrib": add(maghrib, p.maghrib_buffer),
            "isha": add(isha, p.isha_buffer),
            "midnight": midnight,
        }
        values["imsak"] = add(values["fajr"], -self.imsak_minutes)

        labels = LABELS.get(self.lang, LABELS[Language.ENGLISH])
        return {labels[k]: self._format_time(values[k], self._round_mode(k)) for k in ORDER}
