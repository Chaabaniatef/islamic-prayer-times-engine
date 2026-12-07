import { PrayerEngine, Presets, Language } from './prayerEngine';

const engine = new PrayerEngine(Presets.TUNISIA, Language.FRENCH);
console.log('--- Tunis, 2026-12-07 ---');
console.log(engine.calculate(36.8065, 10.1815, 'Africa/Tunis', '2026-12-07'));
