// onec-odata — эмулятор стандартного OData-интерфейса 1С:Бухгалтерия
// для разработки и демонстрации без лицензии 1С. Поддерживает объекты
// Catalog_Контрагенты, Catalog_ДоговорыКонтрагентов,
// Document_ПоступлениеНаРасчетныйСчет: создание (POST) и чтение (GET).
// На странице / показывает загруженные данные в виде таблиц.
package main

import (
	"encoding/json"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const basePath = "/accounting/odata/standard.odata/"

var objects = []string{"Catalog_Контрагенты", "Catalog_ДоговорыКонтрагентов", "Document_ПоступлениеНаРасчетныйСчет"}

type store struct {
	mu   sync.RWMutex
	data map[string][]map[string]any
	seq  map[string]int
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "onec-odata-mock")
	st := &store{data: map[string][]map[string]any{}, seq: map[string]int{}}
	user, pass := env("ONEC_USER", "odata"), env("ONEC_PASSWORD", "odata")

	mux := http.NewServeMux()
	mux.HandleFunc(basePath, func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != user || p != pass {
			w.Header().Set("WWW-Authenticate", `Basic realm="1C"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		object := strings.TrimPrefix(r.URL.Path, basePath)
		if object == "" { // сервисный документ
			writeJSON(w, http.StatusOK, map[string]any{"odata.metadata": basePath + "$metadata", "value": objects})
			return
		}
		if !known(object) {
			writeJSON(w, http.StatusNotFound, odataError("Не найден объект метаданных "+object))
			return
		}
		switch r.Method {
		case http.MethodGet:
			st.mu.RLock()
			items := append([]map[string]any{}, st.data[object]...)
			st.mu.RUnlock()
			writeJSON(w, http.StatusOK, map[string]any{"odata.metadata": basePath + "$metadata#" + object, "value": items})
		case http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, odataError("Некорректный JSON: "+err.Error()))
				return
			}
			st.mu.Lock()
			st.seq[object]++
			body["Ref_Key"] = uuid.NewString()
			body["DataVersion"] = "AAAAAQAAAAA="
			body["DeletionMark"] = false
			if strings.HasPrefix(object, "Catalog_") {
				body["Code"] = pad(st.seq[object])
			} else {
				body["Number"] = "00БП-" + pad(st.seq[object])
				body["Posted"] = true
			}
			st.data[object] = append(st.data[object], body)
			st.mu.Unlock()
			log.Info("object created", "object", object, "ref", body["Ref_Key"])
			writeJSON(w, http.StatusCreated, body)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		st.mu.RLock()
		defer st.mu.RUnlock()
		type table struct {
			Name    string
			Columns []string
			Rows    [][]string
		}
		var tables []table
		for _, o := range objects {
			t := table{Name: o}
			colSet := map[string]bool{}
			for _, item := range st.data[o] {
				for k := range item {
					colSet[k] = true
				}
			}
			for k := range colSet {
				if k != "DataVersion" && k != "DeletionMark" {
					t.Columns = append(t.Columns, k)
				}
			}
			sort.Strings(t.Columns)
			for _, item := range st.data[o] {
				row := make([]string, len(t.Columns))
				for i, c := range t.Columns {
					if v, ok := item[c]; ok {
						b, _ := json.Marshal(v)
						row[i] = strings.Trim(string(b), `"`)
					}
				}
				t.Rows = append(t.Rows, row)
			}
			tables = append(tables, t)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, map[string]any{"Tables": tables, "Now": time.Now().Format("02.01.2006 15:04:05")})
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	addr := env("HTTP_ADDR", ":8090")
	log.Info("1C OData mock started", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func known(o string) bool {
	for _, k := range objects {
		if k == o {
			return true
		}
	}
	return false
}

func odataError(msg string) map[string]any {
	return map[string]any{"odata.error": map[string]any{"code": "-1", "message": map[string]string{"lang": "ru", "value": msg}}}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json;odata=minimalmetadata;charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func pad(n int) string {
	s := "000000000" + strconv.Itoa(n)
	return s[len(s)-9:]
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

var page = template.Must(template.New("p").Parse(`<!doctype html><html lang="ru"><head><meta charset="utf-8">
<title>1С:Бухгалтерия — эмулятор OData</title>
<style>body{font-family:Arial,sans-serif;margin:24px;background:#fffbe6;color:#222}
h1{font-size:20px;color:#b30000}h2{font-size:16px;margin-top:28px}
table{border-collapse:collapse;font-size:12px;background:#fff}td,th{border:1px solid #c9b46b;padding:4px 8px;text-align:left}
th{background:#f7e8a4}.muted{color:#777;font-size:12px}</style></head><body>
<h1>1С:Бухгалтерия предприятия — эмулятор стандартного интерфейса OData</h1>
<div class="muted">База «accounting», обновлено {{.Now}}. Данные загружены сервисом интеграции RentEstate.</div>
{{range .Tables}}<h2>{{.Name}} ({{len .Rows}})</h2>
{{if .Rows}}<table><tr>{{range .Columns}}<th>{{.}}</th>{{end}}</tr>
{{range .Rows}}<tr>{{range .}}<td>{{.}}</td>{{end}}</tr>{{end}}</table>{{else}}<div class="muted">Нет данных</div>{{end}}
{{end}}</body></html>`))
