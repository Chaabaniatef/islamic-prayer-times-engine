// Package prayer calcule les horaires de prière islamiques.
//
// Sources des paramètres :
//   - angles : API AlAdhan, https://api.aladhan.com/v1/methods
//   - marges (décalages) : celles publiées par AlAdhan pour chaque méthode
//     (ex. Maroc Dohr +5 / Maghreb +5 ; Diyanet Chourouk -7, Dohr +5, Asr +4, Maghreb +7)
//   - Tunisie : aligné sur l'INM (meteo.tn)
//   - formules : praytimes.org/calculation (USNO, -0,833°, hautes latitudes, minuit)
package prayer

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type Language string

const (
	LangEnglish Language = "en"
	LangArabic  Language = "ar"
	LangFrench  Language = "fr"
)

// HighLatRule : règles pour les hautes latitudes (praytimes.org).
type HighLatRule string

const (
	HighLatNone          HighLatRule = "none"
	HighLatAngleBased    HighLatRule = "angle_based"
	HighLatOneSeventh    HighLatRule = "one_seventh"
	HighLatMiddleOfNight HighLatRule = "middle_of_night"
)

// Rounding : nearest (minute la plus proche), up, down, ou safe
// (Imsak et Chourouk vers le bas, le reste vers le haut).
type Rounding string

const (
	RoundNearest Rounding = "nearest"
	RoundUp      Rounding = "up"
	RoundDown    Rounding = "down"
	RoundSafe    Rounding = "safe"
)

// Parameters décrit une méthode de calcul. Les marges sont en minutes (fractions autorisées).
type Parameters struct {
	FajrAngle     float64
	IshaAngle     *float64 // nil si l'Icha est donné par IshaInterval
	IshaInterval  *float64 // minutes après le Maghreb
	AsrFactor     int      // 1 : Maliki/Shafi'i/Hanbali, 2 : Hanafi
	DhuhrBuffer   float64
	MaghribBuffer float64
	FajrBuffer    float64
	IshaBuffer    float64
	SunriseBuffer float64
	AsrBuffer     float64
	MaghribAngle  *float64 // méthodes chiites (Tehran 4,5°, Jafari 4°)
	MidnightMode  string   // "standard" (défaut) ou "jafari"
	Rounding      Rounding // "" = nearest
	TwilightDip   bool     // l'altitude abaisse aussi les angles de Fajr/Icha (pratique de l'INM)
	ElevationRef  float64  // altitude (m) déjà prise en compte par les marges du préréglage
}

func ptrFloat(f float64) *float64 { return &f }

// PresetTunisia est aligné sur l'Institut National de la Météorologie (meteo.tn) :
// Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes de
// Fajr (-0,5) et d'Icha (+0,5) reproduisent l'arrondi de l'INM. Marges calées sur Tunis (12 m) ;
// au-dessus, l'INM abaisse l'horizon ET les angles de Fajr/Icha de 0,0347 x (racine(h) - racine(12))
// degrés : renseigner PrayerEngine.Elevation.
var (
	PresetTunisia          = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(18), AsrFactor: 1, DhuhrBuffer: 7, MaghribBuffer: 2.5, FajrBuffer: -0.5, IshaBuffer: 0.5, TwilightDip: true, ElevationRef: 12}
	PresetUmmAlQura        = Parameters{FajrAngle: 18.5, IshaInterval: ptrFloat(90), AsrFactor: 1}
	PresetUmmAlQuraRamadan = Parameters{FajrAngle: 18.5, IshaInterval: ptrFloat(120), AsrFactor: 1}
	PresetEgypt            = Parameters{FajrAngle: 19.5, IshaAngle: ptrFloat(17.5), AsrFactor: 1}
	PresetMorocco          = Parameters{FajrAngle: 19, IshaAngle: ptrFloat(17), AsrFactor: 1, DhuhrBuffer: 5, MaghribBuffer: 5}
	PresetAlgeria          = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(17), AsrFactor: 1}
	PresetKarachi          = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(18), AsrFactor: 1}
	PresetHanafi           = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(18), AsrFactor: 2} // Karachi + Asr hanafite
	PresetMWL              = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(17), AsrFactor: 1}
	PresetISNA             = Parameters{FajrAngle: 15, IshaAngle: ptrFloat(15), AsrFactor: 1}
	PresetDiyanet          = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(17), AsrFactor: 1, DhuhrBuffer: 5, MaghribBuffer: 7, SunriseBuffer: -7, AsrBuffer: 4}
	PresetUOIF             = Parameters{FajrAngle: 12, IshaAngle: ptrFloat(12), AsrFactor: 1}
	PresetDubai            = Parameters{FajrAngle: 18.2, IshaAngle: ptrFloat(18.2), AsrFactor: 1, DhuhrBuffer: 3, MaghribBuffer: 3}
	PresetGulf             = Parameters{FajrAngle: 19.5, IshaInterval: ptrFloat(90), AsrFactor: 1}
	PresetKuwait           = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(17.5), AsrFactor: 1}
	PresetQatar            = Parameters{FajrAngle: 18, IshaInterval: ptrFloat(90), AsrFactor: 1}
	PresetSingapore        = Parameters{FajrAngle: 20, IshaAngle: ptrFloat(18), AsrFactor: 1}
	PresetJAKIM            = Parameters{FajrAngle: 20, IshaAngle: ptrFloat(18), AsrFactor: 1}
	PresetKemenag          = Parameters{FajrAngle: 20, IshaAngle: ptrFloat(18), AsrFactor: 1}
	PresetRussia           = Parameters{FajrAngle: 16, IshaAngle: ptrFloat(15), AsrFactor: 1}
	PresetJordan           = Parameters{FajrAngle: 18, IshaAngle: ptrFloat(18), AsrFactor: 1, MaghribBuffer: 5}
	PresetPortugal         = Parameters{FajrAngle: 18, IshaInterval: ptrFloat(77), AsrFactor: 1, MaghribBuffer: 3}
	PresetTehran           = Parameters{FajrAngle: 17.7, IshaAngle: ptrFloat(14), AsrFactor: 1, MaghribAngle: ptrFloat(4.5), MidnightMode: "jafari"}
	PresetJafari           = Parameters{FajrAngle: 16, IshaAngle: ptrFloat(14), AsrFactor: 1, MaghribAngle: ptrFloat(4), MidnightMode: "jafari"}
)

