package payment

import (
	"encoding/json"
	"errors"
	"github/ukilolll/minecraft/pkg"

	"github.com/go-resty/resty/v2"
)

//สร้างรายการรับชำระเงิน
func makeTransion(amount ,sourceId string) (string ,error){
	client := resty.New()

	resp , err := client.R().
	SetBasicAuth(pkg.Env.OMISE_PUBLIC_KEY,"").
	SetHeader("Content-Type", "application/x-www-form-urlencoded").
	SetFormData(map[string]string{
		"amount":amount,
		"currency":"THB",
		"source": sourceId,
	}).
	Post("https://api.omise.co/charges")

	if err != nil {
		return "",err
	}

	var data map[string]any
	if err := json.Unmarshal(resp.Body(), &data); err != nil {
		return "",err
	}

	location, ok := data["scannable_code"].(map[string]any)["image"].(map[string]any)["location"].(string)
	if !ok {
		return "",errors.New("encode response error")
	}
	return location , nil
}