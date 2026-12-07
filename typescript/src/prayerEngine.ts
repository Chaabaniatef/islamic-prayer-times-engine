/**
 * Islamic prayer times engine (TypeScript).
 *
 * Sources des paramètres :
 * - angles : API AlAdhan, https://api.aladhan.com/v1/methods
 * - marges (décalages) : celles publiées par AlAdhan pour chaque méthode
 *   (ex. Maroc Dohr +5 / Maghreb +5 ; Diyanet Chourouk -7, Dohr +5, Asr +4, Maghreb +7)
 * - Tunisie : aligné sur l'INM (meteo.tn)
 * - formules : praytimes.org/calculation (USNO, -0,833°, hautes latitudes, minuit)
 */
export enum Language {
  ENGLISH = 'en',
  ARABIC = 'ar',
  FRENCH = 'fr',
}

/** Règles pour les hautes latitudes (praytimes.org). */
export enum HighLatRule {
  NONE = 'none',
  ANGLE_BASED = 'angle_based',
  ONE_SEVENTH = 'one_seventh',
  MIDDLE_OF_NIGHT = 'middle_of_night',
}

/** nearest : minute la plus proche ; up / down ; safe : Imsak et Chourouk vers le bas, le reste vers le haut. */
export type Rounding = 'nearest' | 'up' | 'down' | 'safe';

export interface Parameters {
  fajrAngle: number;
  ishaAngle: number | null;
  ishaInterval: number | null; // minutes après le Maghreb
  asrFactor: number; // 1 : Maliki/Shafi'i/Hanbali, 2 : Hanafi
  dhuhrBuffer?: number; // minutes (fractions autorisées)
  maghribBuffer?: number;
  fajrBuffer?: number;
  ishaBuffer?: number;
  sunriseBuffer?: number;
  asrBuffer?: number;
  maghribAngle?: number | null; // méthodes chiites (Tehran 4,5°, Jafari 4°)
  midnightMode?: 'standard' | 'jafari';
  rounding?: Rounding;
  twilightDip?: boolean; // l'altitude abaisse aussi les angles de Fajr/Icha (pratique de l'INM)
  elevationRef?: number; // altitude (m) déjà prise en compte par les marges du préréglage
}

export interface EngineOptions {
  highLatRule?: HighLatRule;
  elevation?: number; // mètres
  asrFactor?: number; // remplace l'école du préréglage
  imsakMinutes?: number; // Imsak = Fajr - imsakMinutes (10 par défaut)
}

const P = (fajrAngle: number, ishaAngle: number | null, ishaInterval: number | null = null, extra: Partial<Parameters> = {}): Parameters =>
  ({ fajrAngle, ishaAngle, ishaInterval, asrFactor: 1, ...extra });

export const Presets: Record<string, Parameters> = {
  // Tunisie : aligné sur l'Institut National de la Météorologie (meteo.tn).
  // Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes de Fajr (-0,5)
  // et d'Icha (+0,5) reproduisent l'arrondi de l'INM.
  // Marges calées sur Tunis (12 m) ; au-dessus, l'INM abaisse l'horizon ET les angles de
  // Fajr/Icha de 0,0347 x (racine(h) - racine(12)) degrés : passer l'option elevation.
  TUNISIA: P(18.0, 18.0, null, { dhuhrBuffer: 7, maghribBuffer: 2.5, fajrBuffer: -0.5, ishaBuffer: 0.5, twilightDip: true, elevationRef: 12 }),
  UMM_AL_QURA: P(18.5, null, 90),
  UMM_AL_QURA_RAMADAN: P(18.5, null, 120),
  EGYPT: P(19.5, 17.5),
  MOROCCO: P(19.0, 17.0, null, { dhuhrBuffer: 5, maghribBuffer: 5 }),
  ALGERIA: P(18.0, 17.0),
  KARACHI: P(18.0, 18.0),
  HANAFI: P(18.0, 18.0, null, { asrFactor: 2 }), // Karachi + Asr hanafite
  MWL: P(18.0, 17.0),
  ISNA: P(15.0, 15.0),
  DIYANET: P(18.0, 17.0, null, { dhuhrBuffer: 5, maghribBuffer: 7, sunriseBuffer: -7, asrBuffer: 4 }),
  UOIF: P(12.0, 12.0),
  DUBAI: P(18.2, 18.2, null, { dhuhrBuffer: 3, maghribBuffer: 3 }),
  GULF: P(19.5, null, 90),
  KUWAIT: P(18.0, 17.5),
  QATAR: P(18.0, null, 90),
  SINGAPORE: P(20.0, 18.0),
  JAKIM: P(20.0, 18.0),
  KEMENAG: P(20.0, 18.0),
  RUSSIA: P(16.0, 15.0),
  JORDAN: P(18.0, 18.0, null, { maghribBuffer: 5 }),
  PORTUGAL: P(18.0, null, 77, { maghribBuffer: 3 }),
  TEHRAN: P(17.7, 14.0, null, { maghribAngle: 4.5, midnightMode: 'jafari' }),
  JAFARI: P(16.0, 14.0, null, { maghribAngle: 4.0, midnightMode: 'jafari' }),
};

