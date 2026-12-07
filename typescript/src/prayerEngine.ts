export enum Language {
  ENGLISH = 'en',
  ARABIC = 'ar',
  FRENCH = 'fr',
}

export interface Parameters {
  fajrAngle: number;
  ishaAngle: number | null;
  ishaInterval: number | null;
  asrFactor: number; // 1: standard/Maliki, 2: Hanafi
  dhuhrBuffer: number; // minutes (fractions allowed)
  maghribBuffer: number;
  fajrBuffer?: number;
  ishaBuffer?: number;
}

export const Presets: Record<string, Parameters> = {
  // Tunisie : aligné sur l'Institut National de la Météorologie (meteo.tn).
  // Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes de Fajr (-0,5)
  // et d'Icha (+0,5) reproduisent l'arrondi de l'INM.
  TUNISIA: { fajrAngle: 18.0, ishaAngle: 18.0, ishaInterval: null, asrFactor: 1, dhuhrBuffer: 7, maghribBuffer: 2.5, fajrBuffer: -0.5, ishaBuffer: 0.5 },
  UMM_AL_QURA: { fajrAngle: 18.5, ishaAngle: null, ishaInterval: 90, asrFactor: 1, dhuhrBuffer: 2, maghribBuffer: 1 },
  UMM_AL_QURA_RAMADAN: { fajrAngle: 18.5, ishaAngle: null, ishaInterval: 120, asrFactor: 1, dhuhrBuffer: 2, maghribBuffer: 1 },
  EGYPT: { fajrAngle: 19.5, ishaAngle: 17.5, ishaInterval: null, asrFactor: 1, dhuhrBuffer: 3, maghribBuffer: 2 },
  MOROCCO: { fajrAngle: 19.0, ishaAngle: 17.0, ishaInterval: null, asrFactor: 1, dhuhrBuffer: 5, maghribBuffer: 3 },
  ALGERIA: { fajrAngle: 18.0, ishaAngle: 17.0, ishaInterval: null, asrFactor: 1, dhuhrBuffer: 3, maghribBuffer: 2 },
  HANAFI: { fajrAngle: 18.0, ishaAngle: 18.0, ishaInterval: null, asrFactor: 2, dhuhrBuffer: 3, maghribBuffer: 2 },
  MWL: { fajrAngle: 18.0, ishaAngle: 17.0, ishaInterval: null, asrFactor: 1, dhuhrBuffer: 1, maghribBuffer: 1 },
};

export const LABELS: Record<Language, Record<string, string>> = {
  [Language.ENGLISH]: { fajr: 'Fajr', sunrise: 'Sunrise', dhuhr: 'Dhuhr', asr: 'Asr', maghrib: 'Maghrib', isha: 'Isha' },
  [Language.ARABIC]: { fajr: 'الفجر', sunrise: 'الشروق', dhuhr: 'الظهر', asr: 'العصر', maghrib: 'المغرب', isha: 'العشاء' },
  [Language.FRENCH]: { fajr: 'Fajr (Sobh)', sunrise: 'Chourouk', dhuhr: 'Dohr', asr: 'Asr', maghrib: 'Maghreb', isha: 'Icha' },
};

export class PrayerEngine {
  constructor(
    private params: Parameters = Presets.TUNISIA,
    private lang: Language = Language.ENGLISH
  ) {}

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

  private julianDate(d: Date | string): number {
    let [year, month, day] = PrayerEngine.dateParts(d);
    if (month <= 2) { year -= 1; month += 12; }
    const a = Math.floor(year / 100);
    const b = 2 - a + Math.floor(a / 4);
    return Math.floor(365.25 * (year + 4716)) + Math.floor(30.6001 * (month + 1)) + day + b - 1524.5;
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
    const eqt = eqtH * 60.0;
    return { decl, eqt };
  }

  private hourAngle(lat: number, decl: number, altitude: number): number | null {
    const phi = this.rad(lat);
    const delta = this.rad(decl);
    const a = this.rad(altitude);
    const cosH = (Math.sin(a) - Math.sin(phi) * Math.sin(delta)) / (Math.cos(phi) * Math.cos(delta));
    if (cosH > 1.0 || cosH < -1.0) return null;
    return this.deg(Math.acos(cosH));
  }