// PrayerEngine : HighLatRule, Elevation (mètres), AsrFactor (0 = celui du préréglage)
// et ImsakMinutes (Imsak = Fajr - ImsakMinutes) peuvent être modifiés après NewPrayerEngine.
type PrayerEngine struct {
	Params       Parameters
	Lang         Language
	HighLatRule  HighLatRule
	Elevation    float64
	AsrFactor    int
	ImsakMinutes float64
}

func NewPrayerEngine(params Parameters, lang Language) *PrayerEngine {
	return &PrayerEngine{Params: params, Lang: lang, HighLatRule: HighLatAngleBased, ImsakMinutes: 10}
}

func rad(deg float64) float64 { return deg * math.Pi / 180.0 }
func deg(rad float64) float64 { return rad * 180.0 / math.Pi }

func julianDate(year, month, day int) float64 {
	if month <= 2 {
		year--
		month += 12
	}
	a := math.Floor(float64(year) / 100.0)
	b := 2.0 - a + math.Floor(a/4.0)
	return math.Floor(365.25*(float64(year)+4716.0)) + math.Floor(30.6001*(float64(month)+1.0)) + float64(day) + b - 1524.5
}

func sunCoords(jd float64) (float64, float64) {
	d := jd - 2451545.0
	g := 357.529 + 0.98560028*d
	q := 280.459 + 0.98564736*d
	l := q + 1.915*math.Sin(rad(g)) + 0.020*math.Sin(rad(2*g))
	e := 23.439 - 0.00000036*d

	decl := deg(math.Asin(math.Sin(rad(e)) * math.Sin(rad(l))))
	ra := deg(math.Atan2(math.Cos(rad(e))*math.Sin(rad(l)), math.Cos(rad(l)))) / 15.0
	ra = math.Mod(math.Mod(ra, 24.0)+24.0, 24.0)
	// Équation du temps en minutes, ramenée dans [-12 h, +12 h]
	eqtH := math.Mod(math.Mod(q/15.0-ra, 24.0)+24.0, 24.0)
	if eqtH > 12 {
		eqtH -= 24
	}
	return decl, eqtH * 60.0
}

func hourAngle(lat, decl, altitude float64) (float64, bool) {
	phi := rad(lat)
	delta := rad(decl)
	a := rad(altitude)
	cosH := (math.Sin(a) - math.Sin(phi)*math.Sin(delta)) / (math.Cos(phi) * math.Cos(delta))
	if cosH > 1.0 || cosH < -1.0 {
		return 0, false
	}
	return deg(math.Acos(cosH)), true
}

