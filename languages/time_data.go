package languages

import "github.com/uzinfocom-org/humanize-go/utilities"

var engTimeLabels = utilities.TimeLabels{
	Now:     "now",
	Second:  "second", Seconds: "seconds",
	Minute:  "minute", Minutes: "minutes", 
	Hour:    "hour", Hours: "hours",
	Day:     "day", Days: "days",
	Month:   "month", Months: "months",
	Year:    "year", Years: "years",
	Ago:     "ago", FromNow: "from now",
	AMinute: "a minute", AnHour: "an hour", ADay: "a day",
	AMonth:  "a month", AYear: "a year",
}

var rusTimeLabels = utilities.TimeLabels{
	Now:     "сейчас",
	Second:  "секунда", Seconds: "секунд",
	Minute:  "минута", Minutes: "минут",
	Hour:    "час", Hours: "часов", 
	Day:     "день", Days: "дней",
	Month:   "месяц", Months: "месяцев",
	Year:    "год", Years: "лет",
	Ago:     "назад", FromNow: "через",
	AMinute: "минуту", AnHour: "час", ADay: "день",
	AMonth:  "месяц", AYear: "год",
}

var uzTimeLabels = utilities.TimeLabels{
	Now:     "hozir",
	Second:  "soniya", Seconds: "soniya",
	Minute:  "minut", Minutes: "minut",
	Hour:    "soat", Hours: "soat",
	Day:     "kun", Days: "kun", 
	Month:   "oy", Months: "oy",
	Year:    "yil", Years: "yil",
	Ago:     "oldin", FromNow: "keyin",
	AMinute: "bir minut", AnHour: "bir soat", ADay: "bir kun",
	AMonth:  "bir oy", AYear: "bir yil",
}

var uzCyrlTimeLabels = utilities.TimeLabels{
	Now:     "ҳозир",
	Second:  "сония", Seconds: "сония",
	Minute:  "минут", Minutes: "минут",
	Hour:    "соат", Hours: "соат",
	Day:     "кун", Days: "кун",
	Month:   "ой", Months: "ой", 
	Year:    "йил", Years: "йил",
	Ago:     "олдин", FromNow: "кейин",
	AMinute: "бир минут", AnHour: "бир соат", ADay: "бир кун",
	AMonth:  "бир ой", AYear: "бир йил",
}

var qazaqTimeLabels = utilities.TimeLabels{
	Now:     "qazír",
	Second:  "sekúnt", Seconds: "sekúnt",
	Minute:  "mínút", Minutes: "mínút",
	Hour:    "saǵat", Hours: "saǵat",
	Day:     "kún", Days: "kún",
	Month:   "ay", Months: "ay",
	Year:    "jıl", Years: "jıl",
	Ago:     "burın", FromNow: "keıín",
	AMinute: "bir mínút", AnHour: "bir saǵat", ADay: "bir kún",
	AMonth:  "bir ay", AYear: "bir jıl",
}

var qaraqalpaqTimeLabels = utilities.TimeLabels{
	Now:     "házir", 
	Second:  "sekunt", Seconds: "sekunt",
	Minute:  "minut", Minutes: "minut",
	Hour:    "saǵat", Hours: "saǵat",
	Day:     "kún", Days: "kún",
	Month:   "ay", Months: "ay",
	Year:    "jıl", Years: "jıl", 
	Ago:     "aldında", FromNow: "keıín",
	AMinute: "bir minut", AnHour: "bir saǵat", ADay: "bir kún",
	AMonth:  "bir ay", AYear: "bir jıl",
}