  private formatTime(hours: number | null): string | null {
    if (hours === null) return null;
    const norm = (hours % 24 + 24) % 24;
    let h = Math.floor(norm);
    let m = Math.round((norm - h) * 60);
    if (m === 60) { h = (h + 1) % 24; m = 0; }
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`;
  }

  /**
   * Horaires au format HH:MM. Une heure qui n'existe pas ce jour-là (régions polaires) vaut null.
   * Si l'angle de Fajr/Icha n'est jamais atteint (été en haute latitude), règle « angle-based » :
   * fraction angle/60 de la nuit avant le lever / après le coucher.
   */
  public calculate(lat: number, lng: number, tz: number, targetDate: Date | string = new Date()): Record<string, string | null> {
    const jd = this.julianDate(targetDate); // 0h UT du jour demandé
    const p = this.params;
    const coords = (localHours: number) => this.sunCoords(jd + (localHours - tz) / 24.0);
    const noonAt = (localHours: number) => 12.0 + tz - (lng / 15.0) - (coords(localHours).eqt / 60.0);

    // Heure où le soleil atteint une hauteur donnée (direction -1 : matin, +1 : soir).
    // Deux itérations : la position du soleil est recalculée à l'heure de l'évènement.
    const event = (altitude: number | ((decl: number) => number | null), direction: number, guess: number): number | null => {
      let t = guess;
      for (let i = 0; i < 2; i++) {
        const { decl, eqt } = coords(t);
        const alt = typeof altitude === 'function' ? altitude(decl) : altitude;
        if (alt === null) return null;
        const h = this.hourAngle(lat, decl, alt);
        if (h === null) return null;
        t = 12.0 + tz - (lng / 15.0) - (eqt / 60.0) + direction * h / 15.0;
      }
      return t;
    };

    const noon = noonAt(noonAt(12.0));
    const dhuhr = noon + (p.dhuhrBuffer / 60.0);

    let sunrise = event(-0.833, -1, noon - 6.0);
    let sunset = event(-0.833, +1, noon + 6.0);
    if (sunrise === null || sunset === null) { sunrise = null; sunset = null; }
    const maghrib = sunset !== null ? sunset + (p.maghribBuffer / 60.0) : null;
    const night = (sunrise !== null && sunset !== null) ? 24.0 - (sunset - sunrise) : null;

    // Asr ; deltaPhi >= 90 : le soleil ne se lève pas (nuit polaire), pas d'Asr
    const asr = event((decl: number) => {
      const deltaPhi = Math.abs(lat - decl);
      if (deltaPhi >= 90.0) return null;
      return this.deg(Math.atan(1.0 / (p.asrFactor + Math.tan(this.rad(deltaPhi)))));
    }, +1, noon + 3.0);

    let fajr = event(-p.fajrAngle, -1, noon - 7.0);
    if (fajr === null && night !== null && sunrise !== null) fajr = sunrise - (p.fajrAngle / 60.0) * night;
    if (fajr !== null) fajr += (p.fajrBuffer ?? 0) / 60.0;

    let isha: number | null = null;
    if (p.ishaInterval !== null) {
      isha = maghrib !== null ? maghrib + (p.ishaInterval / 60.0) : null;
    } else {
      const ishaAngle = p.ishaAngle ?? 18.0;
      isha = event(-ishaAngle, +1, noon + 7.0);
      if (isha === null && night !== null && sunset !== null) isha = sunset + (ishaAngle / 60.0) * night;
      if (isha !== null) isha += (p.ishaBuffer ?? 0) / 60.0;
    }

    const dict = LABELS[this.lang] || LABELS[Language.ENGLISH];
    return {
      [dict.fajr]: this.formatTime(fajr),
      [dict.sunrise]: this.formatTime(sunrise),
      [dict.dhuhr]: this.formatTime(dhuhr),
      [dict.asr]: this.formatTime(asr),
      [dict.maghrib]: this.formatTime(maghrib),
      [dict.isha]: this.formatTime(isha),
    };
  }
}
