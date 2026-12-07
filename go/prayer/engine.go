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

type Parameters struct {
	FajrAngle     float64
	IshaAngle     *float64
	IshaInterval  *int
	AsrFactor     int
	DhuhrBuffer   float64 // minutes (fractions autorisées)
	MaghribBuffer float64
	FajrBuffer    float64
	IshaBuffer    float64
}

func ptrFloat(f float64) *float64 { return &f }
func ptrInt(i int) *int           { return &i }

var (
	// PresetTunisia est aligné sur l'Institut National de la Météorologie (meteo.tn) :
	// Dohr = midi solaire + 7 min ; Maghreb = coucher + 2,5 min ; les demi-minutes de
	// Fajr (-0,5) et d'Icha (+0,5) reproduisent l'arrondi de l'INM.
	PresetTunisia          = Parameters{18.0, ptrFloat(18.0), nil, 1, 7, 2.5, -0.5, 0.5}
	PresetUmmAlQura        = Parameters{18.5, nil, ptrInt(90), 1, 2, 1, 0, 0}
	PresetUmmAlQuraRamadan = Parameters{18.5, nil, ptrInt(120), 1, 2, 1, 0, 0}
	PresetEgypt            = Parameters{19.5, ptrFloat(17.5), nil, 1, 3, 2, 0, 0}
	PresetMorocco          = Parameters{19.0, ptrFloat(17.0), nil, 1, 5, 3, 0, 0}
	PresetAlgeria          = Parameters{18.0, ptrFloat(17.0), nil, 1, 3, 2, 0, 0}
	PresetHanafi           = Parameters{18.0, ptrFloat(18.0), nil, 2, 3, 2, 0, 0}
	PresetMWL              = Parameters{18.0, ptrFloat(17.0), nil, 1, 1, 1, 0, 0}
)

type PrayerEngine struct {
	Params Parameters
	Lang   Language
}

func NewPrayerEngine(params Parameters, lang Language) *PrayerEngine {
	return &PrayerEngine{Params: params, Lang: lang}
}

func rad(deg float64) float64 { return deg * math.Pi / 180.0 }
func deg(rad float64) float64 { return rad * 180.0 / math.Pi }

