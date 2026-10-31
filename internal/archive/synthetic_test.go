package archive

import (
	"math/rand/v2"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/person"
	"git.bytestone.uk/hum3/life-weaver/pid"
)

// A synthetic register: n people with names drawn from pools across the
// scripts names.Fold handles, the same every run (seeded), so a search
// over it costs what a search over a real register of that size does.
// The last person is Victoria Drummond, and no one else is a Victoria or
// a Drummond, so a query can find one known person among the many.
//
// Only names: search reads nothing else, and a register of a million
// records with their ties would cost more to make than to search.

var (
	given = []string{
		"Catherine", "Alexandra", "James", "Margaret", "Charles", "Elizabeth", "John", "Mary", "William", "Jane",
		"José", "María", "Søren", "Zoë", "Łukasz", "Çağla", "Gráinne", "Niamh", "François", "Renée",
		"Виктория", "Иван", "Наталья", "Βασίλης", "Ελένη", "أحمد", "فاطمة", "李", "王", "陳",
	}
	surnames = []string{
		"Douglas", "Campbell", "Stewart", "Smith", "Brown", "O'Brien", "Macdonald", "Tyssen-Amherst", "Hamilton", "Gordon",
		"Ødegaard", "Müller", "Nováková", "Ibáñez", "Łęcki", "Dvořák", "Ström", "Þórsson", "Castañeda", "Lefèvre",
		"Иванова", "Петров", "Παπαδόπουλος", "محمد", "الزهراء", "白", "小明", "國華", "Ng", "Nguyễn",
	}
)

// synthetic is a register of n people with synthetic names.
func synthetic(tb testing.TB, n int) *person.Register {
	tb.Helper()
	r := rand.New(rand.NewPCG(7, 7))
	pick := func(pool []string) string { return pool[r.IntN(len(pool))] }
	records := make([]*person.Person, 0, n)
	for i := 0; i < n-1; i++ {
		p := &person.Person{ID: pid.ID(i)}
		switch r.IntN(4) {
		case 0: // given middle surname, with a short form
			p.Name = pick(given) + " " + pick(given) + " " + pick(surnames)
			p.Short = pick(given) + " " + pick(surnames)
		case 1: // given middle surname
			p.Name = pick(given) + " " + pick(given) + " " + pick(surnames)
		default: // given surname
			p.Name = pick(given) + " " + pick(surnames)
		}
		records = append(records, p)
	}
	records = append(records, &person.Person{ID: pid.ID(n - 1), Name: "Victoria Alexandrina Drummond", Short: "Victoria Drummond"})
	reg, err := person.NewRegister(records)
	if err != nil {
		tb.Fatal(err)
	}
	return reg
}
