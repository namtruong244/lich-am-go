package main

import "math"

// LunarDate is a date in the Vietnamese lunar calendar (UTC+7).
type LunarDate struct {
	Day, Month, Year int
	Leap             bool
}

const vietnamTimezone = 7.0

func julianDay(day, month, year int) int {
	a := (14 - month) / 12
	y := year + 4800 - a
	m := month + 12*a - 3
	jd := day + (153*m+2)/5 + 365*y + y/4 - y/100 + y/400 - 32045
	if jd < 2299161 {
		jd = day + (153*m+2)/5 + 365*y + y/4 - 32083
	}
	return jd
}

func newMoon(k int) float64 {
	t := float64(k) / 1236.85
	t2, t3 := t*t, t*t*t
	jd := 2415020.75933 + 29.53058868*float64(k) + 0.0001178*t2 - 0.000000155*t3
	jd += 0.00033 * math.Sin((166.56+132.87*t-0.009173*t2)*math.Pi/180)
	m := (359.2242 + 29.10535608*float64(k) - 0.0000333*t2 - 0.00000347*t3) * math.Pi / 180
	mp := (306.0253 + 385.81691806*float64(k) + 0.0107306*t2 + 0.00001236*t3) * math.Pi / 180
	f := (21.2964 + 390.67050646*float64(k) - 0.0016528*t2 - 0.00000239*t3) * math.Pi / 180
	correction := (0.1734-0.000393*t)*math.Sin(m) - 0.4068*math.Sin(mp) + 0.0161*math.Sin(2*mp) - 0.0004*math.Sin(3*mp)
	correction += 0.0104*math.Sin(2*f) - 0.0051*math.Sin(m+mp) - 0.0074*math.Sin(m-mp)
	correction += 0.0004*math.Sin(2*f+m) - 0.0004*math.Sin(2*f-m) - 0.0006*math.Sin(2*f+mp)
	correction += 0.0010*math.Sin(2*f-mp) + 0.0005*math.Sin(2*mp+m)
	var deltaT float64
	if t < -11 {
		deltaT = 0.001 + 0.000839*t + 0.0002261*t2 - 0.00000845*t3 - 0.000000081*t*t3
	} else {
		deltaT = -0.000278 + 0.000265*t + 0.000262*t2
	}
	return jd + correction - deltaT
}

func newMoonDay(k int) int {
	return int(math.Floor(newMoon(k) + 0.5 + vietnamTimezone/24))
}

func sunLongitude(day int) int {
	t := (float64(day) - 2451545.5 - vietnamTimezone/24) / 36525
	m := (357.52910 + 35999.05030*t - 0.0001559*t*t - 0.00000048*t*t*t) * math.Pi / 180
	l := 280.46645 + 36000.76983*t + 0.0003032*t*t
	l += (1.914600-0.004817*t-0.000014*t*t)*math.Sin(m) + (0.019993-0.000101*t)*math.Sin(2*m) + 0.000290*math.Sin(3*m)
	return int(math.Floor(math.Mod(math.Mod(l, 360)+360, 360) / 30))
}

func lunarMonth11(year int) int {
	k := int(math.Floor(float64(julianDay(31, 12, year)-2415021) / 29.530588853))
	start := newMoonDay(k)
	if sunLongitude(start) >= 9 {
		start = newMoonDay(k - 1)
	}
	return start
}

func leapMonthOffset(month11 int) int {
	k := int(math.Floor(0.5 + (float64(month11)-2415021.076998695)/29.530588853))
	previous := -1
	for i := 1; i < 15; i++ {
		current := sunLongitude(newMoonDay(k + i))
		if current == previous {
			return i - 1
		}
		previous = current
	}
	return 0
}

func solarToLunar(day, month, year int) LunarDate {
	jd := julianDay(day, month, year)
	k := int(math.Floor((float64(jd) - 2415021.076998695) / 29.530588853))
	start := newMoonDay(k)
	for start > jd {
		k--
		start = newMoonDay(k)
	}
	for newMoonDay(k+1) <= jd {
		k++
		start = newMoonDay(k)
	}
	month11 := lunarMonth11(year)
	nextMonth11 := month11
	lunarYear := year
	if month11 >= start {
		lunarYear = year
		month11 = lunarMonth11(year - 1)
	} else {
		lunarYear = year + 1
		nextMonth11 = lunarMonth11(year + 1)
	}
	diff := (start - month11) / 29
	lunarMonth := diff + 11
	leap := false
	if nextMonth11-month11 > 365 {
		offset := leapMonthOffset(month11)
		if diff >= offset {
			lunarMonth = diff + 10
			leap = diff == offset
		}
	}
	if lunarMonth > 12 {
		lunarMonth -= 12
	}
	if lunarMonth >= 11 && diff < 4 {
		lunarYear--
	}
	return LunarDate{jd - start + 1, lunarMonth, lunarYear, leap}
}
