package service

import "testing"

func TestTitleHasRole(t *testing.T) {
	for _, c := range []struct {
		title string
		roles []string
		want  bool
	}{
		{"Senior Golang Engineer", []string{"Golang"}, true},
		{"Go Developer", []string{"Golang"}, true},
		{"MongoDB Administrator", []string{"Go"}, false},
		{"Google Ads Specialist", []string{"Golang", "Go"}, false},
		{"DevOps Engineer (AWS)", []string{"DevOps"}, true},
		{"PHP / Laravel Developer", []string{"Java", "PHP"}, true},
		{"JavaScript Developer", []string{"Java"}, false},
		{"Node.js Backend Developer", []string{"Node.js"}, true},
	} {
		if got := titleHasRole(c.title, c.roles); got != c.want {
			t.Errorf("titleHasRole(%q, %v) = %v, want %v", c.title, c.roles, got, c.want)
		}
	}
}

func TestCleanList(t *testing.T) {
	got := cleanList([]string{" Golang ", "golang", "", "Dev,Ops"})
	if len(got) != 2 || got[0] != "Golang" || got[1] != "Dev Ops" {
		t.Errorf("cleanList = %q", got)
	}
}