func julianDate(t time.Time) float64 {
	year := t.Year()
	month := int(t.Month())
	day := t.Day()
	if month <= 2 {
		year -= 1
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

func formatTime(hours float64) string {
	hNorm := math.Mod(math.Mod(hours, 24.0)+24.0, 24.0)
	h := int(math.Floor(hNorm))
	m := int(math.Round((hNorm - float64(h)) * 60.0))
	if m == 60 {
		h = (h + 1) % 24
		m = 0
	}
	return fmt.Sprintf("%02d:%02d", h, m)
}

var labelsByLang = map[Language]map[string]string{
	LangEnglish: {"fajr": "Fajr", "sunrise": "Sunrise", "dhuhr": "Dhuhr", "asr": "Asr", "maghrib": "Maghrib", "isha": "Isha"},
	LangArabic:  {"fajr": "الفجر", "sunrise": "الشروق", "dhuhr": "الظهر", "asr": "العصر", "maghrib": "المغرب", "isha": "العشاء"},
	LangFrench:  {"fajr": "Fajr (Sobh)", "sunrise": "Chourouk", "dhuhr": "Dohr", "asr": "Asr", "maghrib": "Maghreb", "isha": "Icha"},
}

var prayerOrder = []string{"fajr", "sunrise", "dhuhr", "asr", "maghrib", "isha"}

// PrayerTime est un horaire. Valid vaut false (et Time "") quand l'heure
// n'existe pas ce jour-là (régions polaires).
type PrayerTime struct {
	Key   string // fajr, sunrise, dhuhr, asr, maghrib, isha
	Name  string // libellé dans la langue choisie
	Time  string // HH:MM
	Valid bool
}

// Times est la liste ordonnée des horaires (Fajr -> Icha).
type Times []PrayerTime

// Get renvoie l'horaire d'une clé (fajr, sunrise, dhuhr, asr, maghrib, isha).
func (t Times) Get(key string) (PrayerTime, bool) {
	for _, p := range t {
		if p.Key == key {
			return p, true
		}
	}
	return PrayerTime{}, false
}

// Map renvoie les horaires sous forme de map libellé -> HH:MM (ancien format, sans ordre).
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

// Calculate renvoie les horaires dans l'ordre. Une heure qui n'existe pas ce jour-là
// (régions polaires) a Valid = false. Si l'angle de Fajr/Icha n'est jamais atteint
// (été en haute latitude), règle « angle-based » : fraction angle/60 de la nuit
// avant le lever / après le coucher.
func (pe *PrayerEngine) Calculate(lat, lng, tz float64, targetDate time.Time) Times {
	jd := julianDate(targetDate) // 0h UT du jour demandé
	p := pe.Params
	coords := func(t float64) (float64, float64) { return sunCoords(jd + (t-tz)/24.0) }
	noonAt := func(t float64) float64 {
		_, eqt := coords(t)
		return 12.0 + tz - (lng / 15.0) - (eqt / 60.0)
	}
	// event renvoie l'heure où le soleil atteint la hauteur donnée par altitude(decl)
	// (direction -1 : matin, +1 : soir). Deux itérations : la position du soleil est
	// recalculée à l'heure de l'évènement.
	event := func(altitude func(decl float64) (float64, bool), direction, guess float64) (float64, bool) {
		t := guess
		for i := 0; i < 2; i++ {
			decl, eqt := coords(t)
			alt, ok := altitude(decl)
			if !ok {
				return 0, false
			}
			h, ok := hourAngle(lat, decl, alt)
			if !ok {
				return 0, false
			}
			t = 12.0 + tz - (lng / 15.0) - (eqt / 60.0) + direction*h/15.0
		}
		return t, true
	}
	fixed := func(a float64) func(float64) (float64, bool) {
		return func(float64) (float64, bool) { return a, true }
	}

	noon := noonAt(noonAt(12.0))
	values := map[string]float64{"dhuhr": noon + p.DhuhrBuffer/60.0}

	sunrise, okRise := event(fixed(-0.833), -1, noon-6.0)
	sunset, okSet := event(fixed(-0.833), +1, noon+6.0)
	okSun := okRise && okSet
	var night float64
	if okSun {
		night = 24.0 - (sunset - sunrise)
		values["sunrise"] = sunrise
		values["maghrib"] = sunset + p.MaghribBuffer/60.0
	}

	// Asr ; deltaPhi >= 90 : le soleil ne se lève pas (nuit polaire), pas d'Asr
	asrAlt := func(decl float64) (float64, bool) {
		deltaPhi := math.Abs(lat - decl)
		if deltaPhi >= 90.0 {
			return 0, false
		}
		return deg(math.Atan(1.0 / (float64(p.AsrFactor) + math.Tan(rad(deltaPhi))))), true
	}
	if asr, ok := event(asrAlt, +1, noon+3.0); ok {
		values["asr"] = asr
	}

	if fajr, ok := event(fixed(-p.FajrAngle), -1, noon-7.0); ok {
		values["fajr"] = fajr + p.FajrBuffer/60.0
	} else if okSun {
		values["fajr"] = sunrise - (p.FajrAngle/60.0)*night + p.FajrBuffer/60.0
	}

	if p.IshaInterval != nil {
		if mg, ok := values["maghrib"]; ok {
			values["isha"] = mg + float64(*p.IshaInterval)/60.0
		}
	} else {
		ishaAngle := 18.0
		if p.IshaAngle != nil {
			ishaAngle = *p.IshaAngle
		}
		if isha, ok := event(fixed(-ishaAngle), +1, noon+7.0); ok {
			values["isha"] = isha + p.IshaBuffer/60.0
		} else if okSun {
			values["isha"] = sunset + (ishaAngle/60.0)*night + p.IshaBuffer/60.0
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
			pt.Time = formatTime(v)
			pt.Valid = true
		}
		out = append(out, pt)
	}
	return out
}
