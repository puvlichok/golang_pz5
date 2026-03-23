package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var omegaMap = map[string]float64{
	"ПЛ-110 кВ": 0.07, "ПЛ-35 кВ": 0.02, "ПЛ-10 кВ": 0.02,
	"КЛ-10 кВ (траншея)": 0.03, "КЛ-10 кВ (кабельний канал)": 0.005,
	"Т-110 кВ": 0.015, "Т-35 кВ": 0.02,
	"Т-10 кВ (кабельна мережа)": 0.005, "Т-10 кВ (повітряна мережа)": 0.05,
}

var tvMap = map[string]float64{
	"ПЛ-110 кВ": 10, "ПЛ-35 кВ": 8, "ПЛ-10 кВ": 10,
	"КЛ-10 кВ (траншея)": 44, "КЛ-10 кВ (кабельний канал)": 17.5,
	"Т-110 кВ": 100, "Т-35 кВ": 80,
	"Т-10 кВ (кабельна мережа)": 60, "Т-10 кВ (повітряна мережа)": 60,
}

var tpMap = map[string]float64{
	"ПЛ-110 кВ": 35, "ПЛ-35 кВ": 35, "ПЛ-10 кВ": 35,
	"КЛ-10 кВ (траншея)": 9, "КЛ-10 кВ (кабельний канал)": 9,
	"Т-110 кВ": 43, "Т-35 кВ": 28,
	"Т-10 кВ (кабельна мережа)": 10, "Т-10 кВ (повітряна мережа)": 10,
}

// === РЕНДЕР (копія з попередніх лаб) ===
func render(w http.ResponseWriter, r *http.Request, path string, logic func(*http.Request) interface{}) {
	tmpl := template.Must(template.ParseFiles(path))
	if r.Method == http.MethodPost {
		tmpl.Execute(w, logic(r))
	} else {
		tmpl.Execute(w, nil)
	}
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "templates/temp.html", func(r *http.Request) interface{} {
		task := r.FormValue("task")

		if task == "reliability" {
			elements := r.FormValue("elements")
			n, _ := strconv.ParseFloat(r.FormValue("n"), 64)

			omegaSum, tRecovery, maxTp := 0.0, 0.0, 0.0
			for _, el := range strings.Split(elements, " ") {
				if o, ok := omegaMap[el]; ok {
					omegaSum += o
					tRecovery += o * tvMap[el]
					if tpMap[el] > maxTp {
						maxTp = tpMap[el]
					}
				}
			}
			omegaSum += 0.03 * n
			tRecovery += 0.06 * n
			tRecovery /= omegaSum

			kAP := omegaSum * tRecovery / 8760
			kPP := 1.2 * maxTp / 8760
			omegaDK := 2 * omegaSum * (kAP + kPP)
			omegaDKS := omegaDK + 0.02

			return struct {
				Task     string
				OmegaSum float64
				Trec     float64
				KAP      float64
				KPP      float64
				OmegaDK  float64
				OmegaDKS float64
			}{task, omegaSum, tRecovery, kAP, kPP, omegaDK, omegaDKS}
		}

		if task == "losses" {
			omega, _ := strconv.ParseFloat(r.FormValue("omega"), 64)
			tb, _ := strconv.ParseFloat(r.FormValue("tb"), 64)
			Pm, _ := strconv.ParseFloat(r.FormValue("Pm"), 64)
			Tm, _ := strconv.ParseFloat(r.FormValue("Tm"), 64)
			kp, _ := strconv.ParseFloat(r.FormValue("kp"), 64)
			zPerA, _ := strconv.ParseFloat(r.FormValue("zPerA"), 64)
			zPerP, _ := strconv.ParseFloat(r.FormValue("zPerP"), 64)

			MWA := omega * tb * Pm * Tm
			MWP := kp * Pm * Tm
			M := zPerA*MWA + zPerP*MWP

			return struct {
				Task string
				MWA  float64
				MWP  float64
				M    float64
			}{task, MWA, MWP, M}
		}

		return nil
	})
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", mainHandler)

	fmt.Println("ЛР5 запущено! Відкрий http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
