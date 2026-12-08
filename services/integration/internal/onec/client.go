// Package onec — клиент стандартного интерфейса OData 1С:Предприятие
// (конфигурация «1С:Бухгалтерия предприятия»). Адрес вида
// http://<сервер>/<база>/odata/standard.odata/<Объект>?$format=json,
// аутентификация — Basic. Объекты должны быть включены в состав
// OData-интерфейса (метод УстановитьСоставСтандартногоИнтерфейсаOData).
package onec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Имена объектов метаданных 1С, с которыми работает интеграция.
const (
	CatalogCounterparties = "Catalog_Контрагенты"
	CatalogContracts      = "Catalog_ДоговорыКонтрагентов"
	DocumentBankReceipt   = "Document_ПоступлениеНаРасчетныйСчет"
)

type Client struct {
	baseURL    string
	user, pass string
	http       *http.Client
}

func New(baseURL, user, pass string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"), user: user, pass: pass,
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

// Counterparty — реквизиты справочника «Контрагенты».
type Counterparty struct {
	Description       string `json:"Description"`
	FullName          string `json:"НаименованиеПолное"`
	LegalOrIndividual string `json:"ЮридическоеФизическоеЛицо"`
	Comment           string `json:"Комментарий"`
}

// Contract — реквизиты справочника «Договоры контрагентов».
type Contract struct {
	Description string `json:"Description"`
	OwnerKey    string `json:"Owner_Key"`
	Kind        string `json:"ВидДоговора"`
	Number      string `json:"Номер"`
	Date        string `json:"Дата"`
	Comment     string `json:"Комментарий"`
}

// BankReceipt — документ «Поступление на расчётный счёт».
type BankReceipt struct {
	Date            string  `json:"Date"`
	OperationKind   string  `json:"ВидОперации"`
	CounterpartyKey string  `json:"Контрагент_Key"`
	ContractKey     string  `json:"ДоговорКонтрагента_Key"`
	Amount          float64 `json:"СуммаДокумента"`
	Purpose         string  `json:"НазначениеПлатежа"`
	Comment         string  `json:"Комментарий"`
}

// Create создаёт объект (POST) и возвращает его Ref_Key.
func (c *Client) Create(ctx context.Context, object string, body any) (string, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	u := c.baseURL + "/" + url.PathEscape(object) + "?$format=json"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.user, c.pass)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("1C OData request: %w", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("1C OData %s: HTTP %d: %s", object, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	var created struct {
		RefKey string `json:"Ref_Key"`
	}
	if err := json.Unmarshal(data, &created); err != nil || created.RefKey == "" {
		return "", fmt.Errorf("1C OData %s: response without Ref_Key", object)
	}
	return created.RefKey, nil
}