export const ORDER = ['imsak', 'fajr', 'sunrise', 'dhuhr', 'asr', 'maghrib', 'isha', 'midnight'] as const;

export const LABELS: Record<Language, Record<string, string>> = {
  [Language.ENGLISH]: { imsak: 'Imsak', fajr: 'Fajr', sunrise: 'Sunrise', dhuhr: 'Dhuhr', asr: 'Asr', maghrib: 'Maghrib', isha: 'Isha', midnight: 'Midnight' },
  [Language.ARABIC]: { imsak: 'الإمساك', fajr: 'الفجر', sunrise: 'الشروق', dhuhr: 'الظهر', asr: 'العصر', maghrib: 'المغرب', isha: 'العشاء', midnight: 'منتصف الليل' },
  [Language.FRENCH]: { imsak: 'Imsak', fajr: 'Fajr (Sobh)', sunrise: 'Chourouk', dhuhr: 'Dohr', asr: 'Asr', maghrib: 'Maghreb', isha: 'Icha', midnight: 'Minuit' },
};

export class PrayerEngine {
  private highLatRule: HighLatRule;
  private elevation: number;
  private asrFactor: number;
  private imsakMinutes: number;

  constructor(
    private params: Parameters = Presets.TUNISIA,
    private lang: Language = Language.ENGLISH,
    options: EngineOptions = {}
  ) {
    this.highLatRule = options.highLatRule ?? HighLatRule.ANGLE_BASED;
    this.elevation = Math.max(0, options.elevation ?? 0);
    this.asrFactor = options.asrFactor ?? params.asrFactor;
    this.imsakMinutes = options.imsakMinutes ?? 10;
  }

  private rad(deg: number): number { return (deg * Math.PI) / 180.0; }
  private deg(rad: number): number { return (rad * 180.0) / Math.PI; }

  /**
   * Extrait l'année, le mois et le jour voulus, sans dépendre du fuseau de la machine.
   * - chaîne 'AAAA-MM-JJ' : lue telle quelle (recommandé) ;
   * - Date à minuit UTC pile (ex. new Date('2026-12-05')) : composantes UTC ;
   * - toute autre Date : composantes locales (ex. new Date(2026, 11, 5)).
   */
  private static dateParts(d: Date | string): [number, number, number] {
    if (typeof d === 'string') {
      const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(d);
      if (!m) throw new Error(`Date invalide : ${d} (format attendu AAAA-MM-JJ)`);
      return [Number(m[1]), Number(m[2]), Number(m[3])];
    }
    const utcMidnight = d.getUTCHours() === 0 && d.getUTCMinutes() === 0 && d.getUTCSeconds() === 0 && d.getUTCMilliseconds() === 0;
    return utcMidnight
      ? [d.getUTCFullYear(), d.getUTCMonth() + 1, d.getUTCDate()]
      : [d.getFullYear(), d.getMonth() + 1, d.getDate()];
  }

  private julianDate(year: number, month: number, day: number): number {
    if (month <= 2) { year -= 1; month += 12; }
    const a = Math.floor(year / 100);
    const b = 2 - a + Math.floor(a / 4);
    return Math.floor(365.25 * (year + 4716)) + Math.floor(30.6001 * (month + 1)) + day + b - 1524.5;
  }

