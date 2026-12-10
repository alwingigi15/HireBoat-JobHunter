package jobsources

import "testing"

func TestKeyword(t *testing.T) {
	for in, want := range map[string]string{"Golang Developer": "golang", "DevOps Engineer": "devops", "Senior React Developer": "react", "Data Analyst": "data analyst", "Go Developer": "golang"} {
		if got := Keyword(in); got != want {
			t.Errorf("Keyword(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOpenTo(t *testing.T) {
	for loc, want := range map[string]bool{"Worldwide": true, "USA": false, "USA only": false, "LATAM, Europe, USA, Canada, APAC": true, "India": true, "Europe, EMEA": false, "": true} {
		if got := openTo(loc, "India"); got != want {
			t.Errorf("openTo(%q) = %v, want %v", loc, got, want)
		}
	}
}

func TestInCountry(t *testing.T) {
	for loc, want := range map[string]bool{
		"Chennai, Tamil Nadu, IN":             true,
		"Bengaluru":                           true,
		"Remote – India":                      true,
		"Gurgaon, Haryana":                    true,
		"Remote – India + 106 more countries": false,
		"Remote – Worldwide":                  false,
		"Remote":                              false,
		"Remote – Anywhere":                   false,
		"San Francisco, CA, US":               false,
		"Remote – Egypt, India, Jordan":       true,
		"":                                    false,
		"Remote – APAC":                       false,
	} {
		if got := InCountry(loc, "India"); got != want {
			t.Errorf("InCountry(%q) = %v, want %v", loc, got, want)
		}
	}
}
