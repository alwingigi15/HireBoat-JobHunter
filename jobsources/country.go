package jobsources

import (
	"regexp"
	"strings"
)

// Indian cities, states and regions used to recognise jobs located in India.
var indiaPlaces = []string{
	"india", "bharat",
	"bangalore", "bengaluru", "chennai", "madras", "hyderabad", "secunderabad", "mumbai", "bombay", "navi mumbai", "thane",
	"pune", "delhi", "new delhi", "ncr", "noida", "greater noida", "gurgaon", "gurugram", "faridabad", "ghaziabad",
	"kolkata", "calcutta", "ahmedabad", "gandhinagar", "kochi", "cochin", "ernakulam", "trivandrum", "thiruvananthapuram",
	"kozhikode", "calicut", "thrissur", "coimbatore", "madurai", "trichy", "tiruchirappalli", "salem", "tirunelveli", "vellore",
	"hosur", "pondicherry", "puducherry", "jaipur", "chandigarh", "mohali", "indore", "bhopal", "bhubaneswar", "nagpur",
	"mysore", "mysuru", "mangalore", "mangaluru", "hubli", "belgaum", "vizag", "visakhapatnam", "vijayawada", "guntur",
	"warangal", "lucknow", "kanpur", "varanasi", "surat", "vadodara", "baroda", "rajkot", "goa", "panaji", "nashik",
	"aurangabad", "dehradun", "patna", "ranchi", "guwahati", "raipur", "ludhiana", "amritsar", "jodhpur", "udaipur",
	"tamil nadu", "karnataka", "kerala", "maharashtra", "telangana", "andhra pradesh", "uttar pradesh", "gujarat",
	"west bengal", "haryana", "punjab", "rajasthan", "odisha", "orissa", "madhya pradesh", "bihar", "jharkhand",
	"assam", "uttarakhand", "chhattisgarh", "himachal pradesh",
}

var indiaRe = regexp.MustCompile(`(?i)\b(` + strings.Join(indiaPlaces, "|") + `)\b`)

// InCountry reports whether a job location is inside the given country (only India has a city list;
// other countries are matched by name). Multi-country remote jobs ("Remote – India + 106 more
// countries", "Worldwide", "Anywhere", "APAC") are NOT counted as inside the country.
func InCountry(location, country string) bool {
	l := strings.ToLower(strings.TrimSpace(location))
	if l == "" {
		return false
	}
	if strings.Contains(l, "more countries") || strings.Contains(l, " countries") {
		return false
	}
	if strings.Count(l, ",") >= 4 && strings.Contains(l, "remote") {
		return false // long list of allowed countries
	}
	c := strings.ToLower(strings.TrimSpace(country))
	if c == "india" || c == "" {
		return indiaRe.MatchString(l)
	}
	return strings.Contains(l, c)
}
