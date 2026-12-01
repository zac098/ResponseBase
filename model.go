package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

type Person struct {
	ID, Name, Role, Start, End string
	X, Y                       float64
}
type Role struct{ ID, Name, Color string }
type Area struct {
	ID, Name   string
	X, Y, W, H float64
}
type Service struct {
	ID, Name string
	Owners   []string
	Covers   map[string][]string
}
type Department struct {
	ID, Name string
	Version  int
	People   []Person
	Roles    []Role
	Areas    []Area
	Services []Service
}
type Account struct{ Email, Access, Dept, Salt, Hash string }
type Invite struct {
	Email, Access, Dept string
	Expires             time.Time
}
type Database struct {
	Departments []Department
	Accounts    map[string]Account
	Invites     map[string]Invite
}

var emailPattern = regexp.MustCompile("^[a-z0-9][a-z0-9._+-]{0,63}@renapsi[.]com$")
var idPattern = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
var colorPattern = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func checkDept(d Department) error {
	if d.People == nil || d.Roles == nil || len(d.Roles) == 0 || d.Areas == nil || d.Services == nil {
		return errors.New("Listas do setor inválidas.")
	}
	seen := map[string]bool{}
	valid := func(id, name string) bool {
		if seen[id] || !idPattern.MatchString(id) || strings.TrimSpace(name) == "" || len(name) > 240 {
			return false
		}
		seen[id] = true
		return true
	}
	coords := func(x, y float64) bool { return math.Abs(x) < 1e9 && math.Abs(y) < 1e9 }
	invalid := errors.New("Revise nomes, datas, posições e vínculos do setor.")
	roles := map[string]bool{}
	people := map[string]bool{}
	for _, r := range d.Roles {
		if !valid(r.ID, r.Name) || !colorPattern.MatchString(r.Color) {
			return invalid
		}
		roles[r.ID] = true
	}
	for _, p := range d.People {
		if !valid(p.ID, p.Name) || !roles[p.Role] || !coords(p.X, p.Y) {
			return invalid
		}
		people[p.ID] = true
		if p.Start != "" || p.End != "" {
			_, a := time.Parse(time.DateOnly, p.Start)
			_, b := time.Parse(time.DateOnly, p.End)
			if a != nil || b != nil || p.Start > p.End {
				return invalid
			}
		}
	}
	for _, a := range d.Areas {
		if !valid(a.ID, a.Name) || !coords(a.X, a.Y) || a.W < 50 || a.H < 50 || a.W > 1e7 || a.H > 1e7 {
			return invalid
		}
	}
	for _, s := range d.Services {
		if !valid(s.ID, s.Name) {
			return invalid
		}
		owners := map[string]bool{}
		for _, id := range s.Owners {
			if !people[id] || owners[id] {
				return invalid
			}
			owners[id] = true
		}
		for id, reps := range s.Covers {
			if !owners[id] {
				return invalid
			}
			for _, r := range reps {
				if !people[r] || id == r {
					return invalid
				}
			}
		}
	}
	return nil
}
func newDept(id, name string) Department {
	return Department{id, name, 1, []Person{}, []Role{{"analista", "Analista", "#a7c7ef"}}, []Area{}, []Service{}}
}
func example() Database {
	d := newDept("rh", "Recursos Humanos")
	d.Roles = append(d.Roles, Role{"coord", "Coordenação", "#a5e0c5"}, Role{"assist", "Assistente", "#e7c69a"})
	names := []string{"Ana Costa", "Bruno Lima", "Carla Mendes", "Diego Santos", "Elisa Rocha", "Felipe Alves"}
	roles := []string{"coord", "analista", "assist", "analista", "coord", "assist"}
	for i, n := range names {
		d.People = append(d.People, Person{ID: fmt.Sprint("p", i), Name: n, Role: roles[i], X: float64(-180 + 180*(i%3)), Y: float64(-80 + 145*(i/3))})
	}
	d.Areas = []Area{{"sala", "Sala de RH", -280, -160, 560, 335}}
	for i, n := range []string{"Admissão", "Recrutamento", "Benefícios", "Rescisão", "Gestão da equipe", "Treinamento"} {
		d.Services = append(d.Services, Service{fmt.Sprint("s", i), n, []string{d.People[i].ID}, map[string][]string{}})
	}
	return Database{[]Department{d, newDept("dp", "Departamento Pessoal")}, map[string]Account{}, map[string]Invite{}}
}