func formatTime(hours float64, mode Rounding) string {
	minutes := math.Mod(math.Mod(hours, 24.0)+24.0, 24.0) * 60.0
	const eps = 1e-9
	var m int
	switch mode {
	case RoundUp:
		m = int(math.Ceil(minutes - eps))
	case RoundDown:
		m = int(math.Floor(minutes + eps))
	default:
		m = int(math.Floor(minutes + 0.5))
	}
	m = ((m % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

func (pe *PrayerEngine) roundMode(key string) Rounding {
	switch pe.Params.Rounding {
	case RoundSafe:
		if key == "imsak" || key == "sunrise" {
			return RoundDown
		}
		return RoundUp
	case RoundUp, RoundDown:
		return pe.Params.Rounding
	}
	return RoundNearest
}

var labelsByLang = map[Language]map[string]string{
	LangEnglish: {"imsak": "Imsak", "fajr": "Fajr", "sunrise": "Sunrise", "dhuhr": "Dhuhr", "asr": "Asr", "maghrib": "Maghrib", "isha": "Isha", "midnight": "Midnight"},
	LangArabic:  {"imsak": "الإمساك", "fajr": "الفجر", "sunrise": "الشروق", "dhuhr": "الظهر", "asr": "العصر", "maghrib": "المغرب", "isha": "العشاء", "midnight": "منتصف الليل"},
	LangFrench:  {"imsak": "Imsak", "fajr": "Fajr (Sobh)", "sunrise": "Chourouk", "dhuhr": "Dohr", "asr": "Asr", "maghrib": "Maghreb", "isha": "Icha", "midnight": "Minuit"},
}

var prayerOrder = []string{"imsak", "fajr", "sunrise", "dhuhr", "asr", "maghrib", "isha", "midnight"}

// PrayerTime est un horaire. Valid vaut false (et Time "") quand l'heure
// n'existe pas ce jour-là (régions polaires).
type PrayerTime struct {
	Key   string // imsak, fajr, sunrise, dhuhr, asr, maghrib, isha, midnight
	Name  string // libellé dans la langue choisie
	Time  string // HH:MM
	Valid bool
}

// Times est la liste ordonnée des horaires (Imsak -> Minuit).
type Times []PrayerTime

// Get renvoie l'horaire d'une clé (imsak, fajr, sunrise, dhuhr, asr, maghrib, isha, midnight).
func (t Times) Get(key string) (PrayerTime, bool) {
	for _, p := range t {
		if p.Key == key {
			return p, true
		}
	}
	return PrayerTime{}, false
}

// Map renvoie les horaires sous forme de map libellé -> HH:MM (sans ordre).
func (t Times) Map() map[string]string {
	m := make(map[string]string, len(t))
	for _, p := range t {
		m[p.Name] = p.Time
	}
	return m
}

func (t Times) String() string {
	parts := make([]string, 0, len(t))
	for _, p := range t {
		v := p.Time
		if !p.Valid {
			v = "--:--"
		}
		parts = append(parts, p.Name+": "+v)
	}
	return strings.Join(parts, "\n")
}

// UTCOffset renvoie le décalage UTC (heures) d'un fuseau IANA (ex. "Africa/Tunis")
// à midi local du jour donné : l'heure d'été est prise en compte.
func UTCOffset(zone string, year int, month time.Month, day int) (float64, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return 0, err
	}
	_, off := time.Date(year, month, day, 12, 0, 0, 0, loc).Zone()
	return float64(off) / 3600.0, nil
}

// CalculateInZone calcule avec un fuseau IANA (ex. "Africa/Tunis"), heure d'été comprise.
func (pe *PrayerEngine) CalculateInZone(lat, lng float64, zone string, targetDate time.Time) (Times, error) {
	tz, err := UTCOffset(zone, targetDate.Year(), targetDate.Month(), targetDate.Day())
	if err != nil {
		return nil, err
	}
	return pe.Calculate(lat, lng, tz, targetDate), nil
}

// Calculate renvoie les horaires dans l'ordre (Imsak -> Minuit), tz étant le décalage UTC
// en heures. Une heure qui n'existe pas ce jour-là (régions polaires) a Valid = false.
func (pe *PrayerEngine) Calculate(lat, lng, tz float64, targetDate time.Time) Times {
	jd := julianDate(targetDate.Year(), int(targetDate.Month()), targetDate.Day()) // 0h UT
	p := pe.Params
	coords := func(t float64) (float64, float64) { return sunCoords(jd + (t-tz)/24.0) }
	noonAt := func(t float64) float64 {
		_, eqt := coords(t)
		return 12.0 + tz - (lng / 15.0) - (eqt / 60.0)
	}
	// event renvoie l'heure où le soleil atteint la hauteur alt (direction -1 : matin,
	// +1 : soir). Deux itérations : la position du soleil est recalculée à l'heure de l'évènement.
	event := func(alt, direction, guess float64) (float64, bool) {
		t := guess
		for i := 0; i < 2; i++ {
			decl, eqt := coords(t)
			h, ok := hourAngle(lat, decl, alt)
			if !ok {
				return 0, false
			}
			t = 12.0 + tz - (lng / 15.0) - (eqt / 60.0) + direction*h/15.0
		}
		return t, true
	}

	noon := noonAt(noonAt(12.0))
	values := map[string]float64{"dhuhr": noon + p.DhuhrBuffer/60.0}

	// Lever et coucher : -0,833° (réfraction + demi-diamètre), abaissé avec l'altitude
	// dip : abaissement de l'horizon dû à l'altitude, au-delà de l'altitude de référence
	dip := 0.0347 * math.Max(0, math.Sqrt(math.Max(0, pe.Elevation))-math.Sqrt(math.Max(0, p.ElevationRef)))
	tw := 0.0
	if p.TwilightDip {
		tw = dip
	}
	horizon := -0.833 - dip
	sunrise, okRise := event(horizon, -1, noon-6.0)
	sunset, okSet := event(horizon, +1, noon+6.0)
	okSun := okRise && okSet
	var night float64
	if okSun {
		night = 24.0 - (sunset - sunrise)
		values["sunrise"] = sunrise + p.SunriseBuffer/60.0
	}

	// Asr : ombre = facteur x objet + ombre de midi. Comme pour les autres heures, la
	// déclinaison est recalculée à l'heure de l'Asr (deux itérations).
	asrFactor := pe.AsrFactor
	if asrFactor == 0 {
		asrFactor = p.AsrFactor
	}
	asr, okAsr := noon+3.0, true
	for i := 0; i < 2 && okAsr; i++ {
		decl, eqt := coords(asr)
		deltaPhi := math.Abs(lat - decl)
		if deltaPhi >= 90.0 { // nuit polaire
			okAsr = false
			break
		}
		var h float64
		h, okAsr = hourAngle(lat, decl, deg(math.Atan(1.0/(float64(asrFactor)+math.Tan(rad(deltaPhi))))))
		asr = 12.0 + tz - (lng / 15.0) - (eqt / 60.0) + h/15.0
	}
	if okAsr {
		values["asr"] = asr + p.AsrBuffer/60.0
	}

	portion := func(angle float64) (float64, bool) {
		if !okSun || pe.HighLatRule == HighLatNone || pe.HighLatRule == "" {
			if pe.HighLatRule == "" && okSun {
				return angle / 60.0 * night, true
			}
			return 0, false
		}
		switch pe.HighLatRule {
		case HighLatOneSeventh:
			return night / 7.0, true
		case HighLatMiddleOfNight:
			return night / 2.0, true
		}
		return angle / 60.0 * night, true
	}

	// Fajr
	fajr, okF := event(-(p.FajrAngle + tw), -1, noon-7.0)
	if port, ok := portion(p.FajrAngle + tw); ok && (!okF || sunrise-fajr > port) {
		fajr, okF = sunrise-port, true
	}
	if okF {
		values["fajr"] = fajr + p.FajrBuffer/60.0
		values["imsak"] = values["fajr"] - pe.ImsakMinutes/60.0
	}

	// Maghreb (au coucher, ou par angle pour les méthodes chiites)
	maghrib, okM := sunset, okSun
	if p.MaghribAngle != nil {
		maghrib, okM = event(-(*p.MaghribAngle + tw), +1, noon+6.5)
		if port, ok := portion(*p.MaghribAngle + tw); ok && (!okM || maghrib-sunset > port) {
			maghrib, okM = sunset+port, true
		}
	}
	if okM {
		values["maghrib"] = maghrib + p.MaghribBuffer/60.0
	}

	// Icha
	if p.IshaInterval != nil {
		if okM {
			values["isha"] = maghrib + (p.MaghribBuffer+*p.IshaInterval)/60.0 + p.IshaBuffer/60.0
		}
	} else {
		ishaAngle := 18.0
		if p.IshaAngle != nil {
			ishaAngle = *p.IshaAngle
		}
		ishaAngle += tw
		isha, okI := event(-ishaAngle, +1, noon+7.0)
		if port, ok := portion(ishaAngle); ok && (!okI || isha-sunset > port) {
			isha, okI = sunset+port, true
		}
		if okI {
			values["isha"] = isha + p.IshaBuffer/60.0
		}
	}

	// Minuit : milieu coucher -> lever (standard) ou coucher -> Fajr (jafari)
	if okSun {
		if p.MidnightMode == "jafari" {
			if okF {
				values["midnight"] = sunset + (fajr+24.0-sunset)/2.0
			}
		} else {
			values["midnight"] = sunset + night/2.0
		}
	}

	labels, ok := labelsByLang[pe.Lang]
	if !ok {
		labels = labelsByLang[LangEnglish]
	}
	out := make(Times, 0, len(prayerOrder))
	for _, k := range prayerOrder {
		pt := PrayerTime{Key: k, Name: labels[k]}
		if v, ok := values[k]; ok {
			pt.Time = formatTime(v, pe.roundMode(k))
			pt.Valid = true
		}
		out = append(out, pt)
	}
	return out
}