  /**
   * Décalage UTC en heures. tz : nombre (ex. 1) ou fuseau IANA (ex. 'Africa/Tunis').
   * Pour un fuseau nommé, l'heure d'été est prise en compte (décalage à midi local).
   */
  static utcOffset(tz: number | string, year: number, month: number, day: number): number {
    if (typeof tz === 'number') return tz;
    const utcNoon = Date.UTC(year, month - 1, day, 12);
    const fmt = new Intl.DateTimeFormat('en-US', {
      timeZone: tz, hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit',
    });
    const offsetAt = (ms: number): number => {
      const parts: Record<string, number> = {};
      for (const p of fmt.formatToParts(new Date(ms))) if (p.type !== 'literal') parts[p.type] = Number(p.value);
      const asUtc = Date.UTC(parts.year, parts.month - 1, parts.day, parts.hour, parts.minute, parts.second);
      return (asUtc - ms) / 3600000;
    };
    // midi local : on corrige une fois avec le décalage trouvé à midi UTC
    const first = offsetAt(utcNoon);
    return offsetAt(utcNoon - first * 3600000);
  }

  private sunCoords(jd: number): { decl: number; eqt: number } {
    const d = jd - 2451545.0;
    const g = 357.529 + 0.98560028 * d;
    const q = 280.459 + 0.98564736 * d;
    const l = q + 1.915 * Math.sin(this.rad(g)) + 0.020 * Math.sin(this.rad(2 * g));
    const e = 23.439 - 0.00000036 * d;

    const decl = this.deg(Math.asin(Math.sin(this.rad(e)) * Math.sin(this.rad(l))));
    let ra = this.deg(Math.atan2(Math.cos(this.rad(e)) * Math.sin(this.rad(l)), Math.cos(this.rad(l)))) / 15.0;
    ra = (ra % 24 + 24) % 24;
    // Équation du temps en minutes, ramenée dans [-12 h, +12 h]
    let eqtH = ((q / 15.0 - ra) % 24 + 24) % 24;
    if (eqtH > 12) eqtH -= 24;
    return { decl, eqt: eqtH * 60.0 };
  }

  private hourAngle(lat: number, decl: number, altitude: number): number | null {
    const phi = this.rad(lat);
    const delta = this.rad(decl);
    const a = this.rad(altitude);
    const cosH = (Math.sin(a) - Math.sin(phi) * Math.sin(delta)) / (Math.cos(phi) * Math.cos(delta));
    if (cosH > 1.0 || cosH < -1.0) return null;
    return this.deg(Math.acos(cosH));
  }

  private roundMode(key: string): 'nearest' | 'up' | 'down' {
    const r = this.params.rounding ?? 'nearest';
    if (r === 'safe') return (key === 'imsak' || key === 'sunrise') ? 'down' : 'up';
    return r;
  }

  private formatTime(hours: number | null, mode: 'nearest' | 'up' | 'down'): string | null {
    if (hours === null) return null;
    const minutes = ((hours % 24 + 24) % 24) * 60.0;
    const eps = 1e-9;
    let m = mode === 'up' ? Math.ceil(minutes - eps) : mode === 'down' ? Math.floor(minutes + eps) : Math.floor(minutes + 0.5);
    m = ((m % 1440) + 1440) % 1440;
    return `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;
  }

  /**
   * Horaires au format HH:MM, dans l'ordre Imsak -> Minuit.
   * tz : décalage en heures (1) ou fuseau IANA ('Africa/Tunis', heure d'été comprise).
   * Une heure qui n'existe pas ce jour-là (régions polaires) vaut null.
   */
  public calculate(lat: number, lng: number, tz: number | string, targetDate: Date | string = new Date()): Record<string, string | null> {
    const [y, mo, da] = PrayerEngine.dateParts(targetDate);
    const tzh = PrayerEngine.utcOffset(tz, y, mo, da);
    const jd = this.julianDate(y, mo, da); // 0h UT du jour demandé
    const p = this.params;
    const coords = (t: number) => this.sunCoords(jd + (t - tzh) / 24.0);
    const noonAt = (t: number) => 12.0 + tzh - (lng / 15.0) - (coords(t).eqt / 60.0);

    // Heure où le soleil atteint la hauteur donnée (direction -1 : matin, +1 : soir).
    // Deux itérations : la position du soleil est recalculée à l'heure de l'évènement.
    const event = (alt: number, direction: number, guess: number): number | null => {
      let t = guess;
      for (let i = 0; i < 2; i++) {
        const { decl, eqt } = coords(t);
        const h = this.hourAngle(lat, decl, alt);
        if (h === null) return null;
        t = 12.0 + tzh - (lng / 15.0) - (eqt / 60.0) + direction * h / 15.0;
      }
      return t;
    };

    const noon = noonAt(noonAt(12.0));

    // Lever et coucher : -0,833° (réfraction + demi-diamètre), abaissé avec l'altitude
    // dip : abaissement de l'horizon dû à l'altitude, au-delà de l'altitude de référence
    const dip = 0.0347 * Math.max(0, Math.sqrt(this.elevation) - Math.sqrt(Math.max(0, p.elevationRef ?? 0)));
    const tw = p.twilightDip ? dip : 0;
    const horizon = -0.833 - dip;
    let sunrise = event(horizon, -1, noon - 6.0);
    let sunset = event(horizon, +1, noon + 6.0);
    if (sunrise === null || sunset === null) { sunrise = null; sunset = null; }
    const night = (sunrise !== null && sunset !== null) ? 24.0 - (sunset - sunrise) : null;

    // Asr : ombre = facteur x objet + ombre de midi. Comme pour les autres heures, la
    // déclinaison est recalculée à l'heure de l'Asr (deux itérations).
    let asr: number | null = noon + 3.0;
    for (let i = 0; i < 2 && asr !== null; i++) {
      const { decl, eqt } = coords(asr);
      const deltaPhi = Math.abs(lat - decl);
      if (deltaPhi >= 90.0) { asr = null; break; } // nuit polaire
      const h = this.hourAngle(lat, decl, this.deg(Math.atan(1.0 / (this.asrFactor + Math.tan(this.rad(deltaPhi))))));
      asr = h === null ? null : 12.0 + tzh - (lng / 15.0) - (eqt / 60.0) + h / 15.0;
    }

    const portion = (angle: number): number | null => {
      if (night === null || this.highLatRule === HighLatRule.NONE) return null;
      const k = this.highLatRule === HighLatRule.ANGLE_BASED ? angle / 60.0
        : this.highLatRule === HighLatRule.ONE_SEVENTH ? 1.0 / 7.0 : 0.5;
      return k * night;
    };

    // Fajr
    let fajr = event(-(p.fajrAngle + tw), -1, noon - 7.0);
    let port = portion(p.fajrAngle + tw);
    if (port !== null && sunrise !== null && (fajr === null || sunrise - fajr > port)) fajr = sunrise - port;

    // Maghreb (au coucher, ou par angle pour les méthodes chiites)
    let maghrib: number | null = sunset;
    if (p.maghribAngle != null) {
      maghrib = event(-(p.maghribAngle + tw), +1, noon + 6.5);
      port = portion(p.maghribAngle + tw);
      if (port !== null && sunset !== null && (maghrib === null || maghrib - sunset > port)) maghrib = sunset + port;
    }

    // Icha
    let isha: number | null = null;
    if (p.ishaInterval !== null) {
      if (maghrib !== null) isha = maghrib + ((p.maghribBuffer ?? 0) + p.ishaInterval) / 60.0;
    } else {
      const ishaAngle = (p.ishaAngle ?? 18.0) + tw;
      isha = event(-ishaAngle, +1, noon + 7.0);
      port = portion(ishaAngle);
      if (port !== null && sunset !== null && (isha === null || isha - sunset > port)) isha = sunset + port;
    }

    // Minuit : milieu coucher -> lever (standard) ou coucher -> Fajr (jafari)
    let midnight: number | null = null;
    if (sunset !== null && night !== null) {
      if (p.midnightMode === 'jafari') {
        if (fajr !== null) midnight = sunset + (fajr + 24.0 - sunset) / 2.0;
      } else {
        midnight = sunset + night / 2.0;
      }
    }

    const add = (t: number | null, minutes: number | undefined) => (t === null ? null : t + (minutes ?? 0) / 60.0);
    const values: Record<string, number | null> = {
      fajr: add(fajr, p.fajrBuffer),
      sunrise: add(sunrise, p.sunriseBuffer),
      dhuhr: add(noon, p.dhuhrBuffer),
      asr: add(asr, p.asrBuffer),
      maghrib: add(maghrib, p.maghribBuffer),
      isha: add(isha, p.ishaBuffer),
      midnight,
    };
    values.imsak = add(values.fajr, -this.imsakMinutes);

    const dict = LABELS[this.lang] || LABELS[Language.ENGLISH];
    const out: Record<string, string | null> = {};
    for (const k of ORDER) out[dict[k]] = this.formatTime(values[k], this.roundMode(k));
    return out;
  }
}
